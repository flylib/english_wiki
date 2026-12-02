package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-admin-team/go-admin-core/sdk/config"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// ---------- 配置 ----------

// MemberConfig 学员账号相关配置。都从环境变量读,不设就用开发期默认值:
//
//	WIKI_MEMBER_SECRET    学员令牌的签名密钥(正式环境必须设,和后台的 jwt.secret 分开)
//	WIKI_MEMBER_TOKEN_DAYS 令牌有效天数,默认 30
//	WIKI_SMS_MODE         fixed = 开发期固定验证码(默认);接上短信服务商后再加别的值
//	WIKI_SMS_FIXED_CODE   固定验证码,默认 1234
//	WIKI_WEAPP_APPID / WIKI_WEAPP_SECRET  小程序 AppID / AppSecret;不设就是模拟登录
//	WIKI_ASK_DAILY_LIMIT  每人每天问 AI 老师的次数,默认 20
//	WIKI_TEACHER          AI 老师用哪个模型,mock = 开发期假回答(默认)
type MemberConfig struct {
	Secret        []byte
	TokenTTL      time.Duration
	SmsMode       string
	FixedCode     string
	WeappAppId    string
	WeappSecret   string
	AskDailyLimit int
	Teacher       string
}

const devMemberSecret = "english-wiki-member-dev"

func LoadMemberConfig() MemberConfig {
	cfg := MemberConfig{
		Secret:        []byte(envOr("WIKI_MEMBER_SECRET", devMemberSecret)),
		TokenTTL:      time.Duration(envInt("WIKI_MEMBER_TOKEN_DAYS", 30)) * 24 * time.Hour,
		SmsMode:       envOr("WIKI_SMS_MODE", "fixed"),
		FixedCode:     envOr("WIKI_SMS_FIXED_CODE", "1234"),
		WeappAppId:    os.Getenv("WIKI_WEAPP_APPID"),
		WeappSecret:   os.Getenv("WIKI_WEAPP_SECRET"),
		AskDailyLimit: envInt("WIKI_ASK_DAILY_LIMIT", 20),
		Teacher:       envOr("WIKI_TEACHER", "mock"),
	}
	return cfg
}

// IsProd go-admin 配置里 application.mode 是不是 prod
func IsProd() bool {
	return config.ApplicationConfig != nil && config.ApplicationConfig.Mode == "prod"
}

// WeappMock 没配小程序 AppID 时用模拟登录
func (c MemberConfig) WeappMock() bool { return c.WeappAppId == "" || c.WeappSecret == "" }

func envOr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}

// UserError 可以直接给用户看的错误(接口把 Msg 原样返回)
type UserError struct {
	Code int
	Msg  string
}

func (e *UserError) Error() string { return e.Msg }

func userErr(code int, msg string) error { return &UserError{Code: code, Msg: msg} }

// ---------- 手机号 ----------

var phoneRe = regexp.MustCompile(`^1[3-9]\d{9}$`)

// NormalizePhone 去掉空格、横线和 +86,校验是不是大陆手机号
func NormalizePhone(s string) (string, bool) {
	s = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(s))
	s = strings.TrimPrefix(strings.TrimPrefix(s, "+86"), "86")
	return s, phoneRe.MatchString(s)
}

func PhoneHash(phone string) string {
	sum := sha256.Sum256([]byte("english-wiki/phone:" + phone))
	return hex.EncodeToString(sum[:])
}

func MaskPhone(phone string) string {
	if len(phone) != 11 {
		return ""
	}
	return phone[:3] + "****" + phone[7:]
}

// ---------- 短信验证码 ----------

const (
	smsTTL        = 5 * time.Minute
	smsInterval   = 60 * time.Second
	smsDailyLimit = 10
	smsMaxTries   = 5
)

// SendCode 给手机号发验证码。返回给 App 的提示(开发期会告诉你固定验证码是多少)。
func SendCode(db *gorm.DB, cfg MemberConfig, phone string, now time.Time) (string, error) {
	p, ok := NormalizePhone(phone)
	if !ok {
		return "", userErr(422, "手机号格式不对")
	}
	if cfg.SmsMode != "fixed" {
		return "", userErr(500, "短信服务还没接上")
	}
	if IsProd() {
		return "", userErr(500, "短信服务还没配置,暂时不能用手机号登录")
	}
	h := PhoneHash(p)
	var last models.WikiSmsCode
	if err := db.Where("phone_hash = ?", h).Order("id desc").Limit(1).Find(&last).Error; err != nil {
		return "", err
	}
	if last.Id > 0 && now.Sub(last.CreatedAt) < smsInterval {
		left := int((smsInterval - now.Sub(last.CreatedAt)).Seconds()) + 1
		return "", userErr(429, fmt.Sprintf("发得太快了,%d 秒后再试", left))
	}
	var today int64
	db.Model(&models.WikiSmsCode{}).Where("phone_hash = ? AND created_at >= ?", h, startOfDay(now)).Count(&today)
	if today >= smsDailyLimit {
		return "", userErr(429, "今天发的验证码太多了,明天再试")
	}
	code := cfg.FixedCode
	rec := models.WikiSmsCode{PhoneHash: h, Code: code, ExpireAt: now.Add(smsTTL), CreatedAt: now}
	if err := db.Create(&rec).Error; err != nil {
		return "", err
	}
	return "开发版:验证码固定是 " + code, nil
}

// VerifyCode 校验验证码,对了就登录(没有账号就建一个)
func VerifyCode(db *gorm.DB, phone, code string, now time.Time) (*models.WikiMember, error) {
	p, ok := NormalizePhone(phone)
	if !ok {
		return nil, userErr(422, "手机号格式不对")
	}
	h := PhoneHash(p)
	var rec models.WikiSmsCode
	if err := db.Where("phone_hash = ? AND used = ?", h, false).Order("id desc").Limit(1).Find(&rec).Error; err != nil {
		return nil, err
	}
	if rec.Id == 0 || now.After(rec.ExpireAt) {
		return nil, userErr(422, "验证码过期了,重新获取一个")
	}
	if strings.TrimSpace(code) != rec.Code {
		rec.Tries++
		updates := map[string]interface{}{"tries": rec.Tries}
		if rec.Tries >= smsMaxTries {
			updates["used"] = true
		}
		db.Model(&rec).Updates(updates)
		if rec.Tries >= smsMaxTries {
			return nil, userErr(422, "输错太多次了,重新获取验证码")
		}
		return nil, userErr(422, "验证码不对")
	}
	db.Model(&rec).Update("used", true)

	var m models.WikiMember
	if err := db.Where("phone_hash = ?", h).Limit(1).Find(&m).Error; err != nil {
		return nil, err
	}
	if m.Id == 0 {
		m = models.WikiMember{PhoneHash: &h, PhoneMask: MaskPhone(p), Nickname: "同学" + p[7:]}
	}
	m.LastLoginAt = &now
	if err := db.Save(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// ---------- 小程序登录 ----------

// WeappLogin 小程序一键登录。没配 AppID 时是模拟登录:openid 用 App 本机生成的 mockId。
func WeappLogin(db *gorm.DB, cfg MemberConfig, code, mockId string, now time.Time) (*models.WikiMember, error) {
	var openid string
	if cfg.WeappMock() {
		if IsProd() {
			return nil, userErr(500, "小程序登录还没配置")
		}
		mockId = strings.TrimSpace(mockId)
		if len(mockId) < 8 || len(mockId) > 48 {
			return nil, userErr(422, "缺少设备标识")
		}
		openid = "mock:" + mockId
	} else {
		id, err := code2Session(cfg, code)
		if err != nil {
			return nil, err
		}
		openid = id
	}
	var m models.WikiMember
	if err := db.Where("weapp_open_id = ?", openid).Limit(1).Find(&m).Error; err != nil {
		return nil, err
	}
	if m.Id == 0 {
		m = models.WikiMember{WeappOpenId: &openid, Nickname: "微信同学"}
	}
	m.LastLoginAt = &now
	if err := db.Save(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// code2Session 用 wx.login 拿到的 code 换 openid。还没有正式 AppID,这段没有实际跑过。
func code2Session(cfg MemberConfig, code string) (string, error) {
	if strings.TrimSpace(code) == "" {
		return "", userErr(422, "缺少登录凭证")
	}
	q := url.Values{"appid": {cfg.WeappAppId}, "secret": {cfg.WeappSecret}, "js_code": {code}, "grant_type": {"authorization_code"}}
	client := http.Client{Timeout: 8 * time.Second}
	resp, err := client.Get("https://api.weixin.qq.com/sns/jscode2session?" + q.Encode())
	if err != nil {
		return "", userErr(502, "微信登录服务连不上,稍后再试")
	}
	defer resp.Body.Close()
	var body struct {
		OpenId  string `json:"openid"`
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.OpenId == "" {
		return "", userErr(502, "微信登录失败,稍后再试")
	}
	return body.OpenId, nil
}

// ---------- 令牌 ----------

type memberClaims struct {
	Typ string `json:"typ"`
	jwt.RegisteredClaims
}

// IssueToken 给学员签发登录令牌
func IssueToken(cfg MemberConfig, memberId int, now time.Time) (string, time.Time, error) {
	exp := now.Add(cfg.TokenTTL)
	claims := memberClaims{Typ: "member", RegisteredClaims: jwt.RegisteredClaims{
		Subject:   strconv.Itoa(memberId),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
	}}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(cfg.Secret)
	return s, exp, err
}

// ParseToken 校验学员令牌,返回学员 id
func ParseToken(cfg MemberConfig, s string) (int, error) {
	var claims memberClaims
	_, err := jwt.ParseWithClaims(s, &claims, func(t *jwt.Token) (interface{}, error) {
		return cfg.Secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || claims.Typ != "member" {
		return 0, errors.New("invalid member token")
	}
	id, err := strconv.Atoi(claims.Subject)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid member token")
	}
	return id, nil
}

// RandomId 生成随机字符串(测试和模拟登录用)
func RandomId(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		v, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b[i] = letters[v.Int64()]
	}
	return string(b)
}

// ---------- 学习进度 ----------

// FeedbackItem / WrongItem / LastItem 和 App 本机存储(app/src/store)的结构一致,时间都是毫秒
type FeedbackItem struct {
	V    string `json:"v"`
	Card string `json:"card"`
	At   int64  `json:"at"`
}

type WrongItem struct {
	EntryId int   `json:"entryId"`
	At      int64 `json:"at"`
}

type LastItem struct {
	EntryId int    `json:"entryId"`
	Name    string `json:"name"`
}

// ReviewItem 一个知识点的复习进度:第几档、下次复习、最近一次复习(毫秒)
type ReviewItem struct {
	Step int   `json:"step"`
	Due  int64 `json:"due"`
	Last int64 `json:"last"`
}

// Snapshot 一个学员的全部学习记录,App 登录后用它覆盖本机
type Snapshot struct {
	Member   *models.WikiMember      `json:"member"`
	Learned  map[string]int64        `json:"learned"`
	Feedback map[string]FeedbackItem `json:"feedback"`
	Wrong    map[string]WrongItem    `json:"wrong"`
	Last     *LastItem               `json:"last"`
	Review   map[string]ReviewItem   `json:"review"`
	Words    map[string]ReviewItem   `json:"words"`
}

// LocalState App 本机的学习记录,登录时合并上来
type LocalState struct {
	Stage    string                  `json:"stage"`
	Learned  map[string]int64        `json:"learned"`
	Feedback map[string]FeedbackItem `json:"feedback"`
	Wrong    map[string]WrongItem    `json:"wrong"`
	Last     *LastItem               `json:"last"`
	Review   map[string]ReviewItem   `json:"review"`
	Words    map[string]ReviewItem   `json:"words"`
}

func LoadSnapshot(db *gorm.DB, memberId int) (*Snapshot, error) {
	var m models.WikiMember
	if err := db.First(&m, memberId).Error; err != nil {
		return nil, err
	}
	s := &Snapshot{Member: &m, Learned: map[string]int64{}, Feedback: map[string]FeedbackItem{}, Wrong: map[string]WrongItem{}, Review: map[string]ReviewItem{}}
	var ps []models.WikiProgress
	if err := db.Where("member_id = ?", memberId).Find(&ps).Error; err != nil {
		return nil, err
	}
	for _, p := range ps {
		k := strconv.Itoa(p.EntryId)
		if p.LearnedAt != nil {
			s.Learned[k] = p.LearnedAt.UnixMilli()
		}
		if p.Feedback != "" && p.FeedbackAt != nil {
			s.Feedback[k] = FeedbackItem{V: p.Feedback, Card: p.FeedbackCard, At: p.FeedbackAt.UnixMilli()}
		}
	}
	// 错题本:每道题最近一次作答是错的
	var atts []models.WikiQuizAttempt
	if err := db.Where("member_id = ?", memberId).Order("created_at asc, id asc").Find(&atts).Error; err != nil {
		return nil, err
	}
	latest := map[int]models.WikiQuizAttempt{}
	for _, a := range atts {
		latest[a.QuestionId] = a
	}
	for qid, a := range latest {
		if !a.Right {
			s.Wrong[strconv.Itoa(qid)] = WrongItem{EntryId: a.EntryId, At: a.CreatedAt.UnixMilli()}
		}
	}
	if m.LastEntryId > 0 {
		s.Last = &LastItem{EntryId: m.LastEntryId, Name: m.LastName}
	}
	var rs []models.WikiReview
	if err := db.Where("member_id = ?", memberId).Find(&rs).Error; err != nil {
		return nil, err
	}
	for _, r := range rs {
		s.Review[strconv.Itoa(r.EntryId)] = ReviewItem{Step: r.Step, Due: r.DueAt.UnixMilli(), Last: r.LastAt.UnixMilli()}
	}
	words, err := loadWordProgress(db, memberId)
	if err != nil {
		return nil, err
	}
	s.Words = words
	return s, nil
}

// SaveReview 存一个知识点的复习进度;账号里已有更新的(最近一次复习更晚)就不覆盖
func SaveReview(db *gorm.DB, memberId, entryId int, it ReviewItem) error {
	if entryId <= 0 || it.Last <= 0 || it.Step < 0 || it.Step > 20 {
		return userErr(422, "复习记录不完整")
	}
	return saveReview(db, memberId, entryId, it)
}

func saveReview(tx *gorm.DB, memberId, entryId int, it ReviewItem) error {
	var r models.WikiReview
	if err := tx.Where("member_id = ? AND entry_id = ?", memberId, entryId).Limit(1).Find(&r).Error; err != nil {
		return err
	}
	last := time.UnixMilli(it.Last)
	if r.Id > 0 && !last.After(r.LastAt) {
		return nil
	}
	r.MemberId, r.EntryId, r.Step, r.DueAt, r.LastAt = memberId, entryId, it.Step, time.UnixMilli(it.Due), last
	return tx.Save(&r).Error
}

// ProgressInput 上报一个知识点的进度:学完了,或者"看懂了吗"选了什么
type ProgressInput struct {
	EntryId  int    `json:"entryId"`
	Learned  bool   `json:"learned"`
	Feedback string `json:"feedback"`
	Card     string `json:"card"`
	Name     string `json:"name"` // 带上就记成"最近在学"
}

func SaveProgress(db *gorm.DB, memberId int, in ProgressInput, now time.Time) error {
	if in.EntryId <= 0 {
		return userErr(422, "缺少知识点")
	}
	if in.Feedback != "" && in.Feedback != "got" && in.Feedback != "not" {
		return userErr(422, "看懂了吗只能选 got 或 not")
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if in.Learned || in.Feedback != "" {
			p, err := progressRow(tx, memberId, in.EntryId)
			if err != nil {
				return err
			}
			if in.Learned && p.LearnedAt == nil {
				p.LearnedAt = &now
			}
			if in.Feedback != "" {
				p.Feedback, p.FeedbackCard, p.FeedbackAt = in.Feedback, in.Card, &now
			}
			if err := tx.Save(p).Error; err != nil {
				return err
			}
		}
		if in.Name != "" {
			return tx.Model(&models.WikiMember{}).Where("id = ?", memberId).
				Updates(map[string]interface{}{"last_entry_id": in.EntryId, "last_name": truncate(in.Name, 64)}).Error
		}
		return nil
	})
}

func progressRow(tx *gorm.DB, memberId, entryId int) (*models.WikiProgress, error) {
	var p models.WikiProgress
	if err := tx.Where("member_id = ? AND entry_id = ?", memberId, entryId).Limit(1).Find(&p).Error; err != nil {
		return nil, err
	}
	p.MemberId, p.EntryId = memberId, entryId
	return &p, nil
}

func RecordAttempt(db *gorm.DB, memberId, questionId, entryId int, right bool, now time.Time) error {
	if questionId <= 0 {
		return userErr(422, "缺少题目")
	}
	return db.Create(&models.WikiQuizAttempt{MemberId: memberId, QuestionId: questionId, EntryId: entryId, Right: right, CreatedAt: now}).Error
}

// MergeLocal 把 App 本机的记录合并进账号,可以重复调用(结果一样):
// 学完时间取更早的;"看懂了吗"取更晚的;复习进度取最近一次复习的那份;
// 本机错题如果比账号里这道题最近一次作答还新,就补一条"答错";
// 学段和"最近在学"以本机为准(就是用户现在这台设备上的选择)。
func MergeLocal(db *gorm.DB, memberId int, in LocalState) error {
	return db.Transaction(func(tx *gorm.DB) error {
		entries := map[int]bool{}
		for k := range in.Learned {
			if id, err := strconv.Atoi(k); err == nil {
				entries[id] = true
			}
		}
		for k := range in.Feedback {
			if id, err := strconv.Atoi(k); err == nil {
				entries[id] = true
			}
		}
		for id := range entries {
			if id <= 0 {
				continue
			}
			k := strconv.Itoa(id)
			p, err := progressRow(tx, memberId, id)
			if err != nil {
				return err
			}
			changed := false
			if ms, ok := in.Learned[k]; ok && ms > 0 {
				t := time.UnixMilli(ms)
				if p.LearnedAt == nil || t.Before(*p.LearnedAt) {
					p.LearnedAt, changed = &t, true
				}
			}
			if f, ok := in.Feedback[k]; ok && (f.V == "got" || f.V == "not") && f.At > 0 {
				t := time.UnixMilli(f.At)
				if p.FeedbackAt == nil || t.After(*p.FeedbackAt) {
					p.Feedback, p.FeedbackCard, p.FeedbackAt, changed = f.V, f.Card, &t, true
				}
			}
			if changed {
				if err := tx.Save(p).Error; err != nil {
					return err
				}
			}
		}
		for k, w := range in.Wrong {
			qid, err := strconv.Atoi(k)
			if err != nil || qid <= 0 || w.At <= 0 {
				continue
			}
			t := time.UnixMilli(w.At)
			var last models.WikiQuizAttempt
			if err := tx.Where("member_id = ? AND question_id = ?", memberId, qid).Order("created_at desc, id desc").Limit(1).Find(&last).Error; err != nil {
				return err
			}
			if last.Id == 0 || last.CreatedAt.Before(t) {
				if err := tx.Create(&models.WikiQuizAttempt{MemberId: memberId, QuestionId: qid, EntryId: w.EntryId, Right: false, CreatedAt: t}).Error; err != nil {
					return err
				}
			}
		}
		for k, it := range in.Review {
			id, err := strconv.Atoi(k)
			if err != nil || id <= 0 || it.Last <= 0 || it.Step < 0 || it.Step > 20 {
				continue
			}
			if err := saveReview(tx, memberId, id, it); err != nil {
				return err
			}
		}
		for k, it := range in.Words {
			id, err := strconv.Atoi(k)
			if err != nil || id <= 0 || it.Last <= 0 || it.Step < 0 || it.Step > 20 {
				continue
			}
			if err := saveWordProgress(tx, memberId, id, it); err != nil {
				return err
			}
		}
		updates := map[string]interface{}{}
		if in.Stage != "" {
			updates["stage"] = truncate(in.Stage, 16)
		}
		if in.Last != nil && in.Last.EntryId > 0 {
			updates["last_entry_id"], updates["last_name"] = in.Last.EntryId, truncate(in.Last.Name, 64)
		}
		if len(updates) > 0 {
			return tx.Model(&models.WikiMember{}).Where("id = ?", memberId).Updates(updates).Error
		}
		return nil
	})
}

// ClearProgress 清空学员的学习记录(进度、作答、最近在学);提问记录留着,用来算每天的次数
func ClearProgress(db *gorm.DB, memberId int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("member_id = ?", memberId).Delete(&models.WikiProgress{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", memberId).Delete(&models.WikiQuizAttempt{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", memberId).Delete(&models.WikiReview{}).Error; err != nil {
			return err
		}
		if err := tx.Where("member_id = ?", memberId).Delete(&models.WikiWordProgress{}).Error; err != nil {
			return err
		}
		return tx.Model(&models.WikiMember{}).Where("id = ?", memberId).
			Updates(map[string]interface{}{"last_entry_id": 0, "last_name": ""}).Error
	})
}

var remindRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// UpdateRemind 学习提醒的开关和时间
func UpdateRemind(db *gorm.DB, memberId int, on bool, at string) error {
	if !remindRe.MatchString(at) {
		return userErr(422, "提醒时间格式不对")
	}
	return db.Model(&models.WikiMember{}).Where("id = ?", memberId).
		Updates(map[string]interface{}{"remind_on": on, "remind_time": at}).Error
}

// UpdateMember 改昵称、学段(空字符串表示不改)
func UpdateMember(db *gorm.DB, memberId int, nickname, stage string) error {
	updates := map[string]interface{}{}
	if n := strings.TrimSpace(nickname); n != "" {
		if len([]rune(n)) > 16 {
			return userErr(422, "昵称最多 16 个字")
		}
		updates["nickname"] = n
	}
	if stage != "" {
		updates["stage"] = truncate(stage, 16)
	}
	if len(updates) == 0 {
		return nil
	}
	return db.Model(&models.WikiMember{}).Where("id = ?", memberId).Updates(updates).Error
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

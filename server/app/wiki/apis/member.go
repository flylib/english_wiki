package apis

import (
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/go-admin-team/go-admin-core/logger"
	"github.com/go-admin-team/go-admin-core/sdk/api"

	"go-admin/app/wiki/models"
	"go-admin/app/wiki/service"
)

// Member 学员账号、学习进度、AI 老师(App / 小程序用)。
// 登录接口不用令牌;其余接口挂 MemberAuth,令牌是学员令牌(和后台管理员的分开)。
type Member struct {
	api.Api
}

var memberCfg = service.LoadMemberConfig()

const memberKey = "wikiMemberId"

// MemberAuth 校验学员令牌。失败时和其他接口一样返回 HTTP 200 + code 401,App 据此回到登录页。
func MemberAuth(c *gin.Context) {
	h := c.GetHeader("Authorization")
	tok := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	id, err := service.ParseToken(memberCfg, tok)
	if tok == "" || err != nil {
		c.AbortWithStatusJSON(200, gin.H{"code": 401, "msg": "登录已过期,请重新登录", "data": nil})
		return
	}
	c.Set(memberKey, id)
	c.Next()
}

func memberId(c *gin.Context) int { return c.GetInt(memberKey) }

// fail 把 service 的错误转成接口返回:能给用户看的原样返回,其他的记日志、给通用提示
func (e Member) fail(err error, msg string) {
	var ue *service.UserError
	if errors.As(err, &ue) {
		e.Error(ue.Code, nil, ue.Msg)
		return
	}
	log.Errorf("wiki member: %s: %v", msg, err)
	e.Error(500, err, msg)
}

type loginResp struct {
	Token  string             `json:"token"`
	Expire int64              `json:"expire"` // 毫秒
	Member *models.WikiMember `json:"member"`
}

func (e Member) login(m *models.WikiMember) {
	tok, exp, err := service.IssueToken(memberCfg, m.Id, time.Now())
	if err != nil {
		e.fail(err, "登录失败,稍后再试")
		return
	}
	e.OK(loginResp{Token: tok, Expire: exp.UnixMilli(), Member: m}, "登录成功")
}

// SendSms 发验证码 {phone}
func (e Member) SendSms(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		Phone string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	hint, err := service.SendCode(db, memberCfg, req.Phone, time.Now())
	if err != nil {
		e.fail(err, "验证码发送失败")
		return
	}
	e.OK(gin.H{"interval": 60, "hint": hint}, "验证码已发送")
}

// LoginCode 验证码登录 {phone, code}
func (e Member) LoginCode(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	m, err := service.VerifyCode(db, req.Phone, req.Code, time.Now())
	if err != nil {
		e.fail(err, "登录失败")
		return
	}
	e.login(m)
}

// LoginWeapp 小程序登录 {code, mockId};没配 AppID 时是模拟登录
func (e Member) LoginWeapp(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		Code   string `json:"code"`
		MockId string `json:"mockId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	m, err := service.WeappLogin(db, memberCfg, req.Code, req.MockId, time.Now())
	if err != nil {
		e.fail(err, "微信登录失败")
		return
	}
	e.login(m)
}

// Me 学员信息和全部学习记录
func (e Member) Me(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	s, err := service.LoadSnapshot(db, memberId(c))
	if err != nil {
		c.AbortWithStatusJSON(200, gin.H{"code": 401, "msg": "账号不存在,请重新登录", "data": nil})
		return
	}
	e.OK(s, "")
}

// UpdateMe 改昵称、学段 {nickname, stage}
func (e Member) UpdateMe(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		Nickname string `json:"nickname"`
		Stage    string `json:"stage"`
		Remind   *struct {
			On   bool   `json:"on"`
			Time string `json:"time"`
		} `json:"remind"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.UpdateMember(db, memberId(c), req.Nickname, req.Stage); err != nil {
		e.fail(err, "保存失败")
		return
	}
	if req.Remind != nil {
		if err := service.UpdateRemind(db, memberId(c), req.Remind.On, req.Remind.Time); err != nil {
			e.fail(err, "保存失败")
			return
		}
	}
	e.OK(nil, "已保存")
}

// Progress 上报一个知识点的进度
func (e Member) Progress(c *gin.Context) {
	e.MakeContext(c)
	var req service.ProgressInput
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.SaveProgress(db, memberId(c), req, time.Now()); err != nil {
		e.fail(err, "进度保存失败")
		return
	}
	e.OK(nil, "")
}

// Merge 合并本机记录,返回合并后的全部记录(App 用它覆盖本机)
func (e Member) Merge(c *gin.Context) {
	e.MakeContext(c)
	var req service.LocalState
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.MergeLocal(db, memberId(c), req); err != nil {
		e.fail(err, "同步失败")
		return
	}
	s, err := service.LoadSnapshot(db, memberId(c))
	if err != nil {
		c.AbortWithStatusJSON(200, gin.H{"code": 401, "msg": "账号不存在,请重新登录", "data": nil})
		return
	}
	e.OK(s, "")
}

// ClearProgress 清空学习记录
func (e Member) ClearProgress(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.ClearProgress(db, memberId(c)); err != nil {
		e.fail(err, "清空失败")
		return
	}
	e.OK(nil, "已清空")
}

// Review 上报一个知识点的复习进度 {entryId, step, due, last}(档位和日期由 App 算)
func (e Member) Review(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		EntryId int `json:"entryId"`
		service.ReviewItem
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.SaveReview(db, memberId(c), req.EntryId, req.ReviewItem); err != nil {
		e.fail(err, "复习记录保存失败")
		return
	}
	e.OK(nil, "")
}

// Attempt 上报一道题的对错 {questionId, entryId, right}
func (e Member) Attempt(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		QuestionId int  `json:"questionId"`
		EntryId    int  `json:"entryId"`
		Right      bool `json:"right"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.RecordAttempt(db, memberId(c), req.QuestionId, req.EntryId, req.Right, time.Now()); err != nil {
		e.fail(err, "作答记录保存失败")
		return
	}
	e.OK(nil, "")
}

type quotaResp struct {
	Limit    int    `json:"limit"`
	Used     int    `json:"used"`
	Provider string `json:"provider"`
	// 开发期假回答时给一句说明,App 显示在对话页顶部
	Notice string `json:"notice,omitempty"`
}

func (e Member) quota(c *gin.Context, used int) quotaResp {
	t := service.NewTeacher(memberCfg)
	q := quotaResp{Limit: memberCfg.AskDailyLimit, Used: used, Provider: t.Name()}
	if t.Name() == "mock" {
		q.Notice = "AI 老师还在开发:现在的回答是从讲义里直接摘的"
	}
	return q
}

// AskQuota 今天还能问几次
func (e Member) AskQuota(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	e.OK(e.quota(c, service.CountAsksToday(db, memberId(c), 0, time.Now())), "")
}

// Ask 问 AI 老师 {entryId, stage, intent, question}
func (e Member) Ask(c *gin.Context) {
	e.MakeContext(c)
	var in service.AskInput
	if err := c.ShouldBindJSON(&in); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	in.Question = strings.TrimSpace(in.Question)
	switch in.Intent {
	case "", service.IntentExample, service.IntentSimpler, service.IntentQuiz:
	default:
		e.Error(422, nil, "不认识的快捷回复")
		return
	}
	if in.Intent == "" && in.Question == "" {
		e.Error(422, nil, "说说你想问什么")
		return
	}
	if len([]rune(in.Question)) > 300 {
		e.Error(422, nil, "问题太长了,300 字以内")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	mid, now := memberId(c), time.Now()
	used := service.CountAsksToday(db, mid, 0, now)
	if used >= memberCfg.AskDailyLimit {
		e.Error(429, nil, "今天的提问次数用完了,明天再来问吧")
		return
	}
	g, err := service.BuildGrounding(db, in.EntryId, in.Stage)
	if err != nil {
		e.fail(err, "读取知识点失败")
		return
	}
	in.Seq = service.CountAsksToday(db, mid, in.EntryId, now)
	t := service.NewTeacher(memberCfg)
	res, err := t.Answer(c.Request.Context(), in, g)
	if err != nil {
		e.fail(err, "AI 老师暂时答不上来,稍后再试")
		return
	}
	if g == nil && in.Question != "" {
		if s := service.SuggestEntry(db, in.Question); s != nil {
			res.Suggest = s
			res.Answer = "这个问题在「" + s.Name + "」这一篇里讲过,点下面的按钮打开看看,看完再来问我细节。"
		}
	}
	rec := models.WikiAsk{MemberId: mid, EntryId: in.EntryId, Stage: in.Stage, Intent: in.Intent,
		Question: in.Question, Answer: res.Answer, Provider: t.Name(), CreatedAt: now}
	if err := db.Create(&rec).Error; err != nil {
		e.fail(err, "保存失败")
		return
	}
	e.OK(gin.H{"answer": res.Answer, "suggest": res.Suggest, "quota": e.quota(c, used+1)}, "")
}

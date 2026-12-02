package service

import (
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// AppWord 给 App 的单词卡
type AppWord struct {
	Id        int    `json:"id"`
	Word      string `json:"word"`
	Phonetic  string `json:"phonetic"`
	Pos       string `json:"pos"`
	Meaning   string `json:"meaning"`
	Example   string `json:"example"`
	ExampleZh string `json:"exampleZh"`
	Stage     string `json:"stage"`
	Theme     string `json:"theme"`
	AudioUrl  string `json:"audioUrl,omitempty"`
}

// StageWords 某学段的词(lower=true 时连更低学段的一起,给"复习之前学段的词"用)
func StageWords(db *gorm.DB, stage string, lower bool) ([]AppWord, error) {
	stages := []string{stage}
	if lower {
		stages = nil
		for _, s := range StageOrder() {
			stages = append(stages, s)
			if s == stage {
				break
			}
		}
	}
	var list []models.WikiWord
	if err := db.Where("status = ? AND stage in ?", "published", stages).Order("sort asc, id asc").Find(&list).Error; err != nil {
		return nil, err
	}
	audio := map[int]string{}
	var ids []int
	for _, w := range list {
		if w.AudioId > 0 {
			ids = append(ids, w.AudioId)
		}
	}
	if len(ids) > 0 {
		var ms []models.WikiMedia
		db.Where("id in ?", ids).Find(&ms)
		for _, m := range ms {
			audio[m.Id] = MediaURL(m.Path)
		}
	}
	out := make([]AppWord, 0, len(list))
	for _, w := range list {
		out = append(out, AppWord{Id: w.Id, Word: w.Word, Phonetic: w.Phonetic, Pos: w.Pos, Meaning: w.Meaning,
			Example: w.Example, ExampleZh: w.ExampleZh, Stage: w.Stage, Theme: w.Theme, AudioUrl: audio[w.AudioId]})
	}
	return out, nil
}

// UpsertWord 后台导入:按拼写找,有就改,没有就建
func UpsertWord(db *gorm.DB, in models.WikiWord) (*models.WikiWord, error) {
	in.Word = strings.TrimSpace(in.Word)
	if in.Word == "" || in.Meaning == "" {
		return nil, userErr(422, "单词和释义必填")
	}
	ok := false
	for _, s := range StageOrder() {
		if s == in.Stage {
			ok = true
		}
	}
	if !ok {
		return nil, userErr(422, "学段不对")
	}
	if in.Status == "" {
		in.Status = "published"
	}
	var m models.WikiWord
	if err := db.Where("word = ?", in.Word).Limit(1).Find(&m).Error; err != nil {
		return nil, err
	}
	in.Id, in.CreatedAt = m.Id, m.CreatedAt
	if err := db.Save(&in).Error; err != nil {
		return nil, err
	}
	return &in, nil
}

// SaveWordProgress 存一个词的背诵进度;账号里已有更新的就不覆盖
func SaveWordProgress(db *gorm.DB, memberId, wordId int, it ReviewItem) error {
	if wordId <= 0 || it.Last <= 0 || it.Step < 0 || it.Step > 20 {
		return userErr(422, "单词记录不完整")
	}
	return saveWordProgress(db, memberId, wordId, it)
}

func saveWordProgress(tx *gorm.DB, memberId, wordId int, it ReviewItem) error {
	var r models.WikiWordProgress
	if err := tx.Where("member_id = ? AND word_id = ?", memberId, wordId).Limit(1).Find(&r).Error; err != nil {
		return err
	}
	last := time.UnixMilli(it.Last)
	if r.Id > 0 && !last.After(r.LastAt) {
		return nil
	}
	r.MemberId, r.WordId, r.Step, r.DueAt, r.LastAt = memberId, wordId, it.Step, time.UnixMilli(it.Due), last
	return tx.Save(&r).Error
}

func loadWordProgress(db *gorm.DB, memberId int) (map[string]ReviewItem, error) {
	var rs []models.WikiWordProgress
	if err := db.Where("member_id = ?", memberId).Find(&rs).Error; err != nil {
		return nil, err
	}
	out := map[string]ReviewItem{}
	for _, r := range rs {
		out[strconv.Itoa(r.WordId)] = ReviewItem{Step: r.Step, Due: r.DueAt.UnixMilli(), Last: r.LastAt.UnixMilli()}
	}
	return out, nil
}

package models

import "time"

// 阶段 4:单词卡。
//
// WikiWord 词库:一个词只放在它第一次该学的学段(primary/junior/senior/college/graduate)。
// 内容来源 content/words/words.json,经 content/words/import.py 用后台接口导入;朗读是 media 里的音频。
type WikiWord struct {
	Id        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Word      string    `json:"word" gorm:"size:64;uniqueIndex"`
	Phonetic  string    `json:"phonetic" gorm:"size:64;comment:英式音标"`
	Pos       string    `json:"pos" gorm:"size:32;comment:词性 n. v. adj. …"`
	Meaning   string    `json:"meaning" gorm:"size:255;comment:中文释义"`
	Example   string    `json:"example" gorm:"size:255"`
	ExampleZh string    `json:"exampleZh" gorm:"size:255"`
	Stage     string    `json:"stage" gorm:"size:16;index;comment:第一次该学的学段"`
	Theme     string    `json:"theme" gorm:"size:32;comment:主题"`
	AudioId   int       `json:"audioId" gorm:"comment:单词朗读(wiki_media)"`
	Sort      int       `json:"sort"`
	Status    string    `json:"status" gorm:"size:16;default:published"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (WikiWord) TableName() string { return "wiki_word" }

// WikiWordProgress 学员背单词的进度,规则和知识点复习一样(App 的 utils/review.ts),这里只存结果。
type WikiWordProgress struct {
	Id       int       `json:"id" gorm:"primaryKey;autoIncrement"`
	MemberId int       `json:"memberId" gorm:"uniqueIndex:idx_wordprog_member_word"`
	WordId   int       `json:"wordId" gorm:"uniqueIndex:idx_wordprog_member_word"`
	Step     int       `json:"step"`
	DueAt    time.Time `json:"dueAt"`
	LastAt   time.Time `json:"lastAt"`
}

func (WikiWordProgress) TableName() string { return "wiki_word_progress" }

package models

import "go-admin/common/models"

// 阶段 2 样板间:按学段写的讲解卡、题目、媒体文件。
//
// 一个知识点(wiki_entry)对每个学段(primary/junior/senior/college/graduate,见 service/stages.go)
// 最多一张讲解卡;没有卡的学段在 App 上回落到条目的 Markdown 正文。
// "没看懂 → 换个更简单的讲法"取的是更低一个学段的卡,不单独存"简单版"。

// WikiCard 讲解卡。正文是若干"屏",每屏若干内容块,整体存成 JSON(结构见 service/card.go)。
type WikiCard struct {
	models.Model
	EntryId int    `json:"entryId" gorm:"uniqueIndex:idx_card_entry_stage;comment:知识点(条目)id"`
	Stage   string `json:"stage" gorm:"size:16;uniqueIndex:idx_card_entry_stage;comment:学段编码"`
	Title   string `json:"title" gorm:"size:64;comment:顶栏标题(空=用知识点名),小学可起故事名"`
	Screens string `json:"screens" gorm:"type:text;comment:分屏内容块 JSON"`
	Status  string `json:"status" gorm:"size:16;default:draft;comment:状态(draft/published)"`
	// 制作耗时(分钟),阶段 2 要量出一张卡的真实成本:文案 / 图 / 动图 / 视频分开记
	CostText  int `json:"costText" gorm:"comment:文案耗时(分钟)"`
	CostImage int `json:"costImage" gorm:"comment:配图耗时(分钟)"`
	CostAnim  int `json:"costAnim" gorm:"comment:动图耗时(分钟)"`
	CostVideo int `json:"costVideo" gorm:"comment:视频/音频耗时(分钟)"`
	models.ModelTime
	models.ControlBy
}

func (WikiCard) TableName() string { return "wiki_card" }

// WikiQuestion 练习题。Stage 为空表示所有学段通用。
// 题型:choice 单选 / fill 填空 / order 连词成句;选项和答案按题型存 JSON(见 service/question.go)。
type WikiQuestion struct {
	models.Model
	EntryId     int    `json:"entryId" gorm:"index;comment:知识点(条目)id"`
	Stage       string `json:"stage" gorm:"size:16;index;comment:学段编码(空=通用)"`
	Type        string `json:"type" gorm:"size:16;comment:题型 choice/fill/order"`
	Prompt      string `json:"prompt" gorm:"size:255;comment:题目要求,如:选出正确的一句"`
	Context     string `json:"context" gorm:"size:255;comment:中文情境,如:他把钥匙丢了,现在进不了门。"`
	Stem        string `json:"stem" gorm:"size:512;comment:题干(填空题用 ___ 标出空)"`
	Options     string `json:"options" gorm:"type:text;comment:选项 JSON:choice=选项文字数组,order=打乱的词块数组"`
	Answer      string `json:"answer" gorm:"type:text;comment:答案 JSON:choice=正确选项下标,fill=可接受答案数组,order=正确词序数组"`
	Explanation string `json:"explanation" gorm:"type:text;comment:解析(大白话)"`
	Sort        int    `json:"sort" gorm:"comment:排序"`
	Status      string `json:"status" gorm:"size:16;default:published;comment:状态(draft/published)"`
	models.ModelTime
	models.ControlBy
}

func (WikiQuestion) TableName() string { return "wiki_question" }

// WikiMedia 上传的媒体文件。文件放 server/static/uploads/ 下,这里只存相对路径;
// 对外地址 /api/v1/media/<path>(不需要登录)。
type WikiMedia struct {
	models.Model
	Kind     string `json:"kind" gorm:"size:16;index;comment:image/gif/video/audio"`
	Name     string `json:"name" gorm:"size:255;comment:原文件名或说明"`
	Path     string `json:"path" gorm:"size:255;uniqueIndex;comment:相对 static/uploads 的路径"`
	Mime     string `json:"mime" gorm:"size:64"`
	Size     int64  `json:"size" gorm:"comment:字节数"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Duration int    `json:"duration" gorm:"comment:时长(秒),动图/视频/音频"`
	models.ModelTime
	models.ControlBy
}

func (WikiMedia) TableName() string { return "wiki_media" }

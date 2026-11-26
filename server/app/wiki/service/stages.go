package service

import (
	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// 学段:App 首次打开时让用户选的五档。每个学段由 wiki_level 里 grade 体系的若干年级组成,
// 学段的 CEFR 区间取这些年级区间的并集,知识地图按这个区间筛内容。
// 年级和 CEFR 的对应关系仍以数据库为准(后台可改),这里只定义学段怎么分组和怎么展示。

// StageGrade 学段里的一个年级
type StageGrade struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Stage 学段
type Stage struct {
	Code    string       `json:"code"`
	Name    string       `json:"name"`
	Letter  string       `json:"letter"` // 选学段卡片上的大字
	Desc    string       `json:"desc"`
	Theme   string       `json:"theme"` // kids / teen / pro,App 按它切换配色
	CefrMin int          `json:"cefrMin"`
	CefrMax int          `json:"cefrMax"`
	Grades  []StageGrade `json:"grades"`
}

var stageDefs = []struct {
	code, name, letter, desc, theme string
	grades                          []string
}{
	{"primary", "小学", "小", "1–6 年级 · 故事、儿歌、动画", "kids", []string{"G1", "G2", "G3", "G4", "G5", "G6"}},
	{"junior", "初中", "初", "7–9 年级 · 大白话讲语法", "teen", []string{"G7", "G8", "G9"}},
	{"senior", "高中", "高", "10–12 年级 · 考点和长难句", "teen", []string{"G10", "G11", "G12"}},
	{"college", "大学", "大", "四六级 · 场景英语", "pro", []string{"COLLEGE"}},
	{"graduate", "研究生", "研", "考研 · 论文读写", "pro", []string{"GRAD"}},
}

// LoadStages 读出五个学段及各自的 CEFR 区间
func LoadStages(db *gorm.DB) ([]Stage, error) {
	var sys models.LevelSystem
	if err := db.Where("code = ?", "grade").First(&sys).Error; err != nil {
		return nil, err
	}
	var levels []models.Level
	if err := db.Where("system_id = ?", sys.Id).Find(&levels).Error; err != nil {
		return nil, err
	}
	byCode := map[string]models.Level{}
	for _, l := range levels {
		byCode[l.Code] = l
	}
	out := make([]Stage, 0, len(stageDefs))
	for _, d := range stageDefs {
		st := Stage{Code: d.code, Name: d.name, Letter: d.letter, Desc: d.desc, Theme: d.theme, Grades: []StageGrade{}}
		for _, g := range d.grades {
			l, ok := byCode[g]
			if !ok {
				continue
			}
			st.Grades = append(st.Grades, StageGrade{Code: l.Code, Name: l.Name})
			if st.CefrMin == 0 || l.CefrMin < st.CefrMin {
				st.CefrMin = l.CefrMin
			}
			if l.CefrMax > st.CefrMax {
				st.CefrMax = l.CefrMax
			}
		}
		if len(st.Grades) == 0 {
			continue // 数据库里没有对应年级,不展示这个学段
		}
		out = append(out, st)
	}
	return out, nil
}

// FindStage 按编码找学段;找不到返回 nil
func FindStage(stages []Stage, code string) *Stage {
	for i := range stages {
		if stages[i].Code == code {
			return &stages[i]
		}
	}
	return nil
}

// ensureGradLevel 给 grade 体系补一档"研究生"(B2–C2),放在"大学"后面。幂等。
func ensureGradLevel(db *gorm.DB) error {
	var sys models.LevelSystem
	if err := db.Where("code = ?", "grade").First(&sys).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil // 等级体系还没初始化,seedLevels 之后下次启动再补
		}
		return err
	}
	var cnt int64
	if err := db.Model(&models.Level{}).Where("system_id = ? AND code = ?", sys.Id, "GRAD").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		sort := 0
		var college models.Level
		if err := tx.Where("system_id = ? AND code = ?", sys.Id, "COLLEGE").First(&college).Error; err == nil {
			sort = college.Sort + 1
			// 大学后面的档位(成人)往后挪一位,给研究生腾位置
			if err := tx.Model(&models.Level{}).Where("system_id = ? AND sort >= ?", sys.Id, sort).
				Update("sort", gorm.Expr("sort + 1")).Error; err != nil {
				return err
			}
		}
		return tx.Create(&models.Level{SystemId: sys.Id, Code: "GRAD", Name: "研究生", CefrMin: 5, CefrMax: 7, Sort: sort}).Error
	})
}

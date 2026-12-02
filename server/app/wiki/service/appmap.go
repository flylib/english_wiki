package service

import (
	"sort"

	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// 知识地图:章 → 知识点。给 App 的"知识地图"页和"下一个学什么"用。
//
// 分类树最多有四层(章 → 时态组 → 具体时态 → 条目),App 上只展示两层:
// 章节卡片里平铺这一章下面的全部知识点;中间层(如"一般时态")作为知识点的 Group 标签。
// 直接挂在章上的条目是这一章的总览(Intro),不算知识点。

// MapItem 地图上的一个知识点(对应一篇条目)
type MapItem struct {
	EntryId int      `json:"entryId"`
	Name    string   `json:"name"`  // 列表里显示的短名,一般是分类名,如"现在完成时"
	Title   string   `json:"title"` // 条目完整标题,如"现在完成时 (Present Perfect)"
	Summary string   `json:"summary"`
	CefrMin int      `json:"cefrMin"`
	CefrMax int      `json:"cefrMax"`
	Group   string   `json:"group,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	// 这个学段能做的练习题数(该学段的题 + 通用题);复习时没有题的知识点改成"自己回想"
	QuizCount int `json:"quizCount"`
}

// MapChapter 地图上的一章
type MapChapter struct {
	Id    int       `json:"id"`
	Name  string    `json:"name"`
	Intro *MapItem  `json:"intro,omitempty"`
	Items []MapItem `json:"items"`
}

type mapEntryRow struct {
	Id         int
	CategoryId int
	Title      string
	Summary    string
	CefrMin    int
	CefrMax    int
	Sort       int
	HasFigure  bool
}

// BuildMap 按 CEFR 区间 [min, max] 筛出已发布条目并组装知识地图;没有内容的章不出现。
// 给 stage 写了已发布讲解卡的知识点不看 CEFR 也要出现(比如给小学生讲的"现在完成时"),并打上"讲解卡"标签。
func BuildMap(db *gorm.DB, stage string, min, max int) ([]MapChapter, error) {
	var cats []models.WikiCategory
	if err := db.Order("sort asc, id asc").Find(&cats).Error; err != nil {
		return nil, err
	}
	var rows []mapEntryRow
	q := db.Model(&models.WikiEntry{}).
		Select("id, category_id, title, summary, cefr_min, cefr_max, sort, (content_md LIKE '%<svg%') AS has_figure").
		Where("status = ?", "published")
	carded := map[int]bool{}
	if stage != "" {
		var ids []int
		if err := db.Model(&models.WikiCard{}).Where("stage = ? AND status = ?", stage, "published").Pluck("entry_id", &ids).Error; err != nil {
			return nil, err
		}
		for _, id := range ids {
			carded[id] = true
		}
	}
	quiz := map[int]int{}
	{
		type cnt struct {
			EntryId int
			N       int
		}
		var cs []cnt
		qq := db.Model(&models.WikiQuestion{}).Select("entry_id, count(*) AS n").Where("status = ?", "published")
		if stage != "" {
			qq = qq.Where("stage in ?", []string{stage, ""})
		} else {
			qq = qq.Where("stage = ?", "")
		}
		if err := qq.Group("entry_id").Scan(&cs).Error; err != nil {
			return nil, err
		}
		for _, c := range cs {
			quiz[c.EntryId] = c.N
		}
	}
	if min > 0 && max > 0 {
		cond := db.Where("cefr_max >= ? AND cefr_min <= ?", min, max)
		if len(carded) > 0 {
			cond = cond.Or("id in ?", keys(carded))
		}
		q = q.Where(cond)
	}
	if err := q.Order("sort asc, id asc").Scan(&rows).Error; err != nil {
		return nil, err
	}

	children := map[int][]models.WikiCategory{}
	for _, c := range cats {
		children[c.ParentId] = append(children[c.ParentId], c)
	}
	entriesOf := map[int][]mapEntryRow{}
	for _, r := range rows {
		entriesOf[r.CategoryId] = append(entriesOf[r.CategoryId], r)
	}
	for k := range entriesOf {
		list := entriesOf[k]
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Sort != list[j].Sort {
				return list[i].Sort < list[j].Sort
			}
			return list[i].Id < list[j].Id
		})
	}

	toItem := func(r mapEntryRow, name, group string) MapItem {
		it := MapItem{EntryId: r.Id, Name: name, Title: r.Title, Summary: r.Summary, CefrMin: r.CefrMin, CefrMax: r.CefrMax, Group: group, QuizCount: quiz[r.Id]}
		if carded[r.Id] {
			it.Tags = append(it.Tags, "讲解卡")
		}
		if r.HasFigure {
			it.Tags = append(it.Tags, "图解")
		}
		return it
	}

	var walk func(cat models.WikiCategory, group string, out *[]MapItem)
	walk = func(cat models.WikiCategory, group string, out *[]MapItem) {
		list := entriesOf[cat.Id]
		for _, r := range list {
			name := r.Title
			if len(list) == 1 {
				name = cat.Name
			}
			*out = append(*out, toItem(r, name, group))
		}
		for _, ch := range children[cat.Id] {
			walk(ch, group, out)
		}
	}

	chapters := []MapChapter{}
	for _, root := range children[0] {
		ch := MapChapter{Id: root.Id, Name: root.Name, Items: []MapItem{}}
		if list := entriesOf[root.Id]; len(list) > 0 {
			intro := toItem(list[0], list[0].Title, "")
			ch.Intro = &intro
		}
		for _, sub := range children[root.Id] {
			group := ""
			if len(children[sub.Id]) > 0 {
				group = sub.Name // 有下级的二级分类(如"一般时态")当分组标签
			}
			walk(sub, group, &ch.Items)
		}
		if ch.Intro == nil && len(ch.Items) == 0 {
			continue
		}
		chapters = append(chapters, ch)
	}
	return chapters, nil
}

func keys(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

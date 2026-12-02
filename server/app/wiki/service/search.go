package service

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// 搜索:App 顶部的搜索框。知识点按"标题 > 分类名 > 导读 > 正文"打分;单词按拼写和释义。
// 数据量小(百来篇),直接 LIKE 粗筛再在内存里打分,不上全文索引。

type SearchHit struct {
	EntryId int    `json:"entryId"`
	Name    string `json:"name"`    // 分类名(知识地图里显示的短名)
	Title   string `json:"title"`   // 条目标题
	Summary string `json:"summary"` // 导读
	Snippet string `json:"snippet"` // 正文里命中的那一小段
	InStage bool   `json:"inStage"` // 在当前学段的知识地图里
}

type WordHit struct {
	Id       int    `json:"id"`
	Word     string `json:"word"`
	Phonetic string `json:"phonetic"`
	Pos      string `json:"pos"`
	Meaning  string `json:"meaning"`
	Stage    string `json:"stage"`
}

type SearchResult struct {
	Entries []SearchHit `json:"entries"`
	Words   []WordHit   `json:"words"`
}

var (
	svgBlockRe = regexp.MustCompile(`(?s)<svg\b.*?</svg>`)
	htmlTagRe  = regexp.MustCompile(`<[^>]+>`)
	mdMarkRe   = regexp.MustCompile("[#*`>|_~]+")
	spaceRe    = regexp.MustCompile(`\s+`)
)

// plainOf Markdown 正文 → 纯文字(去掉 SVG、HTML 标签、Markdown 符号),用来取片段
func plainOf(md string) string {
	s := svgBlockRe.ReplaceAllString(md, " ")
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = mdMarkRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "---", " ")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// snippetAround 取命中位置前后一小段
func snippetAround(text, q string, width int) string {
	lower := strings.ToLower(text)
	i := strings.Index(lower, strings.ToLower(q))
	if i < 0 {
		return ""
	}
	r := []rune(text)
	pos := utf8.RuneCountInString(text[:i])
	start, end := pos-width/3, pos+utf8.RuneCountInString(q)+width*2/3
	if start < 0 {
		start = 0
	}
	if end > len(r) {
		end = len(r)
	}
	out := string(r[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(r) {
		out += "…"
	}
	return out
}

// Search q 至少 1 个字;stageItems 是当前学段知识地图里的 entryId(用来标"在你的学段里",并排在前面)
func Search(db *gorm.DB, q string, stageItems map[int]bool, limit int) (*SearchResult, error) {
	q = strings.TrimSpace(q)
	res := &SearchResult{Entries: []SearchHit{}, Words: []WordHit{}}
	if q == "" {
		return res, nil
	}
	like := "%" + strings.ToLower(q) + "%"

	type row struct {
		Id        int
		Title     string
		Summary   string
		ContentMd string
		CatName   string
	}
	var rows []row
	if err := db.Table("wiki_entry e").
		Select("e.id, e.title, e.summary, e.content_md, c.name AS cat_name").
		Joins("JOIN wiki_category c ON c.id = e.category_id").
		Where("e.status = ? AND e.deleted_at IS NULL", "published").
		Where("LOWER(e.title) LIKE ? OR LOWER(e.summary) LIKE ? OR LOWER(e.content_md) LIKE ? OR LOWER(c.name) LIKE ?", like, like, like, like).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	lq := strings.ToLower(q)
	type scored struct {
		hit   SearchHit
		score int
	}
	var list []scored
	for _, r := range rows {
		score := 0
		if strings.Contains(strings.ToLower(r.Title), lq) {
			score += 100
			if strings.HasPrefix(strings.ToLower(r.Title), lq) {
				score += 30
			}
		}
		if strings.Contains(strings.ToLower(r.CatName), lq) {
			score += 60
		}
		if strings.Contains(strings.ToLower(r.Summary), lq) {
			score += 30
		}
		plain := plainOf(r.ContentMd)
		n := strings.Count(strings.ToLower(plain), lq)
		if n > 5 {
			n = 5
		}
		score += n * 4
		if score == 0 {
			continue // 只在 SVG 或标签里出现
		}
		in := stageItems[r.Id]
		if in {
			score += 20
		}
		list = append(list, scored{SearchHit{EntryId: r.Id, Name: r.CatName, Title: r.Title, Summary: r.Summary,
			Snippet: snippetAround(plain, q, 60), InStage: in}, score})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].score > list[j].score })
	for i, s := range list {
		if i >= limit {
			break
		}
		res.Entries = append(res.Entries, s.hit)
	}

	var words []models.WikiWord
	if err := db.Where("status = ? AND (LOWER(word) LIKE ? OR meaning LIKE ?)", "published", like, "%"+q+"%").
		Order("LENGTH(word) asc, id asc").Limit(limit).Find(&words).Error; err != nil {
		return nil, err
	}
	for _, w := range words {
		res.Words = append(res.Words, WordHit{Id: w.Id, Word: w.Word, Phonetic: w.Phonetic, Pos: w.Pos, Meaning: w.Meaning, Stage: w.Stage})
	}
	return res, nil
}

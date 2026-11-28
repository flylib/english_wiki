package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// AI 老师。
//
// 回答以内容库为依据:先把当前知识点(该学段的讲解卡 + Markdown 正文 + 练习题)整理成 Grounding,
// 再交给 Teacher 回答。现在只有 MockTeacher(开发期假回答:直接从讲义里挑最相关的内容);
// 接大模型时新写一个 Teacher,把 Grounding 放进系统提示词,接口和 App 都不用改。

// 快捷回复
const (
	IntentExample = "example" // 再举个例子
	IntentSimpler = "simpler" // 还是没懂
	IntentQuiz    = "quiz"    // 出道题考我
)

type AskInput struct {
	EntryId  int    `json:"entryId"`
	Stage    string `json:"stage"`
	Intent   string `json:"intent"`
	Question string `json:"question"`
	// 今天在这个知识点上已经问过几次(假回答用它轮换例子和题目,不重复)
	Seq int `json:"-"`
}

type GroundSection struct {
	Title string
	Text  string
}

// Grounding 回答时能用的讲义内容
type Grounding struct {
	EntryId   int
	Title     string
	Summary   string
	StageName string
	Sections  []GroundSection
	Examples  []string   // 例句(英文 + 中文)
	Plain     []string   // 讲解卡里的大白话,按学段由低到高:最前面的最简单
	Questions []Question // 该学段能做的题
}

type AskResult struct {
	Answer string `json:"answer"`
	// 回答里提到的另一个知识点(没带知识点提问时,帮着找到相关的那篇)
	Suggest *LastItem `json:"suggest,omitempty"`
}

type Teacher interface {
	Name() string
	Answer(ctx context.Context, in AskInput, g *Grounding) (AskResult, error)
}

// NewTeacher 按配置选模型。现在只有 mock。
func NewTeacher(cfg MemberConfig) Teacher {
	return MockTeacher{}
}

// BuildGrounding 整理一个知识点的讲义;entryId 为 0 时返回 nil(没有带知识点的提问)
func BuildGrounding(db *gorm.DB, entryId int, stage string) (*Grounding, error) {
	if entryId <= 0 {
		return nil, nil
	}
	var m models.WikiEntry
	if err := db.Where("id = ? AND status = ?", entryId, "published").First(&m).Error; err != nil {
		return nil, userErr(404, "这个知识点不存在或还没发布")
	}
	g := &Grounding{EntryId: m.Id, Title: m.Title, Summary: m.Summary}
	if stages, err := LoadStages(db); err == nil {
		if st := FindStage(stages, stage); st != nil {
			g.StageName = st.Name
		}
	}
	for _, sec := range ParseLesson(m.ContentMd, func(int) string { return "" }) {
		var parts []string
		for _, b := range sec.Blocks {
			if t := blockText(b); t != "" {
				parts = append(parts, t)
			}
			if sec.Title == "例子" && b.Type == "list" {
				for _, it := range b.Items {
					if t := spansText(it.Spans); t != "" {
						g.Examples = append(g.Examples, t)
					}
				}
			}
		}
		g.Sections = append(g.Sections, GroundSection{Title: sec.Title, Text: strings.Join(parts, "\n")})
	}

	// 讲解卡:当前学段及更低学段的大白话(没看懂时往简单里讲),当前学段卡里的例句优先
	var cards []models.WikiCard
	db.Where("entry_id = ? AND status = ?", entryId, "published").Find(&cards)
	byStage := map[string]models.WikiCard{}
	for _, cd := range cards {
		byStage[cd.Stage] = cd
	}
	order := StageOrder()
	upto := len(order) - 1
	for i, s := range order {
		if s == stage {
			upto = i
		}
	}
	var cardExamples []string
	for i := 0; i <= upto; i++ {
		cd, ok := byStage[order[i]]
		if !ok {
			continue
		}
		screens, err := ParseScreens(cd.Screens)
		if err != nil {
			continue
		}
		for _, sc := range screens {
			for _, b := range sc.Blocks {
				switch b.Type {
				case "plain":
					if b.Text != "" {
						g.Plain = append(g.Plain, b.Text)
					}
				case "sentence":
					if order[i] == stage && b.En != "" {
						cardExamples = append(cardExamples, strings.TrimSpace(b.En+" "+b.Zh))
					}
				case "examples":
					if order[i] == stage {
						for _, it := range b.Items {
							cardExamples = append(cardExamples, strings.TrimSpace(it.En+" "+it.Zh))
						}
					}
				}
			}
		}
	}
	g.Examples = append(cardExamples, g.Examples...)

	var qs []models.WikiQuestion
	db.Where("entry_id = ? AND status = ? AND stage in ?", entryId, "published", []string{stage, ""}).
		Order("sort asc, id asc").Find(&qs)
	for _, q := range qs {
		if v, err := ToQuestion(q); err == nil {
			g.Questions = append(g.Questions, v)
		}
	}
	return g, nil
}

// CountAsksToday 今天问了几次;entryId > 0 时只数这个知识点
func CountAsksToday(db *gorm.DB, memberId, entryId int, now time.Time) int {
	var n int64
	q := db.Model(&models.WikiAsk{}).Where("member_id = ? AND created_at >= ?", memberId, startOfDay(now))
	if entryId > 0 {
		q = q.Where("entry_id = ?", entryId)
	}
	q.Count(&n)
	return int(n)
}

// ---------- 开发期假回答 ----------

type MockTeacher struct{}

func (MockTeacher) Name() string { return "mock" }

func (t MockTeacher) Answer(_ context.Context, in AskInput, g *Grounding) (AskResult, error) {
	if g == nil {
		return AskResult{Answer: "先告诉我你在学哪个知识点吧:在知识地图里打开一篇讲解,再点右上角的 AI,我就按那一篇给你讲。"}, nil
	}
	switch in.Intent {
	case IntentExample:
		return AskResult{Answer: t.example(in, g)}, nil
	case IntentSimpler:
		return AskResult{Answer: t.simpler(in, g)}, nil
	case IntentQuiz:
		return AskResult{Answer: t.quiz(in, g)}, nil
	}
	return AskResult{Answer: t.free(in, g)}, nil
}

func (MockTeacher) example(in AskInput, g *Grounding) string {
	if len(g.Examples) == 0 {
		return fmt.Sprintf("「%s」这一篇还没有现成的例句,我先把要点再说一遍:%s", g.Title, g.Summary)
	}
	var picked []string
	for i := 0; i < 2 && i < len(g.Examples); i++ {
		picked = append(picked, "• "+g.Examples[(in.Seq*2+i)%len(g.Examples)])
	}
	return "再来两个例子:\n\n" + strings.Join(picked, "\n") + "\n\n大声读两遍,留意和「" + shortTitle(g.Title) + "」有关的地方。"
}

func (MockTeacher) simpler(in AskInput, g *Grounding) string {
	var b strings.Builder
	b.WriteString("没关系,换个说法:\n\n")
	if len(g.Plain) > 0 {
		b.WriteString(g.Plain[in.Seq%len(g.Plain)])
	} else {
		b.WriteString(g.Summary)
		if intro := sectionText(g, "介绍"); intro != "" {
			b.WriteString("\n\n" + firstParagraph(intro, 160))
		}
	}
	if len(g.Examples) > 0 {
		b.WriteString("\n\n看一个最简单的例子:" + g.Examples[0])
	}
	return b.String()
}

func (MockTeacher) quiz(in AskInput, g *Grounding) string {
	if len(g.Questions) > 0 {
		q := g.Questions[in.Seq%len(g.Questions)]
		var b strings.Builder
		b.WriteString("来一道题考考你:\n\n")
		if q.Prompt != "" {
			b.WriteString(q.Prompt + "\n")
		}
		if q.Context != "" {
			b.WriteString(q.Context + "\n")
		}
		if q.Stem != "" {
			b.WriteString(q.Stem + "\n")
		}
		var ans string
		switch q.Type {
		case "choice":
			for i, o := range q.Options {
				b.WriteString(fmt.Sprintf("%c. %s\n", 'A'+i, o))
			}
			var idx int
			if json.Unmarshal(q.Answer, &idx) == nil && idx >= 0 && idx < len(q.Options) {
				ans = string(rune('A' + idx))
			}
		case "fill":
			var list []string
			if json.Unmarshal(q.Answer, &list) == nil && len(list) > 0 {
				ans = list[0]
			}
		case "order":
			b.WriteString("词块:" + strings.Join(q.Options, " / ") + "\n")
			var list []string
			if json.Unmarshal(q.Answer, &list) == nil {
				ans = strings.Join(list, " ")
			}
		}
		b.WriteString("\n想好了再往下看 ↓\n\n答案:" + ans)
		if q.Explanation != "" {
			b.WriteString("\n" + q.Explanation)
		}
		return b.String()
	}
	// 没有题:挑一句带中文译文的例句出翻译题(只有注释、没有译文的例句跳过)
	for i := 0; i < len(g.Examples); i++ {
		en, zh := splitEnZh(g.Examples[(in.Seq+i)%len(g.Examples)])
		if en != "" && zh != "" {
			return "这一篇还没有练习题,来一道翻译:\n\n把这句话翻成英文:" + zh + "\n\n想好了再往下看 ↓\n\n参考答案:" + en
		}
	}
	return "这一篇还没有练习题。先把「例子」里的句子挡住英文,看着中文自己说一遍,就是很好的练习。"
}

func (MockTeacher) free(in AskInput, g *Grounding) string {
	q := strings.TrimSpace(in.Question)
	best, score := -1, 0
	for i, s := range g.Sections {
		if sc := relevance(q, s.Title+"\n"+s.Text); sc > score {
			best, score = i, sc
		}
	}
	if best < 0 {
		return "这个问题我现在还答不好(AI 老师还在开发,暂时只会从讲义里找答案)。先抓住这一篇的要点:" + g.Summary
	}
	s := g.Sections[best]
	return fmt.Sprintf("讲义「%s」里是这么说的:\n\n%s", s.Title, firstParagraph(s.Text, 260))
}

// SuggestEntry 没带知识点的提问:按标题找最相关的一篇
func SuggestEntry(db *gorm.DB, question string) *LastItem {
	var list []models.WikiEntry
	db.Select("id, title, summary").Where("status = ?", "published").Find(&list)
	best, score := -1, 0
	for i, e := range list {
		if sc := relevance(question, e.Title)*3 + relevance(question, e.Summary); sc > score {
			best, score = i, sc
		}
	}
	if best < 0 || score < 3 {
		return nil
	}
	return &LastItem{EntryId: list[best].Id, Name: list[best].Title}
}

// ---------- 文本小工具 ----------

func blockText(b Block) string {
	switch b.Type {
	case "heading":
		return b.Text
	case "paragraph":
		return spansText(b.Spans)
	case "list":
		var out []string
		for _, it := range b.Items {
			line := spansText(it.Spans)
			for _, sub := range it.Blocks {
				if t := blockText(sub); t != "" {
					line += " " + t
				}
			}
			out = append(out, "• "+line)
		}
		return strings.Join(out, "\n")
	case "table":
		var out []string
		for _, row := range b.Rows {
			var cells []string
			for _, cell := range row {
				cells = append(cells, spansText(cell))
			}
			out = append(out, strings.Join(cells, " | "))
		}
		return strings.Join(out, "\n")
	case "quote":
		var out []string
		for _, sub := range b.Blocks {
			out = append(out, blockText(sub))
		}
		return strings.Join(out, "\n")
	case "code":
		return b.Text
	}
	return ""
}

func spansText(sp []Span) string {
	var b strings.Builder
	for _, s := range sp {
		b.WriteString(s.Text)
	}
	return strings.TrimSpace(b.String())
}

func sectionText(g *Grounding, title string) string {
	for _, s := range g.Sections {
		if s.Title == title {
			return s.Text
		}
	}
	return ""
}

// firstParagraph 取开头一段,超过 n 个字就截断
func firstParagraph(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	cut := string(r[:n])
	if i := strings.LastIndexAny(cut, "。\n"); i > len(cut)/2 {
		_, w := utf8.DecodeRuneInString(cut[i:])
		return strings.TrimSpace(cut[:i+w])
	}
	return cut + "……"
}

var titleParen = regexp.MustCompile(`\s*\(.*\)\s*$`)

func shortTitle(t string) string { return titleParen.ReplaceAllString(t, "") }

// 括号里的注释:"(练 /v/ 和 /w/)" "(所以现在不饿)"
var noteParen = regexp.MustCompile(`\s*[((][^()()]*[))]`)

// splitEnZh "I live in a big city. 我住在一个大城市。(注释)" → 英文, 中文;括号注释不算译文
func splitEnZh(s string) (string, string) {
	s = strings.ReplaceAll(s, "**", "")
	s = noteParen.ReplaceAllString(s, "")
	for i, r := range s {
		if unicode.Is(unicode.Han, r) {
			return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i:])
		}
	}
	return strings.TrimSpace(s), ""
}

// relevance 粗略相关度:问题里的中文两字词和英文单词在文本里出现了几个
func relevance(q, text string) int {
	text = strings.ToLower(text)
	terms := map[string]bool{}
	var han []rune
	flush := func() {
		for i := 0; i+1 < len(han); i++ {
			terms[string(han[i:i+2])] = true
		}
		han = han[:0]
	}
	var word []rune
	flushWord := func() {
		if len(word) >= 3 {
			terms[strings.ToLower(string(word))] = true
		}
		word = word[:0]
	}
	for _, r := range q {
		switch {
		case unicode.Is(unicode.Han, r):
			flushWord()
			han = append(han, r)
		case unicode.IsLetter(r):
			flush()
			word = append(word, r)
		default:
			flush()
			flushWord()
		}
	}
	flush()
	flushWord()
	keys := make([]string, 0, len(terms))
	for k := range terms {
		if !stopTerms[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	n := 0
	for _, k := range keys {
		if strings.Contains(text, k) {
			n++
		}
	}
	return n
}

// 问句里太常见、不说明问题的词
var stopTerms = map[string]bool{
	"什么": true, "怎么": true, "为什": true, "么时": true, "时候": true, "可以": true, "这个": true, "那个": true,
	"一下": true, "就是": true, "还是": true, "不是": true, "我们": true, "你们": true, "他们": true, "老师": true,
	"the": true, "and": true, "what": true, "how": true, "why": true, "you": true,
}

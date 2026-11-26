package service

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"go-admin/app/wiki/models"
)

func TestParseLesson_SectionsAndBold(t *testing.T) {
	md := "开头一句。\n\n## 介绍\n\n**现在完成时**是过去的事,算现在的账。\n\n## 例子\n\n- I **have eaten**.\n- She has gone."
	secs := ParseLesson(md, nil)
	if len(secs) != 3 {
		t.Fatalf("want 3 sections (untitled + 2), got %d: %+v", len(secs), secs)
	}
	if secs[0].Title != "" || secs[1].Title != "介绍" || secs[2].Title != "例子" {
		t.Fatalf("section titles: %q %q %q", secs[0].Title, secs[1].Title, secs[2].Title)
	}
	p := secs[1].Blocks[0]
	if p.Type != "paragraph" || len(p.Spans) != 2 || !p.Spans[0].Bold || p.Spans[0].Text != "现在完成时" {
		t.Fatalf("bold span not parsed: %+v", p.Spans)
	}
	list := secs[2].Blocks[0]
	if list.Type != "list" || list.Ordered || len(list.Items) != 2 {
		t.Fatalf("list: %+v", list)
	}
	if got := list.Items[0].Spans; len(got) != 3 || !got[1].Bold || got[1].Text != "have eaten" {
		t.Fatalf("list item spans: %+v", got)
	}
}

func TestParseLesson_TableNestedListAndBreaks(t *testing.T) {
	md := "| 句式 | 结构 |\n|---|---|\n| 肯定 | 主语 + **have** |\n| 否定 | haven't |\n\n" +
		"1. **打断**:\n   - I **was** taking.\n   - While we were talking.\n2. 第二点\n\n" +
		"第一行<br>第二行"
	secs := ParseLesson(md, nil)
	bl := secs[0].Blocks
	if len(bl) != 3 {
		t.Fatalf("want table, list, paragraph; got %d blocks: %+v", len(bl), bl)
	}
	tb := bl[0]
	if tb.Type != "table" || len(tb.Head) != 2 || len(tb.Rows) != 2 || len(tb.Rows[0]) != 2 {
		t.Fatalf("table: %+v", tb)
	}
	if cell := tb.Rows[0][1]; len(cell) != 2 || !cell[1].Bold || cell[1].Text != "have" {
		t.Fatalf("table cell spans: %+v", cell)
	}
	ol := bl[1]
	if ol.Type != "list" || !ol.Ordered || len(ol.Items) != 2 {
		t.Fatalf("ordered list: %+v", ol)
	}
	if nested := ol.Items[0].Blocks; len(nested) != 1 || nested[0].Type != "list" || len(nested[0].Items) != 2 {
		t.Fatalf("nested list: %+v", ol.Items[0])
	}
	if txt := plainText(bl[2].Spans); txt != "第一行\n第二行" {
		t.Fatalf("<br> should become a line break, got %q", txt)
	}
}

func TestParseLesson_FigureAndStandaloneSVG(t *testing.T) {
	svg := `<svg viewBox="0 0 860 400" xmlns="http://www.w3.org/2000/svg" style="max-width:100%;height:auto;font-family:inherit">` + "\n" +
		`<text fill="var(--color-text-1, #1d2129)">时间</text>` + "\n" +
		`<rect fill="rgb(var(--arcoblue-6, 22,93,255))"/>` + "\n" + `</svg>`
	md := "## 介绍\n\n看图:\n\n" + svg + "\n\n图下面的话。"
	secs := ParseLesson(md, func(i int) string { return "/fig/" + string(rune('0'+i)) })
	bl := secs[0].Blocks
	if len(bl) != 3 || bl[1].Type != "image" || bl[1].URL != "/fig/0" || bl[1].Width != 860 || bl[1].Height != 400 {
		t.Fatalf("image block: %+v", bl)
	}
	out := StandaloneSVG(ExtractFigures(md)[0])
	if strings.Contains(out, "var(") {
		t.Fatalf("css vars left in standalone svg: %s", out)
	}
	for _, want := range []string{`fill="#1d2129"`, `fill="rgb(22,93,255)"`, `width="860"`, `height="400"`, "<?xml"} {
		if !strings.Contains(out, want) {
			t.Fatalf("standalone svg missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "font-family:inherit") || strings.Contains(out, "max-width") {
		t.Fatalf("root style not replaced:\n%s", out)
	}
}

// 回归:拿仓库自带数据库里的全部已发布条目逐篇拆块,确认结构完整、没有漏掉的加粗、表格不缺格、图片数量对得上。
func TestParseLesson_AllEntriesInRepoDB(t *testing.T) {
	path, _ := filepath.Abs("../../../go-admin-db.db")
	if _, err := os.Stat(path); err != nil {
		t.Skip("repo database not found:", path)
	}
	db, err := gorm.Open(sqlite.Open("file:"+path+"?mode=ro"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skip("cannot open repo database:", err)
	}
	var entries []models.WikiEntry
	if err := db.Where("status = ?", "published").Find(&entries).Error; err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Skip("no published entries")
	}
	h2 := regexp.MustCompile(`(?m)^## `)
	for _, e := range entries {
		figs := 0
		secs := ParseLesson(e.ContentMd, func(i int) string { figs++; return "x" })
		if want := len(h2.FindAllString(e.ContentMd, -1)); countTitled(secs) != want {
			t.Errorf("#%d %s: %d titled sections, markdown has %d '## ' headings", e.Id, e.Title, countTitled(secs), want)
		}
		if want := len(ExtractFigures(e.ContentMd)); figs != want {
			t.Errorf("#%d %s: %d image blocks, markdown has %d <svg>", e.Id, e.Title, figs, want)
		}
		for _, s := range secs {
			if s.Title != "" && len(s.Blocks) == 0 {
				t.Errorf("#%d %s: section %q is empty", e.Id, e.Title, s.Title)
			}
			checkBlocks(t, e, s.Blocks)
		}
		for _, f := range ExtractFigures(e.ContentMd) {
			if strings.Contains(StandaloneSVG(f), "var(") {
				t.Errorf("#%d %s: standalone svg still has var()", e.Id, e.Title)
			}
		}
	}
	t.Logf("checked %d published entries", len(entries))
}

func countTitled(secs []Section) int {
	n := 0
	for _, s := range secs {
		if s.Title != "" {
			n++
		}
	}
	return n
}

func checkBlocks(t *testing.T, e models.WikiEntry, blocks []Block) {
	t.Helper()
	checkSpans := func(where string, spans []Span) {
		for _, sp := range spans {
			if strings.Contains(sp.Text, "**") {
				t.Errorf("#%d %s: unrendered ** in %s: %q", e.Id, e.Title, where, sp.Text)
			}
			if strings.Contains(sp.Text, "<svg") || strings.Contains(sp.Text, "@@FIG") {
				t.Errorf("#%d %s: svg leaked into text in %s", e.Id, e.Title, where)
			}
		}
	}
	for _, b := range blocks {
		switch b.Type {
		case "paragraph":
			checkSpans("paragraph", b.Spans)
		case "list":
			for _, it := range b.Items {
				checkSpans("list item", it.Spans)
				checkBlocks(t, e, it.Blocks)
			}
		case "table":
			for _, h := range b.Head {
				checkSpans("table head", h)
			}
			for ri, row := range b.Rows {
				if len(row) != len(b.Head) {
					t.Errorf("#%d %s: table row %d has %d cells, head has %d", e.Id, e.Title, ri, len(row), len(b.Head))
				}
				for _, cell := range row {
					checkSpans("table cell", cell)
				}
			}
		case "quote":
			checkBlocks(t, e, b.Blocks)
		case "image":
			if b.Width == 0 || b.Height == 0 {
				t.Errorf("#%d %s: image without viewBox size", e.Id, e.Title)
			}
		}
	}
}

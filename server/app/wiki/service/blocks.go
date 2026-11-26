package service

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// 把条目的 Markdown 正文拆成"内容块",给 App 和小程序用。
//
// 小程序渲染不了网页里那种 Markdown + 内嵌 SVG,所以后端先拆成结构化的块,
// 三端都用原生组件画。正文按二级标题(## 介绍 / ## 句子结构 …)分成若干段(Section)。
// 正文里内嵌的 <svg> 单独抽出来,作为图片块,由 /app/figure 接口以独立 SVG 文件提供。

// Span 一段行内文字及其样式
type Span struct {
	Text   string `json:"text"`
	Bold   bool   `json:"bold,omitempty"`
	Italic bool   `json:"italic,omitempty"`
	Code   bool   `json:"code,omitempty"`
}

// ListItem 列表的一项:第一段文字放 Spans,其余内容(嵌套列表、后续段落)放 Blocks
type ListItem struct {
	Spans  []Span  `json:"spans"`
	Blocks []Block `json:"blocks,omitempty"`
}

// Block 一个内容块。Type 决定用到哪些字段:
//
//	heading   Level, Text
//	paragraph Spans
//	list      Ordered, Start, Items
//	table     Head, Rows
//	image     URL, Width, Height
//	quote     Blocks
//	code      Text
//	divider   (无)
type Block struct {
	Type    string     `json:"type"`
	Level   int        `json:"level,omitempty"`
	Text    string     `json:"text,omitempty"`
	Spans   []Span     `json:"spans,omitempty"`
	Ordered bool       `json:"ordered,omitempty"`
	Start   int        `json:"start,omitempty"`
	Items   []ListItem `json:"items,omitempty"`
	Head    [][]Span   `json:"head,omitempty"`
	Rows    [][][]Span `json:"rows,omitempty"`
	URL     string     `json:"url,omitempty"`
	Width   int        `json:"width,omitempty"`
	Height  int        `json:"height,omitempty"`
	Blocks  []Block    `json:"blocks,omitempty"`
}

// Section 正文的一段,对应一个二级标题;标题之前的内容是一个 Title 为空的段
type Section struct {
	Title  string  `json:"title"`
	Blocks []Block `json:"blocks"`
}

var (
	svgRe      = regexp.MustCompile(`(?s)<svg\b.*?</svg>`)
	figPlaceRe = regexp.MustCompile(`^@@FIG(\d+)@@$`)
	viewBoxRe  = regexp.MustCompile(`viewBox="\s*[-\d.]+\s+[-\d.]+\s+([\d.]+)\s+([\d.]+)\s*"`)
	brRe       = regexp.MustCompile(`(?i)^<br\s*/?>$`)
	tagRe      = regexp.MustCompile(`<[^>]+>`)
	mdParser   = goldmark.New(goldmark.WithExtensions(extension.Table))
)

// ExtractFigures 按出现顺序取出正文里内嵌的 SVG 源码
func ExtractFigures(md string) []string {
	return svgRe.FindAllString(md, -1)
}

// ParseLesson 把 Markdown 拆成段和块。figureURL 根据图片序号(从 0 开始)给出图片地址。
func ParseLesson(md string, figureURL func(i int) string) []Section {
	figures := ExtractFigures(md)
	idx := 0
	prepared := svgRe.ReplaceAllStringFunc(md, func(string) string {
		s := fmt.Sprintf("\n\n@@FIG%d@@\n\n", idx)
		idx++
		return s
	})

	src := []byte(prepared)
	doc := mdParser.Parser().Parse(text.NewReader(src))
	c := &converter{src: src, figures: figures, figureURL: figureURL}

	sections := []Section{}
	cur := Section{Blocks: []Block{}}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level <= 2 {
			if cur.Title != "" || len(cur.Blocks) > 0 {
				sections = append(sections, cur)
			}
			cur = Section{Title: plainText(c.inlines(h)), Blocks: []Block{}}
			continue
		}
		if b, ok := c.block(n); ok {
			cur.Blocks = append(cur.Blocks, b)
		}
	}
	if cur.Title != "" || len(cur.Blocks) > 0 {
		sections = append(sections, cur)
	}
	return sections
}

type converter struct {
	src       []byte
	figures   []string
	figureURL func(int) string
}

func (c *converter) block(n ast.Node) (Block, bool) {
	switch v := n.(type) {
	case *ast.Heading:
		return Block{Type: "heading", Level: v.Level, Text: plainText(c.inlines(v))}, true

	case *ast.Paragraph, *ast.TextBlock:
		spans := c.inlines(v)
		if m := figPlaceRe.FindStringSubmatch(strings.TrimSpace(plainText(spans))); m != nil {
			var i int
			fmt.Sscanf(m[1], "%d", &i)
			return c.image(i)
		}
		if len(spans) == 0 {
			return Block{}, false
		}
		return Block{Type: "paragraph", Spans: spans}, true

	case *ast.List:
		b := Block{Type: "list", Ordered: v.IsOrdered(), Items: []ListItem{}}
		if v.IsOrdered() && v.Start != 1 {
			b.Start = v.Start
		}
		for it := v.FirstChild(); it != nil; it = it.NextSibling() {
			item := ListItem{Spans: []Span{}}
			first := true
			for ch := it.FirstChild(); ch != nil; ch = ch.NextSibling() {
				switch ch.(type) {
				case *ast.Paragraph, *ast.TextBlock:
					if first {
						item.Spans = c.inlines(ch)
						first = false
						continue
					}
				}
				first = false
				if sub, ok := c.block(ch); ok {
					item.Blocks = append(item.Blocks, sub)
				}
			}
			b.Items = append(b.Items, item)
		}
		return b, true

	case *extast.Table:
		b := Block{Type: "table", Head: [][]Span{}, Rows: [][][]Span{}}
		for row := v.FirstChild(); row != nil; row = row.NextSibling() {
			cells := [][]Span{}
			for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
				cells = append(cells, c.inlines(cell))
			}
			if _, isHead := row.(*extast.TableHeader); isHead {
				b.Head = cells
			} else {
				b.Rows = append(b.Rows, cells)
			}
		}
		return b, true

	case *ast.Blockquote:
		b := Block{Type: "quote", Blocks: []Block{}}
		for ch := v.FirstChild(); ch != nil; ch = ch.NextSibling() {
			if sub, ok := c.block(ch); ok {
				b.Blocks = append(b.Blocks, sub)
			}
		}
		return b, true

	case *ast.FencedCodeBlock, *ast.CodeBlock:
		var sb strings.Builder
		lines := v.Lines()
		for i := 0; i < lines.Len(); i++ {
			seg := lines.At(i)
			sb.Write(seg.Value(c.src))
		}
		return Block{Type: "code", Text: strings.TrimRight(sb.String(), "\n")}, true

	case *ast.ThematicBreak:
		return Block{Type: "divider"}, true

	case *ast.HTMLBlock:
		// 除了已经抽走的 SVG,正文里不该有块级 HTML;万一有,去掉标签只留文字
		var sb strings.Builder
		lines := v.Lines()
		for i := 0; i < lines.Len(); i++ {
			seg := lines.At(i)
			sb.Write(seg.Value(c.src))
		}
		t := strings.TrimSpace(tagRe.ReplaceAllString(sb.String(), ""))
		if t == "" {
			return Block{}, false
		}
		return Block{Type: "paragraph", Spans: []Span{{Text: t}}}, true
	}
	return Block{}, false
}

func (c *converter) image(i int) (Block, bool) {
	if i < 0 || i >= len(c.figures) {
		return Block{}, false
	}
	b := Block{Type: "image"}
	if c.figureURL != nil {
		b.URL = c.figureURL(i)
	}
	if m := viewBoxRe.FindStringSubmatch(c.figures[i]); m != nil {
		var w, h float64
		fmt.Sscanf(m[1], "%g", &w)
		fmt.Sscanf(m[2], "%g", &h)
		b.Width, b.Height = int(w+0.5), int(h+0.5)
	}
	return b, true
}

type style struct{ bold, italic, code bool }

// inlines 把一个块的行内内容转成 Span 列表,相邻同样式的合并
func (c *converter) inlines(n ast.Node) []Span {
	out := []Span{}
	c.walkInline(n, style{}, &out)
	// 去掉首尾空白
	if len(out) > 0 {
		out[0].Text = strings.TrimLeft(out[0].Text, " \t")
		last := len(out) - 1
		out[last].Text = strings.TrimRight(out[last].Text, " \t\n")
	}
	clean := out[:0]
	for _, s := range out {
		if s.Text != "" {
			clean = append(clean, s)
		}
	}
	return clean
}

func (c *converter) walkInline(n ast.Node, st style, out *[]Span) {
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		switch v := ch.(type) {
		case *ast.Text:
			t := string(v.Segment.Value(c.src))
			if v.HardLineBreak() || v.SoftLineBreak() {
				// 正文以中文为主,作者换行都是有意的,两种换行都保留成换行
				t += "\n"
			}
			push(out, t, st)
		case *ast.String:
			push(out, string(v.Value), st)
		case *ast.Emphasis:
			ns := st
			if v.Level >= 2 {
				ns.bold = true
			} else {
				ns.italic = true
			}
			c.walkInline(v, ns, out)
		case *ast.CodeSpan:
			ns := st
			ns.code = true
			var sb strings.Builder
			for t := v.FirstChild(); t != nil; t = t.NextSibling() {
				if tt, ok := t.(*ast.Text); ok {
					sb.Write(tt.Segment.Value(c.src))
				} else if ts, ok := t.(*ast.String); ok {
					sb.Write(ts.Value)
				}
			}
			push(out, sb.String(), ns)
		case *ast.RawHTML:
			var sb strings.Builder
			for i := 0; i < v.Segments.Len(); i++ {
				seg := v.Segments.At(i)
				sb.Write(seg.Value(c.src))
			}
			if brRe.MatchString(strings.TrimSpace(sb.String())) {
				push(out, "\n", st)
			}
		case *ast.AutoLink:
			push(out, string(v.Label(c.src)), st)
		default:
			// 链接、图片说明等:只取里面的文字
			c.walkInline(ch, st, out)
		}
	}
}

func push(out *[]Span, t string, st style) {
	if t == "" {
		return
	}
	if n := len(*out); n > 0 {
		last := &(*out)[n-1]
		if last.Bold == st.bold && last.Italic == st.italic && last.Code == st.code {
			last.Text += t
			return
		}
	}
	*out = append(*out, Span{Text: t, Bold: st.bold, Italic: st.italic, Code: st.code})
}

func plainText(spans []Span) string {
	var sb strings.Builder
	for _, s := range spans {
		sb.WriteString(s.Text)
	}
	return strings.TrimSpace(sb.String())
}

// ---- 独立 SVG ----

var (
	cssVarRe   = regexp.MustCompile(`var\(--[\w-]+\s*,\s*([^()]+?)\s*\)`)
	svgOpenRe  = regexp.MustCompile(`(?s)^<svg\b[^>]*>`)
	styleAttRe = regexp.MustCompile(`\sstyle="[^"]*"`)
)

const figureFont = `-apple-system,BlinkMacSystemFont,'PingFang SC','Hiragino Sans GB','Microsoft YaHei','Helvetica Neue',Arial,sans-serif`

// StandaloneSVG 把正文里内嵌的 SVG 变成能单独当图片打开的文件。
//
// 内嵌时颜色写成 var(--arco 变量, 兜底色),好跟着网页主题变;单独当图片时没有这些变量,
// 小程序的图片组件也不认 var(),所以一律换成兜底色。根节点的 style(max-width、font-family:inherit)
// 对独立文件没意义,换成明确的字体,并按 viewBox 补上宽高。
func StandaloneSVG(src string) string {
	s := src
	for i := 0; i < 4 && cssVarRe.MatchString(s); i++ {
		s = cssVarRe.ReplaceAllString(s, "$1")
	}
	open := svgOpenRe.FindString(s)
	if open == "" {
		return s
	}
	tag := styleAttRe.ReplaceAllString(open, "")
	tag = strings.TrimSuffix(tag, ">")
	if !strings.Contains(tag, "xmlns=") {
		tag += ` xmlns="http://www.w3.org/2000/svg"`
	}
	if m := viewBoxRe.FindStringSubmatch(open); m != nil && !regexp.MustCompile(`\swidth="`).MatchString(tag) {
		tag += fmt.Sprintf(` width="%s" height="%s"`, m[1], m[2])
	}
	tag += ` style="font-family:` + figureFont + `">`
	return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + tag + s[len(open):]
}

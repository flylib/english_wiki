package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"go-admin/app/wiki/models"
)

// 讲解卡的内容结构(wiki_card.screens 存的 JSON)。
//
// 一张卡分若干"屏"(设计稿 04/05:顶部的进度条一格一屏,底部"上一屏 / 下一屏"),
// 每屏是一列卡片式内容块。块的种类对应设计稿里的卡片,App 用原生组件画,三端一致:
//
//	media     动图 / 视频 / 图片(MediaId),Caption 是左上角小标签,如"动图 0:12"
//	plain     大白话(Text)
//	sentence  大号例句卡(En 里用 **…** 标出重点,Zh 翻译,AudioId 朗读)
//	formula   公式条(Parts,每段一个胶囊;**…** 的是重点色)
//	examples  例句列表(Title,Items[].En/Zh/AudioId)
//	mistake   容易错(Title,Wrong 错句,Right 对句,Why 原因)
//	compare   对比(Title,Items[].En 左边 / Zh 右边的说明)
//	chips     一组短语标签(Title,Items[].En)
//	hint      小提示条(Text)
//	text      普通段落(Text),兜底用
//
// 媒体只存 id,接口返回前由 ResolveCardMedia 换成可直接访问的地址。

// CardItem 列表类块里的一项
type CardItem struct {
	En       string `json:"en"`
	Zh       string `json:"zh,omitempty"`
	AudioId  int    `json:"audioId,omitempty"`
	AudioUrl string `json:"audioUrl,omitempty"`
}

// CardMedia 接口返回时补上的媒体信息
type CardMedia struct {
	Url      string `json:"url"`
	Kind     string `json:"kind"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	Duration int    `json:"duration,omitempty"`
}

// CardBlock 讲解卡里的一个内容块
type CardBlock struct {
	Type     string     `json:"type"`
	Title    string     `json:"title,omitempty"`
	Text     string     `json:"text,omitempty"`
	En       string     `json:"en,omitempty"`
	Zh       string     `json:"zh,omitempty"`
	Wrong    string     `json:"wrong,omitempty"`
	Right    string     `json:"right,omitempty"`
	Why      string     `json:"why,omitempty"`
	Caption  string     `json:"caption,omitempty"`
	MediaId  int        `json:"mediaId,omitempty"`
	AudioId  int        `json:"audioId,omitempty"`
	Parts    []string   `json:"parts,omitempty"`
	Items    []CardItem `json:"items,omitempty"`
	Media    *CardMedia `json:"media,omitempty"`
	AudioUrl string     `json:"audioUrl,omitempty"`
}

// CardScreen 一屏
type CardScreen struct {
	Blocks []CardBlock `json:"blocks"`
}

// CardBlockTypes 后台编辑器和校验共用的块类型说明
var CardBlockTypes = map[string]string{
	"media":    "动图 / 视频 / 图片",
	"plain":    "大白话",
	"sentence": "大号例句",
	"formula":  "公式条",
	"examples": "例句列表",
	"mistake":  "容易错",
	"compare":  "对比",
	"chips":    "短语标签",
	"hint":     "小提示",
	"text":     "普通段落",
}

// ParseScreens 解析讲解卡 JSON;空串当作没有内容
func ParseScreens(s string) ([]CardScreen, error) {
	if strings.TrimSpace(s) == "" {
		return []CardScreen{}, nil
	}
	var out []CardScreen
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateScreens 检查每个块必填的字段,返回给编辑看的中文提示(第几屏第几块缺什么)
func ValidateScreens(screens []CardScreen) error {
	if len(screens) == 0 {
		return fmt.Errorf("至少要有一屏")
	}
	for si, sc := range screens {
		if len(sc.Blocks) == 0 {
			return fmt.Errorf("第 %d 屏是空的", si+1)
		}
		for bi, b := range sc.Blocks {
			where := fmt.Sprintf("第 %d 屏第 %d 块", si+1, bi+1)
			if _, ok := CardBlockTypes[b.Type]; !ok {
				return fmt.Errorf("%s:不认识的类型 %q", where, b.Type)
			}
			miss := ""
			switch b.Type {
			case "media":
				if b.MediaId == 0 {
					miss = "媒体文件"
				}
			case "plain", "hint", "text":
				if strings.TrimSpace(b.Text) == "" {
					miss = "文字"
				}
			case "sentence":
				if strings.TrimSpace(b.En) == "" {
					miss = "英文句子"
				}
			case "formula":
				if len(b.Parts) == 0 {
					miss = "公式的各段"
				}
			case "examples", "compare", "chips":
				if len(b.Items) == 0 {
					miss = "列表项"
				}
				for ii, it := range b.Items {
					if strings.TrimSpace(it.En) == "" {
						return fmt.Errorf("%s 第 %d 项:英文不能为空", where, ii+1)
					}
				}
			case "mistake":
				if strings.TrimSpace(b.Wrong) == "" || strings.TrimSpace(b.Right) == "" {
					miss = "错句和对句"
				}
			}
			if miss != "" {
				return fmt.Errorf("%s(%s):缺%s", where, CardBlockTypes[b.Type], miss)
			}
		}
	}
	return nil
}

// MediaURL 媒体文件对外地址(router/app.go 里挂的静态目录)
func MediaURL(path string) string {
	return "/api/v1/media/" + strings.TrimLeft(path, "/")
}

// ResolveCardMedia 把块里的 MediaId / AudioId 换成地址。找不到的媒体(被删了)对应字段留空,App 不显示。
func ResolveCardMedia(db *gorm.DB, screens []CardScreen) error {
	ids := []int{}
	for _, sc := range screens {
		for _, b := range sc.Blocks {
			if b.MediaId > 0 {
				ids = append(ids, b.MediaId)
			}
			if b.AudioId > 0 {
				ids = append(ids, b.AudioId)
			}
			for _, it := range b.Items {
				if it.AudioId > 0 {
					ids = append(ids, it.AudioId)
				}
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	var list []models.WikiMedia
	if err := db.Where("id in ?", ids).Find(&list).Error; err != nil {
		return err
	}
	byId := map[int]models.WikiMedia{}
	for _, m := range list {
		byId[m.Id] = m
	}
	for si := range screens {
		for bi := range screens[si].Blocks {
			b := &screens[si].Blocks[bi]
			if m, ok := byId[b.MediaId]; ok {
				b.Media = &CardMedia{Url: MediaURL(m.Path), Kind: m.Kind, Width: m.Width, Height: m.Height, Duration: m.Duration}
			}
			if m, ok := byId[b.AudioId]; ok {
				b.AudioUrl = MediaURL(m.Path)
			}
			for ii := range b.Items {
				if m, ok := byId[b.Items[ii].AudioId]; ok {
					b.Items[ii].AudioUrl = MediaURL(m.Path)
				}
			}
		}
	}
	return nil
}

// StageOrder 学段从低到高的顺序,"换个更简单的讲法"往前找
func StageOrder() []string {
	out := make([]string, 0, len(stageDefs))
	for _, d := range stageDefs {
		out = append(out, d.code)
	}
	return out
}

// SimplerStage 给定学段和"哪些学段有卡",返回比它低、离它最近的有卡学段;没有返回空串
func SimplerStage(stage string, has map[string]bool) string {
	order := StageOrder()
	idx := -1
	for i, c := range order {
		if c == stage {
			idx = i
		}
	}
	for i := idx - 1; i >= 0; i-- {
		if has[order[i]] {
			return order[i]
		}
	}
	return ""
}

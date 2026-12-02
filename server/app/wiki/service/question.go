package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"go-admin/app/wiki/models"
)

// 练习题(wiki_question)。三种题型的选项和答案都按 JSON 存:
//
//	choice 单选      options = ["He lost his key yesterday.", "He has lost his key.", …]
//	                answer  = 1(正确选项下标)
//	fill   填空      stem 里用 ___ 标空,options 不用(或给出可点选的提示词)
//	                answer  = ["has lost", "'s lost"](可接受的写法,比对时忽略大小写和多余空格)
//	order  连词成句  options = 打乱后的词块 ["finished", "Have", "you", "homework", "your", "?"]
//	                answer  = 正确顺序 ["Have", "you", "finished", "your", "homework", "?"]
//
// 第一版没有账号,答案随题目一起下发、在 App 里判对错;有了账号再改成服务端判分。

var QuestionTypes = map[string]string{
	"choice": "选择题",
	"fill":   "填空题",
	"order":  "连词成句",
}

// Question 给 App 的题目
type Question struct {
	Id          int             `json:"id"`
	EntryId     int             `json:"entryId"`
	Type        string          `json:"type"`
	TypeName    string          `json:"typeName"`
	Prompt      string          `json:"prompt"`
	Context     string          `json:"context,omitempty"`
	Stem        string          `json:"stem,omitempty"`
	Options     []string        `json:"options,omitempty"`
	Answer      json.RawMessage `json:"answer"`
	Explanation string          `json:"explanation"`
}

// ToQuestion 把表里的一行转成 App 用的结构;数据坏了返回错误(这道题不下发)
func ToQuestion(m models.WikiQuestion) (Question, error) {
	q := Question{Id: m.Id, EntryId: m.EntryId, Type: m.Type, TypeName: QuestionTypes[m.Type], Prompt: m.Prompt, Context: m.Context,
		Stem: m.Stem, Explanation: m.Explanation, Answer: json.RawMessage(m.Answer)}
	if strings.TrimSpace(m.Options) != "" {
		if err := json.Unmarshal([]byte(m.Options), &q.Options); err != nil {
			return q, err
		}
	}
	return q, ValidateQuestion(m)
}

// ValidateQuestion 检查题型和答案是否对得上,返回给编辑看的中文提示
func ValidateQuestion(m models.WikiQuestion) error {
	if _, ok := QuestionTypes[m.Type]; !ok {
		return fmt.Errorf("题型只能是 choice / fill / order")
	}
	if m.EntryId == 0 {
		return fmt.Errorf("要选知识点")
	}
	if strings.TrimSpace(m.Prompt) == "" {
		return fmt.Errorf("题目要求不能为空")
	}
	var opts []string
	if strings.TrimSpace(m.Options) != "" {
		if err := json.Unmarshal([]byte(m.Options), &opts); err != nil {
			return fmt.Errorf("选项格式不对")
		}
	}
	switch m.Type {
	case "choice":
		var idx int
		if err := json.Unmarshal([]byte(m.Answer), &idx); err != nil {
			return fmt.Errorf("选择题的答案要是选项序号")
		}
		if len(opts) < 2 {
			return fmt.Errorf("选择题至少两个选项")
		}
		if idx < 0 || idx >= len(opts) {
			return fmt.Errorf("答案序号超出选项范围")
		}
	case "fill":
		var ans []string
		if err := json.Unmarshal([]byte(m.Answer), &ans); err != nil || len(ans) == 0 {
			return fmt.Errorf("填空题至少要有一个可接受的答案")
		}
		if !strings.Contains(m.Stem, "___") {
			return fmt.Errorf("填空题的题干里要用 ___ 标出空")
		}
	case "order":
		var ans []string
		if err := json.Unmarshal([]byte(m.Answer), &ans); err != nil || len(ans) < 2 {
			return fmt.Errorf("连词成句的答案至少两个词块")
		}
		if !sameMultiset(ans, opts) {
			return fmt.Errorf("连词成句的词块和答案用到的词要完全一样")
		}
	}
	return nil
}

func sameMultiset(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	cnt := map[string]int{}
	for _, s := range a {
		cnt[s]++
	}
	for _, s := range b {
		cnt[s]--
		if cnt[s] < 0 {
			return false
		}
	}
	return true
}

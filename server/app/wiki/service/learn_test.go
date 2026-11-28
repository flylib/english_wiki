package service

import (
	"strings"
	"testing"

	"go-admin/app/wiki/models"
)

func TestValidateScreens(t *testing.T) {
	ok := []CardScreen{{Blocks: []CardBlock{
		{Type: "plain", Text: "过去做的事,现在还管用"},
		{Type: "sentence", En: "I **have eaten**."},
		{Type: "examples", Items: []CardItem{{En: "She has lost her key.", Zh: "她把钥匙丢了。"}}},
		{Type: "mistake", Wrong: "I have seen him yesterday.", Right: "I saw him yesterday."},
	}}}
	if err := ValidateScreens(ok); err != nil {
		t.Fatalf("完整的卡不该报错: %v", err)
	}
	cases := []struct {
		screens []CardScreen
		want    string
	}{
		{nil, "至少要有一屏"},
		{[]CardScreen{{}}, "第 1 屏是空的"},
		{[]CardScreen{{Blocks: []CardBlock{{Type: "nope"}}}}, "不认识的类型"},
		{[]CardScreen{{Blocks: []CardBlock{{Type: "media"}}}}, "缺媒体文件"},
		{[]CardScreen{{Blocks: []CardBlock{{Type: "plain", Text: " "}}}}, "缺文字"},
		{[]CardScreen{{Blocks: []CardBlock{{Type: "examples", Items: []CardItem{{Zh: "只有中文"}}}}}}, "英文不能为空"},
		{[]CardScreen{{Blocks: []CardBlock{{Type: "mistake", Wrong: "x"}}}}, "缺错句和对句"},
	}
	for _, c := range cases {
		err := ValidateScreens(c.screens)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("想要包含 %q,实际 %v", c.want, err)
		}
	}
}

func TestSimplerStage(t *testing.T) {
	has := map[string]bool{"primary": true, "senior": true, "graduate": true}
	cases := map[string]string{
		"graduate": "senior", // 跳过没卡的大学
		"senior":   "primary",
		"junior":   "primary",
		"primary":  "",
		"unknown":  "",
	}
	for in, want := range cases {
		if got := SimplerStage(in, has); got != want {
			t.Errorf("SimplerStage(%s) = %q, 想要 %q", in, got, want)
		}
	}
}

func TestValidateQuestion(t *testing.T) {
	good := []models.WikiQuestion{
		{EntryId: 5, Type: "choice", Prompt: "选出正确的一句", Options: `["a","b","c"]`, Answer: `1`},
		{EntryId: 5, Type: "fill", Prompt: "填空", Stem: "She ___ her key.", Answer: `["has lost"]`},
		{EntryId: 5, Type: "order", Prompt: "连词成句", Options: `["you","Have","finished","?"]`, Answer: `["Have","you","finished","?"]`},
	}
	for _, q := range good {
		if err := ValidateQuestion(q); err != nil {
			t.Errorf("%s 不该报错: %v", q.Type, err)
		}
	}
	bad := []struct {
		q    models.WikiQuestion
		want string
	}{
		{models.WikiQuestion{EntryId: 5, Type: "x", Prompt: "p"}, "题型"},
		{models.WikiQuestion{EntryId: 5, Type: "choice", Prompt: "p", Options: `["a","b"]`, Answer: `2`}, "超出"},
		{models.WikiQuestion{EntryId: 5, Type: "choice", Prompt: "p", Options: `["a"]`, Answer: `0`}, "两个选项"},
		{models.WikiQuestion{EntryId: 5, Type: "fill", Prompt: "p", Stem: "没有空", Answer: `["x"]`}, "___"},
		{models.WikiQuestion{EntryId: 5, Type: "fill", Prompt: "p", Stem: "a ___", Answer: `[]`}, "可接受"},
		{models.WikiQuestion{EntryId: 5, Type: "order", Prompt: "p", Options: `["a","b"]`, Answer: `["a","c"]`}, "完全一样"},
		{models.WikiQuestion{Type: "choice", Prompt: "p"}, "知识点"},
	}
	for _, c := range bad {
		err := ValidateQuestion(c.q)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("想要包含 %q,实际 %v", c.want, err)
		}
	}
}

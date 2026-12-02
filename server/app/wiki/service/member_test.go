package service

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go-admin/app/wiki/models"
)

// repoCopy 把仓库数据库拷一份跑 Migrate(建出阶段 3 的新表),测试不碰仓库里的库
func repoCopy(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "..", "go-admin-db.db")
	in, err := os.Open(src)
	if err != nil {
		t.Skipf("repo db not found: %v", err)
	}
	defer in.Close()
	dst := filepath.Join(t.TempDir(), "copy.db")
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
	out.Close()
	return dst
}

func testCfg() MemberConfig {
	return MemberConfig{Secret: []byte("test-secret"), TokenTTL: time.Hour, SmsMode: "fixed", FixedCode: "1234", AskDailyLimit: 3, Teacher: "mock"}
}

func TestPhone(t *testing.T) {
	for in, want := range map[string]string{"13812345678": "13812345678", "+86 138-1234-5678": "13812345678", "8613812345678": "13812345678"} {
		if got, ok := NormalizePhone(in); !ok || got != want {
			t.Errorf("NormalizePhone(%q) = %q %v", in, got, ok)
		}
	}
	for _, bad := range []string{"", "12345678901", "1381234567", "abc"} {
		if _, ok := NormalizePhone(bad); ok {
			t.Errorf("%q 不该通过", bad)
		}
	}
	if MaskPhone("13812345678") != "138****5678" {
		t.Error("打码不对")
	}
}

func TestToken(t *testing.T) {
	cfg := testCfg()
	now := time.Now()
	tok, _, err := IssueToken(cfg, 42, now)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := ParseToken(cfg, tok); err != nil || id != 42 {
		t.Fatalf("ParseToken = %d %v", id, err)
	}
	other := cfg
	other.Secret = []byte("go-admin") // 后台管理员的密钥签的令牌不能当学员令牌用
	if _, err := ParseToken(other, tok); err == nil {
		t.Error("换了密钥还能通过")
	}
	old, _, _ := IssueToken(cfg, 42, now.Add(-2*time.Hour))
	if _, err := ParseToken(cfg, old); err == nil {
		t.Error("过期令牌还能通过")
	}
}

func TestSmsLogin(t *testing.T) {
	db := openDB(t, repoCopy(t))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	cfg := testCfg()
	now := time.Now()
	hint, err := SendCode(db, cfg, "13812345678", now)
	if err != nil || !strings.Contains(hint, "1234") {
		t.Fatalf("SendCode = %q %v", hint, err)
	}
	if _, err := SendCode(db, cfg, "13812345678", now.Add(10*time.Second)); err == nil || !strings.Contains(err.Error(), "秒后再试") {
		t.Errorf("60 秒内重发应该被拦: %v", err)
	}
	if _, err := VerifyCode(db, "13812345678", "0000", now); err == nil || err.Error() != "验证码不对" {
		t.Errorf("错的验证码: %v", err)
	}
	m, err := VerifyCode(db, "13812345678", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	if m.PhoneMask != "138****5678" || m.PhoneHash == nil || strings.Contains(*m.PhoneHash, "1381234") {
		t.Errorf("手机号存储不对: %+v", m)
	}
	if _, err := VerifyCode(db, "13812345678", "1234", now); err == nil {
		t.Error("验证码只能用一次")
	}
	// 再登一次是同一个账号
	SendCode(db, cfg, "13812345678", now.Add(2*time.Minute))
	m2, err := VerifyCode(db, "13812345678", "1234", now.Add(2*time.Minute))
	if err != nil || m2.Id != m.Id {
		t.Fatalf("第二次登录应该是同一个账号: %v %v", m2, err)
	}
	// 输错 5 次作废
	SendCode(db, cfg, "13900000000", now)
	for i := 0; i < 5; i++ {
		VerifyCode(db, "13900000000", "9999", now)
	}
	if _, err := VerifyCode(db, "13900000000", "1234", now); err == nil {
		t.Error("输错 5 次后验证码应该作废")
	}
	// 过期
	SendCode(db, cfg, "13700000000", now)
	if _, err := VerifyCode(db, "13700000000", "1234", now.Add(6*time.Minute)); err == nil {
		t.Error("过期的验证码不该通过")
	}

	// 模拟的小程序登录:同一个 mockId 是同一个账号
	w1, err := WeappLogin(db, cfg, "code-a", "device-12345678", now)
	if err != nil {
		t.Fatal(err)
	}
	w2, _ := WeappLogin(db, cfg, "code-b", "device-12345678", now)
	if w2 == nil || w2.Id != w1.Id || w1.Id == m.Id {
		t.Errorf("模拟小程序登录账号不对: %v %v", w1, w2)
	}
}

func TestProgressMerge(t *testing.T) {
	db := openDB(t, repoCopy(t))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	SendCode(db, testCfg(), "13812345678", now)
	m, err := VerifyCode(db, "13812345678", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	t0 := now.Add(-48 * time.Hour).Truncate(time.Millisecond)
	t1 := now.Add(-24 * time.Hour).Truncate(time.Millisecond)

	// 账号里:知识点 1 昨天学完;题 7 昨天答对了
	SaveProgress(db, m.Id, ProgressInput{EntryId: 1, Learned: true, Feedback: "got", Card: "junior"}, t1)
	RecordAttempt(db, m.Id, 7, 5, true, t1)

	local := LocalState{
		Stage:    "senior",
		Learned:  map[string]int64{"1": t0.UnixMilli(), "2": t1.UnixMilli()},
		Feedback: map[string]FeedbackItem{"1": {V: "not", Card: "senior", At: t0.UnixMilli()}, "3": {V: "not", Card: "senior", At: t1.UnixMilli()}},
		Wrong:    map[string]WrongItem{"7": {EntryId: 5, At: t0.UnixMilli()}, "8": {EntryId: 5, At: t1.UnixMilli()}},
		Last:     &LastItem{EntryId: 3, Name: "一般将来时"},
	}
	for i := 0; i < 2; i++ { // 合并两次结果一样
		if err := MergeLocal(db, m.Id, local); err != nil {
			t.Fatal(err)
		}
	}
	s, err := LoadSnapshot(db, m.Id)
	if err != nil {
		t.Fatal(err)
	}
	if s.Learned["1"] != t0.UnixMilli() {
		t.Errorf("学完时间应取更早的: %v", s.Learned["1"])
	}
	if s.Learned["2"] != t1.UnixMilli() {
		t.Errorf("本机学完的要合并进来: %v", s.Learned)
	}
	if s.Feedback["1"].V != "got" {
		t.Errorf("看懂了吗应取更晚的(账号里昨天选的 got): %+v", s.Feedback["1"])
	}
	if s.Feedback["3"].V != "not" {
		t.Errorf("本机的看懂了吗要合并进来: %+v", s.Feedback)
	}
	if _, ok := s.Wrong["7"]; ok {
		t.Error("题 7 账号里后来答对了,本机更早的错题不该覆盖")
	}
	if w, ok := s.Wrong["8"]; !ok || w.EntryId != 5 {
		t.Errorf("本机错题 8 要合并进来: %+v", s.Wrong)
	}
	var n int64
	db.Model(&models.WikiQuizAttempt{}).Where("member_id = ? AND question_id = ?", m.Id, 8).Count(&n)
	if n != 1 {
		t.Errorf("合并两次只应补一条作答,实际 %d", n)
	}
	if s.Member.Stage != "senior" || s.Last == nil || s.Last.EntryId != 3 {
		t.Errorf("学段和最近在学以本机为准: %+v %+v", s.Member, s.Last)
	}

	// 后来答对 → 移出错题本
	RecordAttempt(db, m.Id, 8, 5, true, now)
	s, _ = LoadSnapshot(db, m.Id)
	if _, ok := s.Wrong["8"]; ok {
		t.Error("答对后应移出错题本")
	}

	if err := ClearProgress(db, m.Id); err != nil {
		t.Fatal(err)
	}
	s, _ = LoadSnapshot(db, m.Id)
	if len(s.Learned)+len(s.Feedback)+len(s.Wrong) != 0 || s.Last != nil {
		t.Errorf("清空后应该没有记录: %+v", s)
	}
}

func TestSplitEnZh(t *testing.T) {
	cases := map[string][2]string{
		"I **have eaten**. 我吃过了。(所以现在不饿)":                           {"I have eaten.", "我吃过了。"},
		"Very well, Victor. Have a wonderful weekend.(练 /v/ 和 /w/)": {"Very well, Victor. Have a wonderful weekend.", ""},
		"Reading is my hobby. 阅读是我的爱好。(动名词)":                        {"Reading is my hobby.", "阅读是我的爱好。"},
	}
	for in, want := range cases {
		en, zh := splitEnZh(in)
		if en != want[0] || zh != want[1] {
			t.Errorf("splitEnZh(%q) = %q, %q", in, en, zh)
		}
	}
}

func TestMockTeacher(t *testing.T) {
	db := openDB(t, repoCopy(t))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	var pp models.WikiEntry
	if err := db.Where("title LIKE ?", "现在完成时%").First(&pp).Error; err != nil {
		t.Skip("仓库库里没有现在完成时")
	}
	g, err := BuildGrounding(db, pp.Id, "junior")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Sections) < 4 || len(g.Examples) == 0 || len(g.Questions) == 0 || len(g.Plain) == 0 {
		t.Fatalf("讲义不全: sections=%d examples=%d questions=%d plain=%d", len(g.Sections), len(g.Examples), len(g.Questions), len(g.Plain))
	}
	teacher := MockTeacher{}
	ctx := context.Background()
	a1, _ := teacher.Answer(ctx, AskInput{EntryId: pp.Id, Intent: IntentExample, Seq: 0}, g)
	a2, _ := teacher.Answer(ctx, AskInput{EntryId: pp.Id, Intent: IntentExample, Seq: 1}, g)
	if !strings.Contains(a1.Answer, "例子") || (len(g.Examples) > 2 && a1.Answer == a2.Answer) {
		t.Errorf("再举个例子应该轮换:\n%s\n---\n%s", a1.Answer, a2.Answer)
	}
	q, _ := teacher.Answer(ctx, AskInput{EntryId: pp.Id, Intent: IntentQuiz}, g)
	if !strings.Contains(q.Answer, "答案") {
		t.Errorf("出题要带答案: %s", q.Answer)
	}
	s, _ := teacher.Answer(ctx, AskInput{EntryId: pp.Id, Intent: IntentSimpler}, g)
	if !strings.Contains(s.Answer, "换个说法") {
		t.Errorf("还是没懂: %s", s.Answer)
	}
	f, _ := teacher.Answer(ctx, AskInput{EntryId: pp.Id, Question: "现在完成时和一般过去时有什么区别"}, g)
	if !strings.Contains(f.Answer, "讲义") {
		t.Errorf("自由提问应该引用讲义: %s", f.Answer)
	}
	if s := SuggestEntry(db, "定语从句里 which 和 that 有什么区别"); s == nil || !strings.Contains(s.Name, "定语从句") {
		t.Errorf("没带知识点时应该找到定语从句那篇: %+v", s)
	}

	// 每篇已发布的条目都能整理出讲义,答案不为空、没有截断出乱码
	var ids []int
	db.Model(&models.WikiEntry{}).Where("status = ?", "published").Pluck("id", &ids)
	for _, id := range ids {
		g, err := BuildGrounding(db, id, "senior")
		if err != nil {
			t.Fatalf("entry %d: %v", id, err)
		}
		for _, in := range []AskInput{{Intent: IntentSimpler}, {Intent: IntentQuiz}, {Question: "注意事项有哪些"}} {
			a, _ := teacher.Answer(ctx, in, g)
			if strings.TrimSpace(a.Answer) == "" || strings.ContainsRune(a.Answer, '�') {
				t.Errorf("entry %d %+v: 回答为空或有乱码: %q", id, in, a.Answer)
			}
		}
	}
	t.Logf("checked %s entries", strconv.Itoa(len(ids)))
}

func TestReviewSync(t *testing.T) {
	db := openDB(t, repoCopy(t))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Millisecond)
	SendCode(db, testCfg(), "13812345678", now)
	m, err := VerifyCode(db, "13812345678", "1234", now)
	if err != nil {
		t.Fatal(err)
	}
	day := 24 * time.Hour
	r1 := ReviewItem{Step: 1, Due: now.Add(3 * day).UnixMilli(), Last: now.UnixMilli()}
	if err := SaveReview(db, m.Id, 5, r1); err != nil {
		t.Fatal(err)
	}
	// 更早的一次复习不能覆盖
	old := ReviewItem{Step: 0, Due: now.Add(day).UnixMilli(), Last: now.Add(-day).UnixMilli()}
	if err := SaveReview(db, m.Id, 5, old); err != nil {
		t.Fatal(err)
	}
	s, _ := LoadSnapshot(db, m.Id)
	if s.Review["5"] != r1 {
		t.Fatalf("更早的复习记录覆盖了更新的: %+v", s.Review["5"])
	}
	// 合并:本机更新的进来,本机更旧的不动;合并两次结果一样
	newer := ReviewItem{Step: 2, Due: now.Add(7 * day).UnixMilli(), Last: now.Add(time.Hour).UnixMilli()}
	local := LocalState{Review: map[string]ReviewItem{"5": old, "6": newer}}
	for i := 0; i < 2; i++ {
		if err := MergeLocal(db, m.Id, local); err != nil {
			t.Fatal(err)
		}
	}
	s, _ = LoadSnapshot(db, m.Id)
	if s.Review["5"] != r1 || s.Review["6"] != newer {
		t.Fatalf("合并结果不对: %+v", s.Review)
	}
	if err := SaveReview(db, m.Id, 0, r1); err == nil {
		t.Error("缺知识点 id 应该报错")
	}
	ClearProgress(db, m.Id)
	s, _ = LoadSnapshot(db, m.Id)
	if len(s.Review) != 0 {
		t.Errorf("清空学习记录时复习进度也要清掉: %+v", s.Review)
	}

	// 知识地图带题数:初中"现在完成时"有 3 道题
	stages, _ := LoadStages(db)
	st := FindStage(stages, "junior")
	chapters, err := BuildMap(db, st.Code, st.CefrMin, st.CefrMax)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ch := range chapters {
		for _, it := range ch.Items {
			if it.EntryId == 5 {
				found = true
				if it.QuizCount != 3 {
					t.Errorf("现在完成时初中题数应该是 3,实际 %d", it.QuizCount)
				}
			}
		}
	}
	if !found {
		t.Error("初中地图里没找到现在完成时")
	}
}

func TestSearch(t *testing.T) {
	db := openDB(t, repoCopy(t))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	r, err := Search(db, "定语从句", nil, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Entries) == 0 || r.Entries[0].EntryId != 20 {
		t.Fatalf("搜“定语从句”第一个应该是定语从句那篇: %+v", r.Entries)
	}
	r, _ = Search(db, "Present Perfect", nil, 20)
	if len(r.Entries) == 0 || !strings.Contains(r.Entries[0].Title, "Present Perfect") {
		t.Fatalf("英文搜索不分大小写,应该命中现在完成时: %+v", r.Entries)
	}
	r, _ = Search(db, "already", nil, 20)
	found := false
	for _, h := range r.Entries {
		if strings.Contains(strings.ToLower(h.Snippet), "already") {
			found = true
		}
		if strings.Contains(h.Snippet, "<svg") || strings.Contains(h.Snippet, "**") {
			t.Errorf("片段里不能带 SVG 或 Markdown 符号: %q", h.Snippet)
		}
	}
	if !found {
		t.Error("只在正文里出现的词,片段里应该能看到它")
	}
	// 标出在当前学段知识地图里的(相关度相近时它排前面,相关度优先)
	r1, _ := Search(db, "过去完成进行时", map[int]bool{14: true}, 50)
	if len(r1.Entries) == 0 || r1.Entries[0].EntryId != 14 || !r1.Entries[0].InStage {
		t.Errorf("过去完成进行时应该排第一并标出在学段里: %+v", r1.Entries)
	}
	for _, h := range r1.Entries[1:] {
		if h.InStage {
			t.Errorf("不在学段里的不该标: %+v", h)
		}
	}
	if r, _ := Search(db, "  ", nil, 20); len(r.Entries) != 0 {
		t.Error("空搜索应该没有结果")
	}
}

func TestWords(t *testing.T) {
	db := openDB(t, repoCopy(t))
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	w, err := UpsertWord(db, models.WikiWord{Word: "apple", Phonetic: "/ˈæpl/", Pos: "n.", Meaning: "苹果", Example: "I eat an apple.", ExampleZh: "我吃一个苹果。", Stage: "primary", Theme: "food"})
	if err != nil {
		t.Fatal(err)
	}
	w2, _ := UpsertWord(db, models.WikiWord{Word: "apple", Phonetic: "/ˈæpl/", Pos: "n.", Meaning: "苹果;苹果树", Stage: "primary", Theme: "food"})
	if w2.Id != w.Id || w2.Meaning != "苹果;苹果树" {
		t.Fatalf("同一个词应该是更新: %+v", w2)
	}
	if _, err := UpsertWord(db, models.WikiWord{Word: "x", Meaning: "y", Stage: "nope"}); err == nil {
		t.Error("学段不对应该报错")
	}
	UpsertWord(db, models.WikiWord{Word: "zzachieve", Phonetic: "/əˈtʃiːv/", Pos: "v.", Meaning: "测试用词", Stage: "senior", Theme: "abstract"})
	has := func(l []AppWord, word string) bool {
		for _, x := range l {
			if x.Word == word {
				return true
			}
		}
		return false
	}
	senior, _ := StageWords(db, "senior", false)
	for _, x := range senior {
		if x.Stage != "senior" {
			t.Fatalf("只要高中的,混进了 %+v", x)
		}
	}
	if !has(senior, "zzachieve") || has(senior, "apple") {
		t.Errorf("高中词表不对")
	}
	if lower, _ := StageWords(db, "senior", true); !has(lower, "apple") || !has(lower, "zzachieve") || len(lower) <= len(senior) {
		t.Errorf("连更低学段应该把小学的 apple 也带上")
	}
	if r, _ := Search(db, "测试用词", nil, 20); len(r.Words) != 1 || r.Words[0].Word != "zzachieve" {
		t.Errorf("按释义搜单词: %+v", r.Words)
	}

	now := time.Now().Truncate(time.Millisecond)
	SendCode(db, testCfg(), "13812345678", now)
	m, _ := VerifyCode(db, "13812345678", "1234", now)
	it := ReviewItem{Step: 1, Due: now.Add(72 * time.Hour).UnixMilli(), Last: now.UnixMilli()}
	if err := SaveWordProgress(db, m.Id, w.Id, it); err != nil {
		t.Fatal(err)
	}
	older := ReviewItem{Step: 0, Due: now.UnixMilli(), Last: now.Add(-time.Hour).UnixMilli()}
	MergeLocal(db, m.Id, LocalState{Words: map[string]ReviewItem{strconv.Itoa(w.Id): older}})
	s, _ := LoadSnapshot(db, m.Id)
	if s.Words[strconv.Itoa(w.Id)] != it {
		t.Errorf("更早的单词记录不能覆盖: %+v", s.Words)
	}
	ClearProgress(db, m.Id)
	s, _ = LoadSnapshot(db, m.Id)
	if len(s.Words) != 0 {
		t.Error("清空学习记录时单词进度也要清")
	}
}

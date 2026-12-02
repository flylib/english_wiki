package apis

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/sdk/api"

	"go-admin/app/wiki/models"
	"go-admin/app/wiki/service"
)

// App 给手机 App 和小程序用的只读内容接口,不需要登录。
// 返回格式和后台接口一样:HTTP 200,{code, data, msg};出错时 code 不是 200。
type App struct {
	api.Api
}

// Stages 五个学段及各自的 CEFR 区间
func (e App) Stages(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	stages, err := service.LoadStages(db)
	if err != nil {
		e.Error(500, err, "读取学段失败")
		return
	}
	e.OK(stages, "")
}

type appMapResp struct {
	Stage    *service.Stage       `json:"stage"`
	Chapters []service.MapChapter `json:"chapters"`
}

// Map 知识地图。stage 不传或不认识时不按学段筛,返回全部内容。
func (e App) Map(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	stages, err := service.LoadStages(db)
	if err != nil {
		e.Error(500, err, "读取学段失败")
		return
	}
	st := service.FindStage(stages, c.Query("stage"))
	code, min, max := "", 0, 0
	if st != nil {
		code, min, max = st.Code, st.CefrMin, st.CefrMax
	}
	chapters, err := service.BuildMap(db, code, min, max)
	if err != nil {
		e.Error(500, err, "读取知识地图失败")
		return
	}
	e.OK(appMapResp{Stage: st, Chapters: chapters}, "")
}

type appCard struct {
	Stage   string               `json:"stage"` // 这张卡是哪个学段的(换成更简单的讲法时和请求的学段不同)
	Title   string               `json:"title"`
	Screens []service.CardScreen `json:"screens"`
}

type appLessonResp struct {
	Id       int               `json:"id"`
	Title    string            `json:"title"`
	Summary  string            `json:"summary"`
	CefrMin  int               `json:"cefrMin"`
	CefrMax  int               `json:"cefrMax"`
	Sections []service.Section `json:"sections"`
	// 有讲解卡时 App 用分屏讲解卡,Sections 仍然下发,讲解卡出错时兜底
	Card *appCard `json:"card"`
	// 比当前卡更简单的讲法在哪个学段(空 = 没有)。"没看懂 → 换个更简单的讲法"用
	Simpler string `json:"simpler"`
	// 这个学段能做的练习题数(0 = 不显示"去做题")
	QuizCount int `json:"quizCount"`
}

// Lesson 一个知识点的讲解内容。
// 先取 stage 对应学段的讲解卡(card 参数可指定取别的学段,"换个更简单的讲法"用),
// 没有卡就只有 Markdown 正文拆出来的内容块。
func (e App) Lesson(c *gin.Context) {
	e.MakeContext(c)
	m, ok := e.publishedEntry(c)
	if !ok {
		return
	}
	db, _ := e.GetOrm()
	ver := strconv.FormatInt(m.UpdatedAt.Unix(), 36)
	sections := service.ParseLesson(m.ContentMd, func(i int) string {
		return fmt.Sprintf("/api/v1/app/figure/%d/%d?v=%s", m.Id, i, ver)
	})
	resp := appLessonResp{Id: m.Id, Title: m.Title, Summary: m.Summary, CefrMin: m.CefrMin, CefrMax: m.CefrMax, Sections: sections}

	stage := c.Query("stage")
	var cards []models.WikiCard
	if err := db.Where("entry_id = ? AND status = ?", m.Id, "published").Find(&cards).Error; err != nil {
		e.Error(500, err, "读取讲解卡失败")
		return
	}
	has := map[string]bool{}
	byStage := map[string]models.WikiCard{}
	for _, cd := range cards {
		has[cd.Stage] = true
		byStage[cd.Stage] = cd
	}
	want := c.DefaultQuery("card", stage)
	if cd, ok := byStage[want]; ok {
		screens, err := service.ParseScreens(cd.Screens)
		if err == nil && len(screens) > 0 {
			if err := service.ResolveCardMedia(db, screens); err != nil {
				e.Error(500, err, "读取媒体失败")
				return
			}
			resp.Card = &appCard{Stage: cd.Stage, Title: cd.Title, Screens: screens}
			resp.Simpler = service.SimplerStage(cd.Stage, has)
		}
	}
	if stage != "" {
		var n int64
		db.Model(&models.WikiQuestion{}).Where("entry_id = ? AND status = ? AND stage in ?", m.Id, "published", []string{stage, ""}).Count(&n)
		resp.QuizCount = int(n)
	}
	e.OK(resp, "")
}

// Quiz 一个知识点在某学段的练习题(该学段的题 + 通用题)
func (e App) Quiz(c *gin.Context) {
	e.MakeContext(c)
	m, ok := e.publishedEntry(c)
	if !ok {
		return
	}
	db, _ := e.GetOrm()
	var list []models.WikiQuestion
	if err := db.Where("entry_id = ? AND status = ? AND stage in ?", m.Id, "published", []string{c.Query("stage"), ""}).
		Order("sort asc, id asc").Find(&list).Error; err != nil {
		e.Error(500, err, "读取题目失败")
		return
	}
	out := make([]service.Question, 0, len(list))
	for _, q := range list {
		if v, err := service.ToQuestion(q); err == nil {
			out = append(out, v)
		}
	}
	e.OK(gin.H{"entryId": m.Id, "title": m.Title, "questions": out}, "")
}

// ReviewPack 复习用的一包题:entries 这些知识点在该学段的题(App 每个知识点挑一道),加上 wrong 这些错题。
// 不需要登录:错题 id 来自 App 本机的错题本。
func (e App) ReviewPack(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	entries := idList(c.Query("entries"), 30)
	wrong := idList(c.Query("wrong"), 50)
	var list []models.WikiQuestion
	if len(entries) > 0 {
		var qs []models.WikiQuestion
		if err := db.Where("entry_id in ? AND status = ? AND stage in ?", entries, "published", []string{c.Query("stage"), ""}).
			Order("sort asc, id asc").Find(&qs).Error; err != nil {
			e.Error(500, err, "读取题目失败")
			return
		}
		list = append(list, qs...)
	}
	if len(wrong) > 0 {
		var qs []models.WikiQuestion
		if err := db.Where("id in ? AND status = ?", wrong, "published").Find(&qs).Error; err != nil {
			e.Error(500, err, "读取题目失败")
			return
		}
		list = append(list, qs...)
	}
	seen := map[int]bool{}
	out := make([]service.Question, 0, len(list))
	for _, q := range list {
		if seen[q.Id] {
			continue
		}
		seen[q.Id] = true
		if v, err := service.ToQuestion(q); err == nil {
			out = append(out, v)
		}
	}
	e.OK(gin.H{"questions": out}, "")
}

// idList "1,2,3" → [1 2 3],最多 max 个,不认识的跳过
func idList(s string, max int) []int {
	var out []int
	for _, p := range strings.Split(s, ",") {
		if id, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && id > 0 {
			out = append(out, id)
			if len(out) >= max {
				break
			}
		}
	}
	return out
}

// Figure 正文里第 idx 张图,独立 SVG 文件(颜色变量已换成实际色值)
func (e App) Figure(c *gin.Context) {
	e.MakeContext(c)
	m, ok := e.publishedEntry(c)
	if !ok {
		return
	}
	idx, err := strconv.Atoi(c.Param("idx"))
	figures := service.ExtractFigures(m.ContentMd)
	if err != nil || idx < 0 || idx >= len(figures) {
		e.Error(404, nil, "图片不存在")
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(200, "image/svg+xml; charset=utf-8", []byte(service.StandaloneSVG(figures[idx])))
}

func (e App) publishedEntry(c *gin.Context) (models.WikiEntry, bool) {
	var m models.WikiEntry
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return m, false
	}
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.Where("id = ? AND status = ?", id, "published").First(&m).Error; err != nil {
		e.Error(404, err, "这个知识点不存在或还没发布")
		return m, false
	}
	return m, true
}

package apis

import (
	"fmt"
	"strconv"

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
	min, max := 0, 0
	if st != nil {
		min, max = st.CefrMin, st.CefrMax
	}
	chapters, err := service.BuildMap(db, min, max)
	if err != nil {
		e.Error(500, err, "读取知识地图失败")
		return
	}
	e.OK(appMapResp{Stage: st, Chapters: chapters}, "")
}

type appLessonResp struct {
	Id       int               `json:"id"`
	Title    string            `json:"title"`
	Summary  string            `json:"summary"`
	CefrMin  int               `json:"cefrMin"`
	CefrMax  int               `json:"cefrMax"`
	Sections []service.Section `json:"sections"`
}

// Lesson 一个知识点的讲解内容(内容块)。
// 现在由 Markdown 正文拆出来;阶段 2 有了按学段写的讲解卡后,先取 stage 对应的卡,没有再回落到这里。
func (e App) Lesson(c *gin.Context) {
	e.MakeContext(c)
	m, ok := e.publishedEntry(c)
	if !ok {
		return
	}
	ver := strconv.FormatInt(m.UpdatedAt.Unix(), 36)
	sections := service.ParseLesson(m.ContentMd, func(i int) string {
		return fmt.Sprintf("/api/v1/app/figure/%d/%d?v=%s", m.Id, i, ver)
	})
	e.OK(appLessonResp{Id: m.Id, Title: m.Title, Summary: m.Summary, CefrMin: m.CefrMin, CefrMax: m.CefrMax, Sections: sections}, "")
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

package apis

import (
	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/sdk/api"

	"go-admin/app/wiki/models"
	"go-admin/app/wiki/service"
)

// WordApi 后台的单词词库(导入脚本 content/words/import.py 用)
type WordApi struct {
	api.Api
}

// List 全部单词,可按学段筛
func (e WordApi) List(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	q := db.Model(&models.WikiWord{})
	if st := c.Query("stage"); st != "" {
		q = q.Where("stage = ?", st)
	}
	var list []models.WikiWord
	if err := q.Order("sort asc, id asc").Find(&list).Error; err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	e.OK(list, "")
}

// Save 按拼写新增或更新一个词
func (e WordApi) Save(c *gin.Context) {
	e.MakeContext(c)
	if !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可编辑内容")
		return
	}
	var req models.WikiWord
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	m, err := service.UpsertWord(db, req)
	if err != nil {
		if ue, ok := err.(*service.UserError); ok {
			e.Error(ue.Code, nil, ue.Msg)
			return
		}
		e.Error(500, err, "保存失败")
		return
	}
	e.OK(m, "已保存")
}

// ---- App ----

// Words 某学段的单词卡(lower=1 连更低学段的一起)
func (e App) Words(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	list, err := service.StageWords(db, c.Query("stage"), c.Query("lower") == "1")
	if err != nil {
		e.Error(500, err, "读取单词失败")
		return
	}
	e.OK(gin.H{"words": list}, "")
}

// Search 搜知识点和单词;带 stage 时,在这个学段知识地图里的知识点排前面
func (e App) Search(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	q := c.Query("q")
	if len([]rune(q)) > 40 {
		e.Error(422, nil, "搜索词太长了")
		return
	}
	in := map[int]bool{}
	if stages, err := service.LoadStages(db); err == nil {
		if st := service.FindStage(stages, c.Query("stage")); st != nil {
			if chapters, err := service.BuildMap(db, st.Code, st.CefrMin, st.CefrMax); err == nil {
				for _, ch := range chapters {
					if ch.Intro != nil {
						in[ch.Intro.EntryId] = true
					}
					for _, it := range ch.Items {
						in[it.EntryId] = true
					}
				}
			}
		}
	}
	res, err := service.Search(db, q, in, 20)
	if err != nil {
		e.Error(500, err, "搜索失败")
		return
	}
	e.OK(res, "")
}

// WordProgress 上报一个词的背诵进度 {wordId, step, due, last}
func (e Member) WordProgress(c *gin.Context) {
	e.MakeContext(c)
	var req struct {
		WordId int `json:"wordId"`
		service.ReviewItem
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.fail(err, "服务暂时不可用")
		return
	}
	if err := service.SaveWordProgress(db, memberId(c), req.WordId, req.ReviewItem); err != nil {
		e.fail(err, "单词记录保存失败")
		return
	}
	e.OK(nil, "")
}

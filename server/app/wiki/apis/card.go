package apis

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/sdk/api"
	"gorm.io/gorm"

	"go-admin/app/wiki/models"
	"go-admin/app/wiki/service"
)

// Card 讲解卡管理(后台)。读接口登录即可,写接口仅超管。
type Card struct {
	api.Api
}

func (e *Card) orm(c *gin.Context, write bool) (*gorm.DB, bool) {
	e.MakeContext(c)
	if write && !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可编辑内容")
		return nil, false
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return nil, false
	}
	return db, true
}

type cardOverviewRow struct {
	EntryId   int               `json:"entryId"`
	Cards     map[string]string `json:"cards"`     // 学段 → 状态
	Questions map[string]int    `json:"questions"` // 学段("" = 通用)→ 题数
}

// Overview 哪些知识点有了讲解卡、各学段有几道题。后台条目列表和编辑页用。
func (e Card) Overview(c *gin.Context) {
	db, ok := e.orm(c, false)
	if !ok {
		return
	}
	var cards []models.WikiCard
	if err := db.Select("id, entry_id, stage, status").Find(&cards).Error; err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	type qc struct {
		EntryId int
		Stage   string
		N       int
	}
	var qs []qc
	if err := db.Model(&models.WikiQuestion{}).Select("entry_id, stage, count(*) as n").Group("entry_id, stage").Scan(&qs).Error; err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	rows := map[int]*cardOverviewRow{}
	get := func(id int) *cardOverviewRow {
		if rows[id] == nil {
			rows[id] = &cardOverviewRow{EntryId: id, Cards: map[string]string{}, Questions: map[string]int{}}
		}
		return rows[id]
	}
	for _, cd := range cards {
		get(cd.EntryId).Cards[cd.Stage] = cd.Status
	}
	for _, q := range qs {
		get(q.EntryId).Questions[q.Stage] = q.N
	}
	out := make([]*cardOverviewRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, r)
	}
	e.OK(gin.H{"rows": out, "blockTypes": service.CardBlockTypes, "questionTypes": service.QuestionTypes}, "")
}

// List 某个知识点的全部讲解卡(各学段),媒体换成地址方便后台预览
func (e Card) List(c *gin.Context) {
	db, ok := e.orm(c, false)
	if !ok {
		return
	}
	entryId, _ := strconv.Atoi(c.Query("entryId"))
	var list []models.WikiCard
	if err := db.Where("entry_id = ?", entryId).Find(&list).Error; err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	e.OK(list, "")
}

type cardReq struct {
	EntryId   int                  `json:"entryId"`
	Stage     string               `json:"stage"`
	Title     string               `json:"title"`
	Screens   []service.CardScreen `json:"screens"`
	Status    string               `json:"status"`
	CostText  int                  `json:"costText"`
	CostImage int                  `json:"costImage"`
	CostAnim  int                  `json:"costAnim"`
	CostVideo int                  `json:"costVideo"`
}

// Save 新建或覆盖某知识点某学段的讲解卡(按 entryId + stage 定位,一个学段只有一张)
func (e Card) Save(c *gin.Context) {
	db, ok := e.orm(c, true)
	if !ok {
		return
	}
	var req cardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	if req.EntryId == 0 || !validStage(req.Stage) {
		e.Error(422, nil, "要选知识点和学段")
		return
	}
	if req.Status == "" {
		req.Status = "draft"
	}
	if req.Status != "draft" && req.Status != "published" {
		e.Error(422, nil, "状态只能是 draft/published")
		return
	}
	// 草稿可以不完整,发布前必须通过校验
	if req.Status == "published" {
		if err := service.ValidateScreens(req.Screens); err != nil {
			e.Error(422, err, err.Error())
			return
		}
	}
	// 后台预览时补上的地址不存库
	for si := range req.Screens {
		for bi := range req.Screens[si].Blocks {
			b := &req.Screens[si].Blocks[bi]
			b.Media, b.AudioUrl = nil, ""
			for ii := range b.Items {
				b.Items[ii].AudioUrl = ""
			}
		}
	}
	if req.Screens == nil {
		req.Screens = []service.CardScreen{}
	}
	raw, _ := json.Marshal(req.Screens)
	var m models.WikiCard
	err := db.Unscoped().Where("entry_id = ? AND stage = ?", req.EntryId, req.Stage).First(&m).Error
	fields := map[string]interface{}{
		"title": req.Title, "screens": string(raw), "status": req.Status, "deleted_at": nil,
		"cost_text": req.CostText, "cost_image": req.CostImage, "cost_anim": req.CostAnim, "cost_video": req.CostVideo,
	}
	if err == nil {
		if err := db.Unscoped().Model(&m).Updates(fields).Error; err != nil {
			e.Error(500, err, "保存失败")
			return
		}
	} else {
		m = models.WikiCard{EntryId: req.EntryId, Stage: req.Stage, Title: req.Title, Screens: string(raw), Status: req.Status,
			CostText: req.CostText, CostImage: req.CostImage, CostAnim: req.CostAnim, CostVideo: req.CostVideo}
		if err := db.Create(&m).Error; err != nil {
			e.Error(500, err, "保存失败")
			return
		}
	}
	db.First(&m, m.Id)
	e.OK(m, "已保存")
}

// Preview 把编辑中的内容换上媒体地址,给后台右侧的手机预览用(不存库)
func (e Card) Preview(c *gin.Context) {
	db, ok := e.orm(c, false)
	if !ok {
		return
	}
	var req cardReq
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	if err := service.ResolveCardMedia(db, req.Screens); err != nil {
		e.Error(500, err, "读取媒体失败")
		return
	}
	check := ""
	if err := service.ValidateScreens(req.Screens); err != nil {
		check = err.Error()
	}
	e.OK(gin.H{"screens": req.Screens, "check": check}, "")
}

// Delete 删除一张讲解卡(该学段回落到 Markdown 正文)
func (e Card) Delete(c *gin.Context) {
	db, ok := e.orm(c, true)
	if !ok {
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.Delete(&models.WikiCard{}, id).Error; err != nil {
		e.Error(500, err, "删除失败")
		return
	}
	e.OK(nil, "已删除")
}

func validStage(code string) bool {
	for _, s := range service.StageOrder() {
		if s == code {
			return true
		}
	}
	return false
}

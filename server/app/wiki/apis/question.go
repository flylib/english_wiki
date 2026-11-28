package apis

import (
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/sdk/api"

	"go-admin/app/wiki/models"
	"go-admin/app/wiki/service"
)

// QuestionApi 题目管理(后台)。读接口登录即可,写接口仅超管。
type QuestionApi struct {
	api.Api
}

// List 按知识点(必填)和学段筛题;stage 传 "*" 看全部学段
func (e QuestionApi) List(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	entryId, _ := strconv.Atoi(c.Query("entryId"))
	q := db.Where("entry_id = ?", entryId)
	if st, ok := c.GetQuery("stage"); ok && st != "*" {
		q = q.Where("stage = ?", st)
	}
	var list []models.WikiQuestion
	if err := q.Order("stage asc, sort asc, id asc").Find(&list).Error; err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	e.OK(list, "")
}

type questionReq struct {
	EntryId     int             `json:"entryId"`
	Stage       string          `json:"stage"`
	Type        string          `json:"type"`
	Prompt      string          `json:"prompt"`
	Context     string          `json:"context"`
	Stem        string          `json:"stem"`
	Options     []string        `json:"options"`
	Answer      json.RawMessage `json:"answer"`
	Explanation string          `json:"explanation"`
	Sort        int             `json:"sort"`
	Status      string          `json:"status"`
}

func (r questionReq) toModel() (models.WikiQuestion, error) {
	opts := []byte("[]")
	if len(r.Options) > 0 {
		opts, _ = json.Marshal(r.Options)
	}
	if r.Status == "" {
		r.Status = "published"
	}
	m := models.WikiQuestion{EntryId: r.EntryId, Stage: r.Stage, Type: r.Type, Prompt: r.Prompt, Context: r.Context,
		Stem: r.Stem, Options: string(opts), Answer: string(r.Answer), Explanation: r.Explanation, Sort: r.Sort, Status: r.Status}
	if r.Stage != "" && !validStage(r.Stage) {
		return m, errText("学段不对")
	}
	if r.Status != "draft" && r.Status != "published" {
		return m, errText("状态只能是 draft/published")
	}
	return m, service.ValidateQuestion(m)
}

type errText string

func (e errText) Error() string { return string(e) }

// Insert 新建题目(超管)
func (e QuestionApi) Insert(c *gin.Context) {
	e.MakeContext(c)
	if !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可编辑内容")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	var req questionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	m, err := req.toModel()
	if err != nil {
		e.Error(422, err, err.Error())
		return
	}
	if err := db.Create(&m).Error; err != nil {
		e.Error(500, err, "创建失败")
		return
	}
	e.OK(m, "已添加")
}

// Update 修改题目(超管)
func (e QuestionApi) Update(c *gin.Context) {
	e.MakeContext(c)
	if !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可编辑内容")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	var old models.WikiQuestion
	if err := db.First(&old, id).Error; err != nil {
		e.Error(404, err, "题目不存在")
		return
	}
	var req questionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		e.Error(422, err, "参数错误")
		return
	}
	m, err := req.toModel()
	if err != nil {
		e.Error(422, err, err.Error())
		return
	}
	if err := db.Model(&old).Updates(map[string]interface{}{
		"entry_id": m.EntryId, "stage": m.Stage, "type": m.Type, "prompt": m.Prompt, "context": m.Context, "stem": m.Stem,
		"options": m.Options, "answer": m.Answer, "explanation": m.Explanation, "sort": m.Sort, "status": m.Status,
	}).Error; err != nil {
		e.Error(500, err, "保存失败")
		return
	}
	db.First(&old, id)
	e.OK(old, "已保存")
}

// Delete 删除题目(超管,软删)
func (e QuestionApi) Delete(c *gin.Context) {
	e.MakeContext(c)
	if !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可编辑内容")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	if err := db.Delete(&models.WikiQuestion{}, id).Error; err != nil {
		e.Error(500, err, "删除失败")
		return
	}
	e.OK(nil, "已删除")
}

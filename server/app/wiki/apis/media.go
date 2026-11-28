package apis

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-admin-team/go-admin-core/sdk/api"

	"go-admin/app/wiki/models"
	"go-admin/app/wiki/service"
)

// UploadRoot 媒体文件根目录(相对 server 工作目录),对外由 router/app.go 挂在 /api/v1/media
const UploadRoot = "static/uploads"

const maxUpload = 50 << 20

// 允许的扩展名 → 媒体种类。图片里 gif 单独算"动图"
var mediaExt = map[string]string{
	".png": "image", ".jpg": "image", ".jpeg": "image", ".webp": "image", ".svg": "image",
	".gif": "gif",
	".mp4": "video", ".mov": "video", ".webm": "video",
	".mp3": "audio", ".m4a": "audio", ".aac": "audio", ".wav": "audio",
}

// Media 媒体库(后台):上传、列表、删除
type Media struct {
	api.Api
}

// List 媒体列表,可按种类和名字筛
func (e Media) List(c *gin.Context) {
	e.MakeContext(c)
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	pageIndex := pageInt(c.Query("pageIndex"), 1)
	pageSize := pageInt(c.Query("pageSize"), 40)
	q := db.Model(&models.WikiMedia{})
	if k := c.Query("kind"); k != "" {
		q = q.Where("kind in ?", strings.Split(k, ","))
	}
	if kw := c.Query("keyword"); kw != "" {
		q = q.Where("name like ?", "%"+kw+"%")
	}
	var count int64
	q.Count(&count)
	var list []models.WikiMedia
	if err := q.Order("id desc").Limit(pageSize).Offset((pageIndex - 1) * pageSize).Find(&list).Error; err != nil {
		e.Error(500, err, "查询失败")
		return
	}
	type row struct {
		models.WikiMedia
		Url string `json:"url"`
	}
	out := make([]row, 0, len(list))
	for _, m := range list {
		out = append(out, row{m, service.MediaURL(m.Path)})
	}
	e.PageOK(out, int(count), pageIndex, pageSize, "")
}

// Upload 上传一个文件(表单字段 file;可选 name 说明、duration 秒数——视频/音频的时长由浏览器读出来一起传)
func (e Media) Upload(c *gin.Context) {
	e.MakeContext(c)
	if !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可上传")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		e.Error(422, err, "没有收到文件")
		return
	}
	if fh.Size > maxUpload {
		e.Error(422, nil, "文件太大(最多 50MB)")
		return
	}
	ext := strings.ToLower(filepath.Ext(fh.Filename))
	kind, ok := mediaExt[ext]
	if !ok {
		e.Error(422, nil, "不支持的文件类型 "+ext)
		return
	}
	name := strings.TrimSpace(c.PostForm("name"))
	if name == "" {
		name = fh.Filename
	}
	rel, err := saveUpload(fh, ext)
	if err != nil {
		e.Error(500, err, "保存文件失败")
		return
	}
	m := models.WikiMedia{Kind: kind, Name: name, Path: rel, Mime: fh.Header.Get("Content-Type"), Size: fh.Size}
	m.Duration, _ = strconv.Atoi(c.PostForm("duration"))
	if kind == "image" || kind == "gif" {
		m.Width, m.Height = imageSize(filepath.Join(UploadRoot, rel))
	}
	if w, _ := strconv.Atoi(c.PostForm("width")); w > 0 && m.Width == 0 {
		m.Width = w
		m.Height, _ = strconv.Atoi(c.PostForm("height"))
	}
	if err := db.Create(&m).Error; err != nil {
		os.Remove(filepath.Join(UploadRoot, rel))
		e.Error(500, err, "保存失败")
		return
	}
	e.OK(gin.H{"media": m, "url": service.MediaURL(m.Path)}, "已上传")
}

// Delete 删除媒体(记录和文件都删)。还被讲解卡用着的话,卡里那一块在 App 上不显示。
func (e Media) Delete(c *gin.Context) {
	e.MakeContext(c)
	if !isSuperAdmin(c) {
		e.Error(403, nil, "仅管理员可删除")
		return
	}
	db, err := e.GetOrm()
	if err != nil {
		e.Error(500, err, "服务暂时不可用")
		return
	}
	id, _ := strconv.Atoi(c.Param("id"))
	var m models.WikiMedia
	if err := db.First(&m, id).Error; err != nil {
		e.Error(404, err, "文件不存在")
		return
	}
	if err := db.Unscoped().Delete(&m).Error; err != nil {
		e.Error(500, err, "删除失败")
		return
	}
	os.Remove(filepath.Join(UploadRoot, m.Path))
	e.OK(nil, "已删除")
}

// saveUpload 存到 static/uploads/年月/随机名.扩展名,返回相对路径
func saveUpload(fh *multipart.FileHeader, ext string) (string, error) {
	src, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	rel := fmt.Sprintf("%s/%s%s", time.Now().Format("200601"), hex.EncodeToString(b), ext)
	full := filepath.Join(UploadRoot, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	dst, err := os.Create(full)
	if err != nil {
		return "", err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(full)
		return "", err
	}
	return rel, nil
}

func imageSize(path string) (int, int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

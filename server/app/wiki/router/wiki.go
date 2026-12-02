package router

import (
	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth"

	"go-admin/app/wiki/apis"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerWikiRouter)
}

// 全部接口挂在 JWT 鉴权下;写操作在 API 内校验超管角色。
func registerWikiRouter(v1 *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) {
	cat := apis.Category{}
	entry := apis.Entry{}
	level := apis.LevelApi{}
	card := apis.Card{}
	question := apis.QuestionApi{}
	media := apis.Media{}
	word := apis.WordApi{}

	r := v1.Group("/wiki").Use(authMiddleware.MiddlewareFunc())
	{
		// 分类树
		r.GET("/category/tree", cat.Tree)
		r.POST("/category", cat.Insert)
		r.PUT("/category/:id", cat.Update)
		r.DELETE("/category/:id", cat.Delete)

		// 条目
		r.GET("/entry", entry.List)
		r.GET("/entry/:id", entry.Get)
		r.POST("/entry", entry.Insert)
		r.PUT("/entry/:id", entry.Update)
		r.DELETE("/entry/:id", entry.Delete)

		// 等级体系
		r.GET("/level/systems", level.Systems)

		// 讲解卡(按知识点 × 学段,一个学段一张)
		r.GET("/card/overview", card.Overview)
		r.GET("/card", card.List)
		r.POST("/card", card.Save)
		r.POST("/card/preview", card.Preview)
		r.DELETE("/card/:id", card.Delete)

		// 题目
		r.GET("/question", question.List)
		r.POST("/question", question.Insert)
		r.PUT("/question/:id", question.Update)
		r.DELETE("/question/:id", question.Delete)

		// 媒体库
		r.GET("/media", media.List)
		r.POST("/media", media.Upload)
		r.DELETE("/media/:id", media.Delete)

		// 单词词库
		r.GET("/word", word.List)
		r.POST("/word", word.Save)
	}
}

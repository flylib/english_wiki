package router

import (
	"github.com/gin-gonic/gin"

	"go-admin/app/wiki/apis"
)

func init() {
	routerNoCheckRole = append(routerNoCheckRole, registerAppRouter)
}

// 手机 App / 小程序的只读内容接口,不挂登录中间件
func registerAppRouter(v1 *gin.RouterGroup) {
	a := apis.App{}
	r := v1.Group("/app")
	{
		r.GET("/stages", a.Stages)
		r.GET("/map", a.Map)
		r.GET("/lesson/:id", a.Lesson)
		r.GET("/figure/:id/:idx", a.Figure)
		r.GET("/quiz/:id", a.Quiz)
		r.GET("/review/pack", a.ReviewPack)
		r.GET("/words", a.Words)
		r.GET("/search", a.Search)
	}

	// 学员账号(阶段 3):登录不用令牌,其余挂学员令牌(和后台管理员的令牌分开)
	m := apis.Member{}
	{
		r.POST("/login/sms", m.SendSms)
		r.POST("/login/code", m.LoginCode)
		r.POST("/login/weapp", m.LoginWeapp)

		auth := r.Group("", apis.MemberAuth)
		auth.GET("/me", m.Me)
		auth.PUT("/me", m.UpdateMe)
		auth.POST("/progress", m.Progress)
		auth.POST("/progress/merge", m.Merge)
		auth.DELETE("/progress", m.ClearProgress)
		auth.POST("/quiz/attempt", m.Attempt)
		auth.POST("/review", m.Review)
		auth.POST("/words/progress", m.WordProgress)
		auth.GET("/ask/quota", m.AskQuota)
		auth.POST("/ask", m.Ask)
	}
	// 上传的媒体文件(讲解卡里的图、动图、视频、音频)
	v1.Static("/media", apis.UploadRoot)
}

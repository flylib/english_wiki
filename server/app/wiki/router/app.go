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
	}
}

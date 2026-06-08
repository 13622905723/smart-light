package routers

import (
	_ "gitee.com/czwd_1/smart-light/docs"
	"gitee.com/czwd_1/smart-light/internal/middlewares"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var (
	ApiRouterFns []func(r *gin.RouterGroup) // 组路由函数
)

func Router(r *gin.Engine) {
	r.Use(middlewares.Cors())     // 跨域
	r.Use(middlewares.Recovery()) // 捕获恐慌
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"code":    404,
			"message": "Resource Not Found",
			"data":    nil,
		})
	})
	// Swagger API 文档的路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.DocExpansion("none")))

	// 注册 API 的路由
	registerRouters(r, "/api", ApiRouterFns)
}

// 注册路由组
func registerRouters(r *gin.Engine, groupPath string, routerFns []func(*gin.RouterGroup), handlers ...gin.HandlerFunc) {
	rg := r.Group(groupPath, handlers...)
	for _, fn := range routerFns {
		fn(rg)
	}
}

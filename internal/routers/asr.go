package routers

import (
	"gitee.com/czwd_1/smart-light/internal/handlers"
	"github.com/gin-gonic/gin"
)

func init() {
	ApiRouterFns = append(ApiRouterFns, registerAsrRouter)
}

func registerAsrRouter(r *gin.RouterGroup) {
	asrHandler := handlers.NewAsrHandler()
	asr := r.Group("/v1/asr")
	{
		asr.POST("/transcribe", asrHandler.Transcribe)
		asr.GET("/realtime", asrHandler.Realtime)
	}
}

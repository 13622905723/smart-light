package routers

import (
	"gitee.com/czwd_1/smart-light/internal/handlers"
	"github.com/gin-gonic/gin"
)

func init() {
	ApiV1RouterFns = append(ApiV1RouterFns, registerAsrRouter)
}

func registerAsrRouter(r *gin.RouterGroup) {
	asrHandler := handlers.NewAsrHandler()
	asr := r.Group("/v1/asr")
	{
		asr.POST("/transcribe", asrHandler.Transcribe)
		asr.GET("/realtime", asrHandler.Realtime)
	}
}

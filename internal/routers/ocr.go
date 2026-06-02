package routers

import (
	"gitee.com/czwd_1/smart-light/internal/handlers"
	"github.com/gin-gonic/gin"
)

func init() {
	ApiV1RouterFns = append(ApiV1RouterFns, registerOcrRouter)
}

func registerOcrRouter(r *gin.RouterGroup) {
	ocrHandler := handlers.NewOcrHandler()
	ocr := r.Group("/v1/ocr")
	{
		ocr.POST("/recognize", ocrHandler.Recognize)
	}
}

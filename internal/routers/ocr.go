package routers

import (
	"gitee.com/czwd_1/smart-light/internal/handlers"
	"github.com/gin-gonic/gin"
)

func init() {
	ApiRouterFns = append(ApiRouterFns, registerOcrRouter)
}

func registerOcrRouter(r *gin.RouterGroup) {
	ocrHandler := handlers.NewOcrHandler()
	ocr := r.Group("/v1/ocr")
	{
		ocr.POST("/recognize", ocrHandler.Recognize)
		ocr.POST("/recognize_upload", ocrHandler.RecognizeUpload)
	}
}

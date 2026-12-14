package handlers

import (
	"gitee.com/czwd_1/smart-light/internal/ecode"
	"gitee.com/czwd_1/smart-light/internal/pkg/response"
	"gitee.com/czwd_1/smart-light/internal/services"
	"gitee.com/czwd_1/smart-light/internal/types"
	"github.com/gin-gonic/gin"
)

type OcrHandler interface {
	Recognize(c *gin.Context)
	RecognizeUpload(c *gin.Context)
}

type ocrHandler struct {
	service services.OcrService
}

func NewOcrHandler() OcrHandler {
	return &ocrHandler{
		service: services.NewOcrService(),
	}
}

// @Summary 图片文字识别
// @Description 传图片URL，识别并提取图片中的文字内容。
// @Tags ocr文字识别
// @Accept json
// @Produce json
// @Param param body types.OcrRequest true "识别请求"
// @Success 200 {object} response.Result{data=types.OcrResponse} "识别成功"
// @Router /api/v1/ocr/recognize [post]
func (h *ocrHandler) Recognize(c *gin.Context) {
	req := &types.OcrRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, ecode.InvalidParam.Error(), nil)
		return
	}

	result, err := h.service.Recognize(c, req)
	if err != nil {
		response.Failed(c, err.Error(), nil)
		return
	}

	response.Success(c, result)
}

// @Summary 图片文字识别（上传图片）
// @Description 直接上传图片文件，识别并提取图片中的文字内容。
// @Tags ocr文字识别
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "图片文件"
// @Success 200 {object} response.Result{data=types.OcrResponse} "识别成功"
// @Router /api/v1/ocr/recognize_upload [post]
func (h *ocrHandler) RecognizeUpload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Failed(c, ecode.InvalidParam.Error(), nil)
		return
	}

	result, err := h.service.RecognizeUpload(c, file)
	if err != nil {
		response.Failed(c, err.Error(), nil)
		return
	}

	response.Success(c, result)
}

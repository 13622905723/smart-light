package services

import (
	"context"

	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/ecode"
	"gitee.com/czwd_1/smart-light/internal/global"
	"gitee.com/czwd_1/smart-light/internal/types"
	"gitee.com/czwd_1/smart-light/third_party/ocr/glm_ocr"
	"go.uber.org/zap"
)

type OcrService interface {
	Recognize(ctx context.Context, param *types.OcrRequest) (*types.OcrResponse, error)
}

type ocrServiceImpl struct {
	glmOcrClient *glm_ocr.GlmOcrClient
}

func NewOcrService() OcrService {
	if config.GlmOcrSetting != nil && config.GlmOcrSetting.Enable {
		return &ocrServiceImpl{
			glmOcrClient: glm_ocr.NewGlmOcrClient(config.GlmOcrSetting.ApiKey, config.GlmOcrSetting.Model),
		}
	}
	return &ocrServiceImpl{}
}

// Recognize 识别图片中的文字
func (s *ocrServiceImpl) Recognize(ctx context.Context, param *types.OcrRequest) (*types.OcrResponse, error) {
	if param.ImageURL == "" {
		return nil, nil
	}
	if s.glmOcrClient == nil {
		return nil, nil
	}

	resp, err := s.glmOcrClient.Recognize(ctx, param.ImageURL)
	if err != nil {
		global.G_logger.Error("ocr recognize failed",
			zap.String("image_url", param.ImageURL),
			zap.Error(err),
		)
		return nil, ecode.ErrOcrTranscribeImageFailed
	}

	return &types.OcrResponse{
		Text: resp.MdResults,
	}, nil
}

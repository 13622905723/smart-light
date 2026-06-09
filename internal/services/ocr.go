package services

import (
	"context"
	"strings"

	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/ecode"
	"gitee.com/czwd_1/smart-light/internal/global"
	"gitee.com/czwd_1/smart-light/internal/pkg/imageutil"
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

func (s *ocrServiceImpl) Recognize(ctx context.Context, param *types.OcrRequest) (*types.OcrResponse, error) {
	if param.ImageURL == "" {
		return nil, nil
	}
	if s.glmOcrClient == nil {
		return nil, nil
	}

	return s.splitRecognize(ctx, param)
}

func (s *ocrServiceImpl) directRecognize(ctx context.Context, file string) (*types.OcrResponse, error) {
	resp, err := s.glmOcrClient.Recognize(ctx, file)
	if err != nil {
		global.G_logger.Error("ocr recognize failed",
			zap.String("file", file),
			zap.Error(err),
		)
		return nil, ecode.ErrOcrTranscribeImageFailed
	}

	return &types.OcrResponse{
		Text: resp.MdResults,
	}, nil
}

func (s *ocrServiceImpl) splitRecognize(ctx context.Context, param *types.OcrRequest) (*types.OcrResponse, error) {
	dataURLs, rows, cols, err := imageutil.SplitAndEncode(ctx, param.ImageURL)
	if err != nil {
		global.G_logger.Error("ocr split failed, fallback to direct",
			zap.String("image_url", param.ImageURL),
			zap.Error(err),
		)
		return s.directRecognize(ctx, param.ImageURL)
	}

	n := rows * cols
	if n == 1 {
		return s.directRecognize(ctx, dataURLs[0])
	}

	global.G_logger.Info("ocr split recognize",
		zap.String("image_url", param.ImageURL),
		zap.Int("rows", rows),
		zap.Int("cols", cols),
		zap.Int("blocks", n),
	)

	var parts []string
	for i := 0; i < n; i++ {
		resp, err := s.glmOcrClient.Recognize(ctx, dataURLs[i])
		if err != nil {
			global.G_logger.Error("ocr block recognize failed",
				zap.Int("block", i),
				zap.Int("total", n),
				zap.Error(err),
			)
			continue
		}
		if resp.MdResults != "" {
			parts = append(parts, resp.MdResults)
		}
	}

	merged := strings.Join(parts, "\n\n")
	if merged == "" {
		global.G_logger.Error("ocr split: all blocks failed",
			zap.String("image_url", param.ImageURL),
		)
		return nil, ecode.ErrOcrTranscribeImageFailed
	}

	return &types.OcrResponse{
		Text: merged,
	}, nil
}

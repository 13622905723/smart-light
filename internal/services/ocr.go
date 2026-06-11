package services

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime/multipart"
	"strings"
	"sync"

	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/ecode"
	"gitee.com/czwd_1/smart-light/internal/global"
	"gitee.com/czwd_1/smart-light/internal/pkg/imageutil"
	"gitee.com/czwd_1/smart-light/internal/types"
	"gitee.com/czwd_1/smart-light/third_party/ocr/glm_ocr"
	"go.uber.org/zap"
)

// 最大并发控制
var MaxOcrConcurrency = 2

type OcrService interface {
	Recognize(ctx context.Context, param *types.OcrRequest) (*types.OcrResponse, error)
	RecognizeUpload(ctx context.Context, file *multipart.FileHeader) (*types.OcrResponse, error)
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

	return s.directRecognize(ctx, param.ImageURL)

	// 后续调用（需要优化）
	// return s.splitRecognize(ctx, param)
}

func (s *ocrServiceImpl) RecognizeUpload(ctx context.Context, file *multipart.FileHeader) (*types.OcrResponse, error) {
	if file == nil {
		return nil, nil
	}
	if s.glmOcrClient == nil {
		return nil, nil
	}

	// 读取文件内容
	fileContent, err := file.Open()
	if err != nil {
		return nil, ecode.ErrOcrTranscribeImageFailed
	}
	defer fileContent.Close()
	// 将文件内容读取到字节切片中
	fileBytes := make([]byte, file.Size)
	_, err = fileContent.Read(fileBytes)
	if err != nil {
		return nil, ecode.ErrOcrTranscribeImageFailed
	}
	// 生成base64字符串，格式为：data:[content-type];base64,[base64编码]
	base64File := "data:" + file.Header.Get("Content-Type") + ";base64," + base64.StdEncoding.EncodeToString(fileBytes)
	fmt.Println(file.Header.Get("Content-Type"))
	return s.directRecognize(ctx, base64File)
}

func (s *ocrServiceImpl) directRecognize(ctx context.Context, file string) (*types.OcrResponse, error) {
	resp, err := s.glmOcrClient.Recognize(ctx, file)
	if err != nil {
		global.G_logger.Error("ocr recognize failed",
			zap.Error(err),
		)
		return nil, ecode.ErrOcrTranscribeImageFailed
	}

	return &types.OcrResponse{
		Text: resp.MdResults,
	}, nil
}

func (s *ocrServiceImpl) splitRecognize(ctx context.Context, param *types.OcrRequest) (*types.OcrResponse, error) {
	// 分割图片
	dataURLs, rows, cols, err := imageutil.SplitAndEncode(ctx, param.ImageURL)
	if err != nil {
		global.G_logger.Error("ocr split failed, fallback to direct",
			zap.String("image_url", param.ImageURL),
			zap.Error(err),
		)
		// return s.directRecognize(ctx, param.ImageURL)
	}

	n := rows * cols
	// 没有分割，直接整张识别
	if n == 1 {
		return s.directRecognize(ctx, dataURLs[0])
	}

	global.G_logger.Info("ocr split recognize",
		zap.String("image_url", param.ImageURL),
		zap.Int("rows", rows),
		zap.Int("cols", cols),
		zap.Int("blocks", n),
	)

	sem := make(chan struct{}, MaxOcrConcurrency)
	results := make([]string, n)
	var wg sync.WaitGroup
	var parts []string

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int, file string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			resp, err := s.glmOcrClient.Recognize(ctx, file)
			if err != nil {
				global.G_logger.Error("ocr block recognize failed",
					zap.Int("block", idx),
					zap.Int("total", n),
					zap.Error(err),
				)
				return
			}
			results[idx] = resp.MdResults
		}(i, dataURLs[i])
	}
	wg.Wait()

	for _, r := range results {
		if r != "" {
			parts = append(parts, r)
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

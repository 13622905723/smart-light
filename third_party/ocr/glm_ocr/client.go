package glm_ocr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://open.bigmodel.cn/api/paas/v4/layout_parsing" // 默认BaseURL
	defaultModel   = "glm-ocr"                                             // 默认模型
	requestTimeout = 30 * time.Second                                      // 请求超时时间
)

type GlmOcrClient struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewGlmOcrClient(apiKey string, model string) *GlmOcrClient {
	if model == "" {
		model = defaultModel
	}
	return &GlmOcrClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// Recognize 识别图片
func (c *GlmOcrClient) Recognize(ctx context.Context, imageURL string) (*GlmOcrResponse, error) {
	reqBody := &GlmOcrRequest{
		Model: c.model,
		File:  imageURL,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("glm ocr api error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result GlmOcrResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &result, nil
}

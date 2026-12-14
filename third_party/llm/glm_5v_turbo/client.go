package glm_5v_turbo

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
	defaultChatBaseURL = "https://open.bigmodel.cn/api/paas/v4/chat/completions" // 默认聊天完成接口 URL
	defaultVisionModel = "glm-5v-turbo"                                          // 默认视觉模型
	defaultChatTimeout = 10 * time.Minute                                        // 默认聊天超时时间
)

type GlmVisionClient struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewGlmVisionClient(apiKey string, model string) *GlmVisionClient {
	if model == "" {
		model = defaultVisionModel
	}
	return &GlmVisionClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultChatBaseURL,
		httpClient: &http.Client{
			Timeout: defaultChatTimeout,
		},
	}
}

func (c *GlmVisionClient) Recognize(ctx context.Context, imageURL string) (*ChatCompletionResponse, error) {
	reqBody := &ChatCompletionRequest{
		Model: c.model,
		Messages: []ChatMessage{
			{
				Role: "user",
				Content: []MultimodalContentItem{
					{
						Type: "image_url",
						ImageURL: &ImageURL{
							URL: imageURL,
						},
					},
					{
						Type: "text",
						Text: "请识别并提取图片中的所有文字内容，原样输出。",
					},
				},
			},
		},
		Stream:    false,
		MaxTokens: 4096,
		Thinking: &Thinking{
			Type: "true",
		},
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
		return nil, fmt.Errorf("glm vision api error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result ChatCompletionResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &result, nil
}

func (r *ChatCompletionResponse) GetContent() string {
	if len(r.Choices) > 0 && r.Choices[0].Message != nil {
		return r.Choices[0].Message.Content
	}
	return ""
}

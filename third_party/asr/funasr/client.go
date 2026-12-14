package funasr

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
	defaultBaseURL      = "https://dashscope.aliyuncs.com/api/v1" // 默认基础URL
	submitPath          = "/services/audio/asr/transcription"     // 提交路径
	defaultModel        = "fun-asr"                               // 默认模型
	defaultPollInterval = 2 * time.Second                         // 轮询间隔
	defaultPollTimeout  = 10 * time.Minute                        // 轮询超时
	requestTimeout      = 60 * time.Second                        // 请求超时
)

type FunAsrClient struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

func NewFunAsrClient(apiKey string, model string) *FunAsrClient {
	if model == "" {
		model = defaultModel
	}
	return &FunAsrClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// Submit 提交任务
func (c *FunAsrClient) Submit(ctx context.Context, fileURLs []string, languageHints []string) (string, error) {
	reqBody := &TranscriptionRequest{
		Model: c.model,
		Input: TranscriptionInput{
			FileURLs: fileURLs,
		},
		Parameters: &TranscriptionParams{
			ChannelID:     []int{0},
			LanguageHints: languageHints,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	url := c.baseURL + submitPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-Async", "enable")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("funasr submit error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result TranscriptionSubmitResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	if result.Output == nil || result.Output.TaskID == "" {
		return "", fmt.Errorf("no task_id in response: %s", string(respBytes))
	}

	return result.Output.TaskID, nil
}

// Poll 轮询任务状态
func (c *FunAsrClient) Poll(ctx context.Context, taskID string) (*TranscriptionQueryResponse, error) {
	url := fmt.Sprintf("%s/tasks/%s", c.baseURL, taskID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("X-DashScope-Async", "enable")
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
		return nil, fmt.Errorf("funasr poll error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result TranscriptionQueryResponse
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &result, nil
}

// WaitForCompletion 等待任务完成
func (c *FunAsrClient) WaitForCompletion(ctx context.Context, taskID string) (*TranscriptionQueryResponse, error) {
	deadline := time.Now().Add(defaultPollTimeout)
	ticker := time.NewTicker(defaultPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return nil, fmt.Errorf("task %s timed out", taskID)
			}

			result, err := c.Poll(ctx, taskID)
			if err != nil {
				return nil, err
			}

			if result.Output == nil {
				continue
			}

			switch result.Output.TaskStatus {
			case "SUCCEEDED":
				return result, nil
			case "FAILED", "UNKNOWN":
				return nil, fmt.Errorf("task %s ended with status: %s", taskID, result.Output.TaskStatus)
			}
		}
	}
}

// DownloadResult 下载结果
func (c *FunAsrClient) DownloadResult(ctx context.Context, transcriptionURL string) (*TranscriptionResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, transcriptionURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create download request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download result: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read result: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download error [%d]: %s", resp.StatusCode, string(respBytes))
	}

	var result TranscriptionResult
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("unmarshal result: %w", err)
	}

	return &result, nil
}

// GetAllText 获取所有文本
func (r *TranscriptionResult) GetAllText() string {
	var text string
	for i, t := range r.Transcripts {
		if i > 0 {
			text += "\n"
		}
		text += t.Text
	}
	return text
}

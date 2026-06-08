package fun_asr_realtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

const (
	defaultRealtimeWSSURL = "wss://dashscope.aliyuncs.com/api-ws/v1/inference" // 默认实时WSS URL
	defaultRealtimeModel  = "fun-asr-realtime"                                 // 默认实时模型
)

type FunAsrRealtimeClient struct {
	apiKey string
	model  string
	wssURL string
	taskID string
	conn   *websocket.Conn
	mu     sync.Mutex
}

func NewFunAsrRealtimeClient(apiKey string, model string, taskID string) *FunAsrRealtimeClient {
	if model == "" {
		model = defaultRealtimeModel
	}
	return &FunAsrRealtimeClient{
		apiKey: apiKey,
		model:  model,
		wssURL: defaultRealtimeWSSURL,
		taskID: taskID,
	}
}

// Connect 连接到funasr实时识别服务
func (c *FunAsrRealtimeClient) Connect(ctx context.Context, format string, sampleRate int, languageHints []string) error {
	header := http.Header{}
	header.Set("Authorization", "Bearer "+c.apiKey)

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, c.wssURL, header)
	if err != nil {
		return fmt.Errorf("dial funasr websocket: %w", err)
	}
	c.conn = conn

	runTask := ClientEvent{
		Header: &ClientEventHeader{
			Action:    "run-task",
			TaskID:    c.taskID,
			Streaming: "duplex",
		},
		Payload: &ClientRunTaskPayload{
			TaskGroup: "audio",
			Task:      "asr",
			Function:  "recognition",
			Model:     c.model,
			Parameters: &RunTaskParameters{
				Format:        format,
				SampleRate:    sampleRate,
				LanguageHints: languageHints,
			},
			Input: map[string]interface{}{},
		},
	}

	if err := c.sendJSON(ctx, runTask); err != nil {
		return fmt.Errorf("send run-task: %w", err)
	}

	return nil
}

// SendAudio 发送音频数据
func (c *FunAsrRealtimeClient) SendAudio(ctx context.Context, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
		return fmt.Errorf("send audio: %w", err)
	}
	return nil
}

// ReadMessage 读取消息
func (c *FunAsrRealtimeClient) ReadMessage(ctx context.Context) ([]byte, bool, error) {
	msgType, data, err := c.conn.ReadMessage()
	if err != nil {
		return nil, false, err
	}
	isText := msgType == websocket.TextMessage
	return data, isText, nil
}

// FinishTask 结束任务
func (c *FunAsrRealtimeClient) FinishTask(ctx context.Context) error {
	finishTask := ClientEvent{
		Header: &ClientEventHeader{
			Action:    "finish-task",
			TaskID:    c.taskID,
			Streaming: "duplex",
		},
		Payload: map[string]interface{}{
			"input": map[string]interface{}{},
		},
	}

	if err := c.sendJSON(ctx, finishTask); err != nil {
		return fmt.Errorf("send finish-task: %w", err)
	}
	return nil
}

// Close 关闭连接
func (c *FunAsrRealtimeClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

// sendJSON 发送 JSON 数据
func (c *FunAsrRealtimeClient) sendJSON(ctx context.Context, v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

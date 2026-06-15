package services

import (
	"context"
	"encoding/json"
	"sync"

	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/ecode"
	"gitee.com/czwd_1/smart-light/internal/pkg/global"
	"gitee.com/czwd_1/smart-light/internal/types"
	"gitee.com/czwd_1/smart-light/third_party/asr/funasr"
	realtime "gitee.com/czwd_1/smart-light/third_party/asr_realtime/fun_asr_realtime"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type AsrService interface {
	Transcribe(ctx context.Context, param *types.AsrRequest) (*types.AsrResponse, error)
	RealtimeProcess(ctx context.Context, clientConn *websocket.Conn, initMsg []byte)
}

type asrServiceImpl struct {
	asrClient *funasr.FunAsrClient
}

func NewAsrService() AsrService {
	return &asrServiceImpl{
		asrClient: funasr.NewFunAsrClient(config.FunAsrSetting.ApiKey, config.FunAsrSetting.Model),
	}
}

// Transcribe 语音识别
func (s *asrServiceImpl) Transcribe(ctx context.Context, param *types.AsrRequest) (*types.AsrResponse, error) {
	if param.FileURL == "" {
		return nil, nil
	}
	if s.asrClient == nil {
		return nil, nil
	}

	taskID, err := s.asrClient.Submit(ctx, []string{param.FileURL}, param.LanguageHints)
	if err != nil {
		global.G_logger.Error("asr submit failed",
			zap.String("file_url", param.FileURL),
			zap.Error(err),
		)
		return nil, ecode.ErrAsrSubmitFailed
	}

	result, err := s.asrClient.WaitForCompletion(ctx, taskID)
	if err != nil {
		global.G_logger.Error("asr poll failed",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return nil, ecode.ErrAsrPollFailed
	}

	for _, r := range result.Output.Results {
		if r.SubtaskStatus == "SUCCEEDED" && r.TranscriptionURL != "" {
			transResult, err := s.asrClient.DownloadResult(ctx, r.TranscriptionURL)
			if err != nil {
				global.G_logger.Error("asr download result failed",
					zap.String("transcription_url", r.TranscriptionURL),
					zap.Error(err),
				)
				return nil, ecode.ErrAsrTranscribeFailed
			}

			return &types.AsrResponse{
				Text:       transResult.GetAllText(),
				DurationMs: transResult.Properties.OriginalDurationInMilliseconds,
			}, nil
		}
	}

	return nil, nil
}

// RealtimeProcess 实时语音识别处理
func (s *asrServiceImpl) RealtimeProcess(ctx context.Context, clientConn *websocket.Conn, initMsg []byte) {
	format, sampleRate, languageHints := parseInitParams(initMsg)

	// 创建实时语音识别客户端
	taskID := uuid.New().String()
	funAsrRealtimeClient := realtime.NewFunAsrRealtimeClient(
		config.FunAsrRealtimeSetting.ApiKey,
		config.FunAsrRealtimeSetting.Model,
		taskID,
	)

	if err := funAsrRealtimeClient.Connect(ctx, format, sampleRate, languageHints); err != nil {
		global.G_logger.Error("asr realtime connect failed",
			zap.String("task_id", taskID),
			zap.String("format", format),
			zap.Int("sample_rate", sampleRate),
			zap.Error(err),
		)
		clientConn.WriteJSON(map[string]interface{}{
			"event": "error", "code": ecode.ErrAsrRealtimeConnect.Code, "message": ecode.ErrAsrRealtimeConnect.Message,
		})
		clientConn.Close()
		return
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go s.forwardAudio(ctx, &wg, clientConn, funAsrRealtimeClient)
	go s.forwardResults(ctx, &wg, clientConn, funAsrRealtimeClient, taskID)

	go func() {
		wg.Wait()
		funAsrRealtimeClient.Close()
		clientConn.Close()
	}()
}

func (s *asrServiceImpl) forwardAudio(ctx context.Context, wg *sync.WaitGroup, clientConn *websocket.Conn, funASRClient *realtime.FunAsrRealtimeClient) {
	defer wg.Done()
	defer funASRClient.FinishTask(ctx)

	for {
		mt, data, err := clientConn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				global.G_logger.Debug("asr realtime client read error", zap.Error(err))
			}
			return
		}
		if mt == websocket.TextMessage {
			continue
		}
		if err := funASRClient.SendAudio(ctx, data); err != nil {
			global.G_logger.Error("asr realtime send audio failed", zap.Error(err))
			return
		}
	}
}

func (s *asrServiceImpl) forwardResults(ctx context.Context, wg *sync.WaitGroup, clientConn *websocket.Conn, funASRClient *realtime.FunAsrRealtimeClient, taskID string) {
	defer wg.Done()

	for {
		data, isText, err := funASRClient.ReadMessage(ctx)
		if err != nil {
			global.G_logger.Error("asr realtime read from upstream failed", zap.String("task_id", taskID), zap.Error(err))
			clientConn.WriteJSON(map[string]interface{}{
				"event": "error", "code": ecode.ErrAsrTranscribeFailed.Code, "message": ecode.ErrAsrTranscribeFailed.Message,
			})
			return
		}
		if !isText {
			continue
		}

		var srvEvent realtime.ServerEvent
		if err := json.Unmarshal(data, &srvEvent); err != nil || srvEvent.Header == nil {
			continue
		}

		switch srvEvent.Header.Event {
		case "task-started":
			clientConn.WriteJSON(map[string]interface{}{
				"event": "task-started", "task_id": taskID,
			})
		case "result-generated":
			payload, _ := json.Marshal(srvEvent.Payload)
			var rg realtime.ResultGeneratedPayload
			if json.Unmarshal(payload, &rg) == nil && rg.Output != nil && rg.Output.Sentence != nil {
				s := rg.Output.Sentence
				if !s.Heartbeat {
					clientConn.WriteJSON(map[string]interface{}{
						"event": "result",
						"text":  s.Text,
					})
				}
			}
		case "task-finished":
			clientConn.WriteJSON(map[string]interface{}{"event": "task-finished"})
			return
		case "task-failed":
			global.G_logger.Error("asr realtime task failed",
				zap.String("task_id", taskID),
				zap.String("error_code", srvEvent.Header.ErrorCode),
				zap.String("error_message", srvEvent.Header.ErrorMessage),
			)
			clientConn.WriteJSON(map[string]interface{}{
				"event": "task-failed", "code": ecode.ErrAsrTranscribeFailed.Code, "message": ecode.ErrAsrTranscribeFailed.Message,
			})
			return
		}
	}
}

func parseInitParams(msg []byte) (string, int, []string) {
	type initParams struct {
		Format        string   `json:"format"`
		SampleRate    int      `json:"sample_rate"`
		LanguageHints []string `json:"language_hints"`
	}
	format := "pcm"
	sampleRate := 16000
	var languageHints []string

	var params initParams
	if json.Unmarshal(msg, &params) == nil && params.Format != "" {
		format = params.Format
		if params.SampleRate > 0 {
			sampleRate = params.SampleRate
		}
		languageHints = params.LanguageHints
	}
	return format, sampleRate, languageHints
}

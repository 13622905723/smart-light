package handlers

import (
	"net/http"

	"gitee.com/czwd_1/smart-light/internal/config"
	"gitee.com/czwd_1/smart-light/internal/ecode"
	"gitee.com/czwd_1/smart-light/internal/pkg/global"
	"gitee.com/czwd_1/smart-light/internal/pkg/response"
	"gitee.com/czwd_1/smart-light/internal/services"
	"gitee.com/czwd_1/smart-light/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type AsrHandler interface {
	Transcribe(c *gin.Context)
	Realtime(c *gin.Context)
}

type asrHandler struct {
	service services.AsrService
}

func NewAsrHandler() AsrHandler {
	return &asrHandler{
		service: services.NewAsrService(),
	}
}

// @Summary 语音转文本
// @Description 提交音频文件进行语音识别转文本
// @Tags asr语音识别
// @Param param body types.AsrRequest true "语音识别请求"
// @Success 200 {object} response.Result{data=types.AsrResponse}
// @Router /api/v1/asr/transcribe [post]
func (h *asrHandler) Transcribe(c *gin.Context) {
	req := &types.AsrRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Failed(c, ecode.InvalidParam.Error(), nil)
		return
	}

	result, err := h.service.Transcribe(c, req)
	if err != nil {
		response.Failed(c, err.Error(), nil)
		return
	}

	response.Success(c, result)
}

// @Summary 实时语音转文本
// @Description 通过WebSocket实时识别语音流，首条TextMessage传递JSON初始化参数
// @Tags asr语音识别
// @Router /api/v1/asr/realtime [get]
func (h *asrHandler) Realtime(c *gin.Context) {
	if config.FunAsrRealtimeSetting == nil || !config.FunAsrRealtimeSetting.Enable {
		response.Failed(c, "service disabled", nil)
		return
	}

	conn, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		global.G_logger.Error("asr realtime ws upgrade failed", zap.Error(err))
		return
	}

	// 首条消息为初始化参数
	_, msg, err := conn.ReadMessage()
	if err != nil {
		global.G_logger.Debug("asr realtime init read failed", zap.Error(err))
		conn.Close()
		return
	}

	h.service.RealtimeProcess(c.Request.Context(), conn, msg)
}

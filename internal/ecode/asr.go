package ecode

var (
	asrBaseCode = 10100

	ErrAsrSubmitFailed     = NewEcode(asrBaseCode+1, "语音识别任务提交失败")
	ErrAsrPollFailed       = NewEcode(asrBaseCode+2, "语音识别任务查询失败")
	ErrAsrTranscribeFailed = NewEcode(asrBaseCode+3, "语音识别转换失败")
	ErrAsrRealtimeConnect  = NewEcode(asrBaseCode+4, "实时语音识别连接失败")
)

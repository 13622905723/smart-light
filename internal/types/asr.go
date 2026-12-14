package types

// 请求
type AsrRequest struct {
	FileURL       string   `json:"file_url" binding:"required" example:"https://example.com/audio.wav"`
	LanguageHints []string `json:"language_hints" example:"zh"`
}

type AsrResponse struct {
	Text       string `json:"text" example:"你好世界"`
	DurationMs int    `json:"duration_ms" example:"3834"`
}

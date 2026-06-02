package glm_5v_turbo

type ChatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Stream      bool          `json:"stream,omitempty"`
	Temperature *float64      `json:"temperature,omitempty"`
	TopP        *float64      `json:"top_p,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	DoSample    *bool         `json:"do_sample,omitempty"`
	Thinking    *Thinking     `json:"thinking,omitempty"`
	RequestID   string        `json:"request_id,omitempty"`
	UserID      string        `json:"user_id,omitempty"`
}

type Thinking struct {
	Type string `json:"type"`
}

type ChatMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type ImageURL struct {
	URL string `json:"url"`
}

type MultimodalContentItem struct {
	Type     string    `json:"type"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
	Text     string    `json:"text,omitempty"`
	VideoURL *VideoURL `json:"video_url,omitempty"`
	FileURL  *FileURL  `json:"file_url,omitempty"`
}

type VideoURL struct {
	URL string `json:"url"`
}

type FileURL struct {
	URL string `json:"url"`
}

type ChatCompletionResponse struct {
	ID        string       `json:"id"`
	RequestID string       `json:"request_id,omitempty"`
	Created   int64        `json:"created"`
	Model     string       `json:"model"`
	Choices   []ChatChoice `json:"choices"`
	Usage     *ChatUsage   `json:"usage,omitempty"`
}

type ChatChoice struct {
	Index        int          `json:"index"`
	Message      *ChatRespMsg `json:"message,omitempty"`
	FinishReason string       `json:"finish_reason,omitempty"`
}

type ChatRespMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatUsage struct {
	PromptTokens        float64              `json:"prompt_tokens"`
	CompletionTokens    float64              `json:"completion_tokens"`
	PromptTokensDetails *PromptTokensDetails `json:"prompt_tokens_details,omitempty"`
	TotalTokens         int                  `json:"total_tokens"`
}

type PromptTokensDetails struct {
	CachedTokens float64 `json:"cached_tokens"`
}

type ChatError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

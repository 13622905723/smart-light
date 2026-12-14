package funasr

type TranscriptionRequest struct {
	Model      string                 `json:"model"`
	Input      TranscriptionInput     `json:"input"`
	Parameters *TranscriptionParams   `json:"parameters,omitempty"`
}

type TranscriptionInput struct {
	FileURLs []string `json:"file_urls"`
}

type TranscriptionParams struct {
	ChannelID     []int    `json:"channel_id,omitempty"`
	LanguageHints []string `json:"language_hints,omitempty"`
}

type TranscriptionSubmitResponse struct {
	RequestID string                   `json:"request_id"`
	Output    *TranscriptionTaskOutput `json:"output,omitempty"`
	Code      string                   `json:"code,omitempty"`
	Message   string                   `json:"message,omitempty"`
}

type TranscriptionTaskOutput struct {
	TaskID     string `json:"task_id"`
	TaskStatus string `json:"task_status"`
}

type TranscriptionQueryResponse struct {
	RequestID string                       `json:"request_id"`
	Output    *TranscriptionQueryOutput    `json:"output,omitempty"`
	Code      string                       `json:"code,omitempty"`
	Message   string                       `json:"message,omitempty"`
}

type TranscriptionQueryOutput struct {
	TaskID     string                        `json:"task_id"`
	TaskStatus string                        `json:"task_status"`
	Results    []TranscriptionTaskResult     `json:"results,omitempty"`
}

type TranscriptionTaskResult struct {
	FileURL           string `json:"file_url"`
	SubtaskStatus     string `json:"subtask_status"`
	TranscriptionURL  string `json:"transcription_url,omitempty"`
}

type TranscriptionResult struct {
	FileURL     string                `json:"file_url"`
	Properties  AudioProperties        `json:"properties"`
	Transcripts []Transcript           `json:"transcripts"`
}

type AudioProperties struct {
	AudioFormat                   string `json:"audio_format"`
	Channels                      []int  `json:"channels"`
	OriginalSamplingRate          int    `json:"original_sampling_rate"`
	OriginalDurationInMilliseconds int   `json:"original_duration_in_milliseconds"`
}

type Transcript struct {
	ChannelID                     int        `json:"channel_id"`
	ContentDurationInMilliseconds int        `json:"content_duration_in_milliseconds"`
	Text                          string     `json:"text"`
	Sentences                     []Sentence `json:"sentences,omitempty"`
}

type Sentence struct {
	BeginTime  int    `json:"begin_time"`
	EndTime    int    `json:"end_time"`
	Text       string `json:"text"`
	SentenceID int    `json:"sentence_id"`
	Words      []Word `json:"words,omitempty"`
}

type Word struct {
	BeginTime   int    `json:"begin_time"`
	EndTime     int    `json:"end_time"`
	Text        string `json:"text"`
	Punctuation string `json:"punctuation"`
}

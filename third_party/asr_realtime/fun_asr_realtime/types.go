package fun_asr_realtime

type ClientEventHeader struct {
	Action    string `json:"action"`
	TaskID    string `json:"task_id"`
	Streaming string `json:"streaming"`
}

type ClientRunTaskPayload struct {
	TaskGroup  string                 `json:"task_group"`
	Task       string                 `json:"task"`
	Function   string                 `json:"function"`
	Model      string                 `json:"model"`
	Parameters *RunTaskParameters     `json:"parameters"`
	Input      map[string]interface{} `json:"input"`
}

type RunTaskParameters struct {
	Format                     string   `json:"format"`
	SampleRate                 int      `json:"sample_rate"`
	LanguageHints              []string `json:"language_hints,omitempty"`
	SemanticPunctuationEnabled *bool    `json:"semantic_punctuation_enabled,omitempty"`
	MaxSentenceSilence         *int     `json:"max_sentence_silence,omitempty"`
	Heartbeat                  *bool    `json:"heartbeat,omitempty"`
	VocabularyID               string   `json:"vocabulary_id,omitempty"`
	SpeechNoiseThreshold       *float64 `json:"speech_noise_threshold,omitempty"`
	MultiThresholdModeEnabled  *bool    `json:"multi_threshold_mode_enabled,omitempty"`
}

type ClientEvent struct {
	Header  *ClientEventHeader `json:"header"`
	Payload interface{}        `json:"payload"`
}

type ServerEventHeader struct {
	TaskID       string                 `json:"task_id"`
	Event        string                 `json:"event"`
	ErrorCode    string                 `json:"error_code,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	Attributes   map[string]interface{} `json:"attributes"`
}

type TaskStartedPayload struct {
}

type ResultGeneratedPayload struct {
	Output *ResultOutput `json:"output"`
	Usage  *ResultUsage  `json:"usage,omitempty"`
}

type ResultOutput struct {
	Sentence *Sentence `json:"sentence"`
}

type Sentence struct {
	BeginTime   int    `json:"begin_time"`
	EndTime     int    `json:"end_time"`
	Text        string `json:"text"`
	Heartbeat   bool   `json:"heartbeat"`
	SentenceEnd bool   `json:"sentence_end"`
	SentenceID  int    `json:"sentence_id"`
	Words       []Word `json:"words,omitempty"`
}

type Word struct {
	BeginTime   int    `json:"begin_time"`
	EndTime     int    `json:"end_time"`
	Text        string `json:"text"`
	Punctuation string `json:"punctuation"`
}

type ResultUsage struct {
	Duration int `json:"duration"`
}

type TaskFinishedPayload struct {
	Output map[string]interface{} `json:"output"`
	Usage  interface{}            `json:"usage"`
}

type TaskFailedPayload struct {
}

type ServerEvent struct {
	Header  *ServerEventHeader `json:"header"`
	Payload interface{}        `json:"payload"`
}

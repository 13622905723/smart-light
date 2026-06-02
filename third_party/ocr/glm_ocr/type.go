package glm_ocr

// glmOcr请求
type GlmOcrRequest struct {
	Model                   string `json:"model"`
	File                    string `json:"file"`
	ReturnCropImages        bool   `json:"return_crop_images,omitempty"`
	NeedLayoutVisualization bool   `json:"need_layout_visualization,omitempty"`
	StartPageID             *int   `json:"start_page_id,omitempty"`
	EndPageID               *int   `json:"end_page_id,omitempty"`
	RequestID               string `json:"request_id,omitempty"`
	UserID                  string `json:"user_id,omitempty"`
}

// glmOcr响应
type GlmOcrResponse struct {
	ID                  string           `json:"id"`
	Created             int64            `json:"created"`
	Model               string           `json:"model"`
	MdResults           string           `json:"md_results"`
	LayoutDetails       [][]LayoutDetail `json:"layout_details,omitempty"`
	LayoutVisualization []string         `json:"layout_visualization,omitempty"`
	DataInfo            *DataInfo        `json:"data_info,omitempty"`
	Usage               *GlmOcrUsage     `json:"usage,omitempty"`
	RequestID           string           `json:"request_id,omitempty"`
}

type LayoutDetail struct {
	Index   int       `json:"index"`
	Label   string    `json:"label"`
	Bbox2d  []float64 `json:"bbox_2d"`
	Content string    `json:"content"`
	Height  int       `json:"height,omitempty"`
	Width   int       `json:"width,omitempty"`
}

type DataInfo struct {
	NumPages int        `json:"num_pages"`
	Pages    []PageInfo `json:"pages,omitempty"`
}

type PageInfo struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type GlmOcrUsage struct {
	PromptTokens        float64              `json:"prompt_tokens"`
	CompletionTokens    float64              `json:"completion_tokens"`
	PromptTokensDetails *PromptTokensDetails `json:"prompt_tokens_details,omitempty"`
	TotalTokens         int                  `json:"total_tokens"`
}

type PromptTokensDetails struct {
	CachedTokens float64 `json:"cached_tokens"`
}

type GlmOcrError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

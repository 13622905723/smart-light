package types

type OcrRequest struct {
	ImageURL string `json:"image_url" example:"https://example.com/image.png"` // 图片URL，支持PNG/JPG/WEBP
}

type OcrResponse struct {
	Text string `json:"text" example:"这是识别出的文字内容"` // 识别出的文本
}

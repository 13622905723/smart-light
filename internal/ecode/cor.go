package ecode

var (
	ocrBaseCode = 10000

	ErrOcrTranscribeImageFailed = NewEcode(ocrBaseCode+1, "图片识别失败")
	ErrOcrSplitImageFailed      = NewEcode(ocrBaseCode+2, "图片切分失败")
)

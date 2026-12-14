package imageutil

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"net/http"
)

type SplitRule struct {
	MinWidth  int
	MinHeight int
	Rows      int
	Cols      int
}

// 分割指定规则
var splitRules = []SplitRule{
	{MinWidth: 2048, MinHeight: 2048, Rows: 3, Cols: 3},
	{MinWidth: 1024, MinHeight: 1024, Rows: 2, Cols: 2},
	{MinWidth: 1024, MinHeight: 0, Rows: 1, Cols: 2},
	{MinWidth: 0, MinHeight: 1024, Rows: 2, Cols: 1},
	{MinWidth: 0, MinHeight: 0, Rows: 1, Cols: 1},
}

// MatchSplitRule 根据图像尺寸匹配分割规则
func MatchSplitRule(width, height int) (rows, cols int) {
	for _, rule := range splitRules {
		if width >= rule.MinWidth && height >= rule.MinHeight {
			return rule.Rows, rule.Cols
		}
	}
	// 没有匹配的规则，返回默认值
	return 1, 1
}

// DownloadImage 下载图像
func DownloadImage(ctx context.Context, imageURL string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create download request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download image status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read image body: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	return img, nil
}

// SplitImage 根据指定的行数和列数分割图像
func SplitImage(img image.Image, rows, cols int) []image.Image {
	bounds := img.Bounds()
	imgW := bounds.Dx()
	imgH := bounds.Dy()

	cellW := imgW / cols
	cellH := imgH / rows

	blocks := make([]image.Image, 0, rows*cols)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			x := c * cellW
			y := r * cellH
			w := cellW
			h := cellH
			if c == cols-1 {
				w = imgW - x
			}
			if r == rows-1 {
				h = imgH - y
			}

			rect := image.Rect(0, 0, w, h)
			block := image.NewRGBA(rect)
			draw.Draw(block, rect, img, image.Point{X: x, Y: y}, draw.Src)
			blocks = append(blocks, block)
		}
	}
	return blocks
}

// EncodeBase64DataURL 将图像编码为 Base64 数据 URL
func EncodeBase64DataURL(img image.Image) (string, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("encode png: %w", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// SplitAndEncode 下载图像并分割编码为 Base64 数据 URL
func SplitAndEncode(ctx context.Context, imageURL string) ([]string, int, int, error) {
	img, err := DownloadImage(ctx, imageURL)
	if err != nil {
		return nil, 0, 0, err
	}

	bounds := img.Bounds()
	rows, cols := MatchSplitRule(bounds.Dx(), bounds.Dy())

	blocks := SplitImage(img, rows, cols)

	dataURLs := make([]string, len(blocks))
	for i, block := range blocks {
		du, err := EncodeBase64DataURL(block)
		if err != nil {
			return nil, 0, 0, fmt.Errorf("encode block %d: %w", i, err)
		}
		dataURLs[i] = du
	}

	return dataURLs, rows, cols, nil
}

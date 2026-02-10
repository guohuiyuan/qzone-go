package qzone

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	uploadImageURL = "https://up.qzone.qq.com/cgi-bin/upload/cgi_upload_image"
)

// UploadImage 上传单张图片（传入图片二进制数据）
func (c *Client) UploadImage(ctx context.Context, imageData []byte) (*UploadResult, error) {
	sess := c.session
	b64 := base64.StdEncoding.EncodeToString(imageData)

	data := map[string]string{
		"filename":    "filename",
		"uploadtype":  "1",
		"albumtype":   "7",
		"skey":        sess.skey,
		"uin":         sess.QQ(),
		"p_skey":      sess.pSkey,
		"output_type": "json",
		"base64":      "1",
		"picfile":     b64,
	}

	headers := map[string]string{
		"Referer": fmt.Sprintf("%s/%s", baseURL, sess.QQ()),
		"Origin":  baseURL,
	}

	raw, err := c.postWithHeaders(ctx, uploadImageURL, nil, data, headers)
	if err != nil {
		return nil, fmt.Errorf("upload image: %w", err)
	}

	resp := NewApiResponse(raw, WithCodeKey("ret"), WithMsgKeys("msg"))
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	picBo, richVal, err := parseUploadResult(raw)
	if err != nil {
		return nil, err
	}

	dataMap, _ := raw["data"].(map[string]any)
	result := &UploadResult{
		URL:     toStr(dataMap["url"]),
		AlbumID: toStr(dataMap["albumid"]),
		Lloc:    toStr(dataMap["lloc"]),
		Sloc:    toStr(dataMap["sloc"]),
		Type:    toInt(dataMap["type"]),
		Width:   toInt(dataMap["width"]),
		Height:  toInt(dataMap["height"]),
		PicBo:   picBo,
		RichVal: richVal,
	}
	return result, nil
}

// UploadImageBase64 上传单张图片（传入 base64 编码的图片）
func (c *Client) UploadImageBase64(ctx context.Context, base64Img string) (*UploadResult, error) {
	data, err := base64.StdEncoding.DecodeString(base64Img)
	if err != nil {
		return nil, fmt.Errorf("decode base64: %w", err)
	}
	return c.UploadImage(ctx, data)
}

// DownloadImage 下载图片（辅助方法）
func (c *Client) DownloadImage(ctx context.Context, imageURL string) ([]byte, error) {
	// QQ 空间图片有时用 https 会失败
	imageURL = strings.Replace(imageURL, "https://", "http://", 1)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

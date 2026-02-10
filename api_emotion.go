package qzone

import (
	"context"
	"fmt"
	"strings"
)

const (
	emotionPublishURL = "https://user.qzone.qq.com/proxy/domain/taotao.qzone.qq.com/cgi-bin/emotion_cgi_publish_v6"
	emotionDeleteURL  = "https://h5.qzone.qq.com/proxy/domain/taotao.qzone.qq.com/cgi-bin/emotion_cgi_delete_v6"
)

// Publish 发表说说
//
// text: 文本内容
// opt:  可选参数（图片等），传 nil 表示纯文本
//
// 返回 ApiResponse，其中 Data 包含 t1_tid 等信息
func (c *Client) Publish(ctx context.Context, text string, opt *PublishOption) (*ApiResponse, error) {
	sess := c.session
	data := map[string]string{
		"syn_tweet_verson": "1",
		"paramstr":         "1",
		"who":              "1",
		"con":              text,
		"feedversion":      "1",
		"ver":              "1",
		"ugc_right":        "1",
		"to_sign":          "0",
		"hostuin":          sess.QQ(),
		"code_version":     "1",
		"format":           "json",
		"qzreferrer":       fmt.Sprintf("%s/%s", baseURL, sess.QQ()),
	}

	// 处理图片
	if opt != nil {
		var allImages [][]byte

		// 先添加直接传入的二进制图片
		allImages = append(allImages, opt.ImageBytes...)

		// 下载 URL 图片
		for _, u := range opt.ImageURLs {
			imgData, err := c.DownloadImage(ctx, u)
			if err != nil {
				c.logger.Warn("下载图片失败", "url", u, "error", err)
				continue
			}
			allImages = append(allImages, imgData)
		}

		if len(allImages) > 0 {
			picBos := make([]string, 0, len(allImages))
			richVals := make([]string, 0, len(allImages))

			for _, img := range allImages {
				result, err := c.UploadImage(ctx, img)
				if err != nil {
					return nil, fmt.Errorf("upload image: %w", err)
				}
				picBos = append(picBos, result.PicBo)
				richVals = append(richVals, result.RichVal)
			}

			data["pic_bo"] = strings.Join(picBos, ",")
			data["richtype"] = "1"
			data["richval"] = strings.Join(richVals, "\t")
		}
	}

	params := map[string]string{
		"g_tk": sess.GTK2(),
		"uin":  sess.QQ(),
	}

	raw, err := c.post(ctx, emotionPublishURL, params, data)
	if err != nil {
		return nil, fmt.Errorf("publish: %w", err)
	}
	return NewApiResponse(raw), nil
}

// Delete 删除指定说说
func (c *Client) Delete(ctx context.Context, tid string) (*ApiResponse, error) {
	sess := c.session
	params := map[string]string{
		"g_tk": sess.GTK2(),
	}
	data := map[string]string{
		"uin":        sess.QQ(),
		"topicId":    fmt.Sprintf("%s_%s__1", sess.QQ(), tid),
		"feedsType":  "0",
		"feedsFlag":  "0",
		"feedsKey":   tid,
		"feedsAppid": "311",
		"fupdate":    "1",
		"ref":        "feeds",
		"qzreferrer": fmt.Sprintf("https://user.qzone.qq.com/proxy/domain/ic2.qzone.qq.com/cgi-bin/feeds/feeds_html_module?g_iframeUser=1&i_uin=%s&i_login_uin=%s&mode=4&previewV8=1&style=35&version=8&needDelOpr=true", sess.QQ(), sess.QQ()),
	}

	raw, err := c.post(ctx, emotionDeleteURL, params, data)
	if err != nil {
		return nil, fmt.Errorf("delete: %w", err)
	}
	return NewApiResponse(raw), nil
}

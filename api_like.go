package qzone

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

const (
	dolikeURL = "https://user.qzone.qq.com/proxy/domain/w.qzone.qq.com/cgi-bin/likes/internal_dolike_app"
)

// Like 点赞指定说说
//
// targetUIN: 说说所有者的 QQ 号
// tid:       说说 ID
func (c *Client) Like(ctx context.Context, targetUIN int64, tid string) (*ApiResponse, error) {
	sess := c.session
	params := map[string]string{
		"g_tk": sess.GTK2(),
	}
	data := map[string]string{
		"qzreferrer": fmt.Sprintf("%s/%s", baseURL, sess.QQ()),
		"opuin":      sess.QQ(),
		"unikey":     fmt.Sprintf("%s/%d/mood/%s", baseURL, targetUIN, tid),
		"curkey":     fmt.Sprintf("%s/%d/mood/%s", baseURL, targetUIN, tid),
		"appid":      "311",
		"from":       "1",
		"typeid":     "0",
		"abstime":    strconv.FormatInt(time.Now().Unix(), 10),
		"fid":        tid,
		"active":     "0",
		"format":     "json",
		"fupdate":    "1",
	}

	raw, err := c.post(ctx, dolikeURL, params, data)
	if err != nil {
		return nil, fmt.Errorf("like: %w", err)
	}
	return NewApiResponse(raw), nil
}

// LikePost 点赞指定 Post 对象（便捷方法）
func (c *Client) LikePost(ctx context.Context, post *Post) (*ApiResponse, error) {
	return c.Like(ctx, post.UIN, post.TID)
}

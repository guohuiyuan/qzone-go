package qzone

import (
	"context"
	"fmt"
	"strconv"
)

const (
	commentURL = "https://user.qzone.qq.com/proxy/domain/taotao.qzone.qq.com/cgi-bin/emotion_cgi_re_feeds"
	replyURL   = "https://h5.qzone.qq.com/proxy/domain/taotao.qzone.qq.com/cgi-bin/emotion_cgi_re_feeds"
)

// PostComment 评论指定说说
//
// targetUIN: 说说所有者的 QQ 号
// tid:       说说 ID
// content:   评论内容
func (c *Client) PostComment(ctx context.Context, targetUIN int64, tid string, content string) (*ApiResponse, error) {
	sess := c.session
	params := map[string]string{
		"g_tk": sess.GTK2(),
	}
	data := map[string]string{
		"topicId":    fmt.Sprintf("%d_%s__1", targetUIN, tid),
		"uin":        sess.QQ(),
		"hostUin":    strconv.FormatInt(targetUIN, 10),
		"feedsType":  "100",
		"inCharset":  "utf-8",
		"outCharset": "utf-8",
		"plat":       "qzone",
		"source":     "ic",
		"platformid": "52",
		"format":     "fs",
		"ref":        "feeds",
		"content":    content,
	}

	raw, err := c.post(ctx, commentURL, params, data)
	if err != nil {
		return nil, fmt.Errorf("comment: %w", err)
	}
	return NewApiResponse(raw), nil
}

// CommentPost 评论指定 Post（便捷方法）
func (c *Client) CommentPost(ctx context.Context, post *Post, content string) (*ApiResponse, error) {
	return c.PostComment(ctx, post.UIN, post.TID, content)
}

// Reply 回复评论
//
// post:    说说对象
// comment: 要回复的评论
// content: 回复内容
func (c *Client) Reply(ctx context.Context, post *Post, comment *Comment, content string) (*ApiResponse, error) {
	sess := c.session
	params := map[string]string{
		"g_tk": sess.GTK2(),
	}
	data := map[string]string{
		"topicId":    fmt.Sprintf("%d_%s__1", post.UIN, post.TID),
		"uin":        sess.QQ(),
		"hostUin":    strconv.FormatInt(post.UIN, 10),
		"feedsType":  "100",
		"inCharset":  "utf-8",
		"outCharset": "utf-8",
		"plat":       "qzone",
		"source":     "ic",
		"platformid": "52",
		"format":     "fs",
		"ref":        "feeds",
		"content":    content,
		"commentId":  strconv.FormatInt(comment.TID, 10),
		"commentUin": strconv.FormatInt(comment.UIN, 10),
		"richval":    "",
		"richtype":   "",
		"private":    "0",
		"paramstr":   "2",
		"qzreferrer": fmt.Sprintf("https://user.qzone.qq.com/%s/main", sess.QQ()),
	}

	headers := map[string]string{
		"Content-Type":   "application/x-www-form-urlencoded;charset=UTF-8",
		"Sec-Fetch-Dest": "empty",
		"Sec-Fetch-Mode": "cors",
		"Sec-Fetch-Site": "same-site",
		"User-Agent":     userAgent,
		"Referer":        "https://user.qzone.qq.com/",
		"Origin":         "https://user.qzone.qq.com",
	}

	raw, err := c.postWithHeaders(ctx, replyURL, params, data, headers)
	if err != nil {
		return nil, fmt.Errorf("reply: %w", err)
	}
	return NewApiResponse(raw), nil
}

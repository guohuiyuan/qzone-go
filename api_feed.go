package qzone

import (
	"context"
	"fmt"
	"strconv"
)

const (
	msglistURL   = "https://user.qzone.qq.com/proxy/domain/taotao.qq.com/cgi-bin/emotion_cgi_msglist_v6"
	msgdetailURL = "https://h5.qzone.qq.com/proxy/domain/taotao.qq.com/cgi-bin/emotion_cgi_msgdetail_v6"
	feedsListURL = "https://user.qzone.qq.com/proxy/domain/ic2.qzone.qq.com/cgi-bin/feeds/feeds3_html_more"
)

// GetFeedsOption 获取说说列表的选项
type GetFeedsOption struct {
	Pos      int // 起始位置（默认 0）
	Num      int // 获取数量（默认 20）
	ReplyNum int // 每条说说的评论数（默认 100）
}

func (o *GetFeedsOption) defaults() {
	if o.Num == 0 {
		o.Num = 20
	}
	if o.ReplyNum == 0 {
		o.ReplyNum = 100
	}
}

// GetFeeds 获取指定 QQ 号的说说列表
//
//	posts, err := client.GetFeeds(ctx, 123456789, nil)
//	posts, err := client.GetFeeds(ctx, 123456789, &qzone.GetFeedsOption{Num: 5})
func (c *Client) GetFeeds(ctx context.Context, targetUIN int64, opt *GetFeedsOption) ([]Post, error) {
	if opt == nil {
		opt = &GetFeedsOption{}
	}
	opt.defaults()

	sess := c.session
	params := map[string]string{
		"g_tk":                 sess.GTK2(),
		"uin":                  strconv.FormatInt(targetUIN, 10),
		"ftype":                "0",
		"sort":                 "0",
		"pos":                  strconv.Itoa(opt.Pos),
		"num":                  strconv.Itoa(opt.Num),
		"replynum":             strconv.Itoa(opt.ReplyNum),
		"callback":             "_preloadCallback",
		"code_version":         "1",
		"format":               "json",
		"need_comment":         "1",
		"need_private_comment": "1",
	}

	raw, err := c.get(ctx, msglistURL, params)
	if err != nil {
		return nil, fmt.Errorf("get feeds: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	msglist, ok := raw["msglist"].([]any)
	if !ok {
		return nil, nil // 空列表
	}

	return parseFeeds(msglist), nil
}

// GetMyFeeds 获取自己的说说列表
func (c *Client) GetMyFeeds(ctx context.Context, opt *GetFeedsOption) ([]Post, error) {
	return c.GetFeeds(ctx, c.session.UIN(), opt)
}

// GetDetail 获取单条说说详情（含完整评论）
func (c *Client) GetDetail(ctx context.Context, targetUIN int64, tid string) (*Post, error) {
	sess := c.session
	params := map[string]string{
		"uin":    strconv.FormatInt(targetUIN, 10),
		"tid":    tid,
		"format": "json",
		"g_tk":   sess.GTK2(),
	}

	raw, err := c.get(ctx, msgdetailURL, params)
	if err != nil {
		return nil, fmt.Errorf("get detail: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	// format=json 时，detail 接口的 post 数据直接在顶层
	// format=jsonp 时，数据可能在 msglist 中
	msglist, ok := raw["msglist"].([]any)
	if ok && len(msglist) > 0 {
		posts := parseFeeds(msglist)
		if len(posts) > 0 {
			return &posts[0], nil
		}
	}

	// 顶层就是 post 数据（format=json 的情况）
	if _, hasTID := raw["tid"]; hasTID {
		posts := parseFeeds([]any{raw})
		if len(posts) > 0 {
			return &posts[0], nil
		}
	}

	return nil, fmt.Errorf("detail: cannot extract post from response")
}

// GetPostDetail 获取指定 Post 的完整详情（便捷方法）
func (c *Client) GetPostDetail(ctx context.Context, post *Post) (*Post, error) {
	return c.GetDetail(ctx, post.UIN, post.TID)
}

// GetRecentFeeds 获取好友最近动态（自己的时间线）
func (c *Client) GetRecentFeeds(ctx context.Context, page int) (*ApiResponse, error) {
	if page <= 0 {
		page = 1
	}
	sess := c.session
	params := map[string]string{
		"uin":             sess.QQ(),
		"scope":           "0",
		"view":            "1",
		"filter":          "all",
		"flag":            "1",
		"applist":         "all",
		"pagenum":         strconv.Itoa(page),
		"aisortEndTime":   "0",
		"aisortOffset":    "0",
		"aisortBeginTime": "0",
		"begintime":       "0",
		"format":          "json",
		"g_tk":            sess.GTK2(),
		"useutf8":         "1",
		"outputhtmlfeed":  "1",
	}

	raw, err := c.get(ctx, feedsListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get recent feeds: %w", err)
	}
	return NewApiResponse(raw), nil
}

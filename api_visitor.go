package qzone

import (
	"context"
	"fmt"
)

const (
	visitorURL = "https://h5.qzone.qq.com/proxy/domain/g.qzone.qq.com/cgi-bin/friendshow/cgi_get_visitor_more"
)

// GetVisitors 获取空间访客记录
func (c *Client) GetVisitors(ctx context.Context) (*VisitorSummary, error) {
	sess := c.session
	params := map[string]string{
		"uin":     sess.QQ(),
		"mask":    "7",
		"g_tk":    sess.GTK2(),
		"page":    "1",
		"fupdate": "1",
		"clear":   "1",
	}

	raw, err := c.get(ctx, visitorURL, params)
	if err != nil {
		return nil, fmt.Errorf("get visitors: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseVisitors(raw), nil
}

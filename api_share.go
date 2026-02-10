package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// ──────────────────────────────────────────
// 分享 API
// ──────────────────────────────────────────

// GetSharesOption 获取分享列表的选项
type GetSharesOption struct {
	Pos int // 起始位置（默认 0）
	Num int // 获取数量（默认 20）
}

func (o *GetSharesOption) defaults() {
	if o.Num == 0 {
		o.Num = 20
	}
}

// GetShares 获取分享列表
//
// targetUIN: 目标 QQ 号
func (c *Client) GetShares(ctx context.Context, targetUIN int64, opt *GetSharesOption) (*ShareList, error) {
	if opt == nil {
		opt = &GetSharesOption{}
	}
	opt.defaults()

	sess := c.session
	t := strconv.FormatFloat(rand.Float64(), 'f', 9, 64)
	params := map[string]string{
		"g_tk":        sess.GTK2(),
		"callback":    "shine0_Callback",
		"t":           t,
		"uin":         sess.QQ(),
		"hostUin":     strconv.FormatInt(targetUIN, 10),
		"start":       strconv.Itoa(opt.Pos),
		"num":         strconv.Itoa(opt.Num),
		"inCharset":   "utf-8",
		"outCharset":  "utf-8",
		"refer":       "qzone",
		"source":      "qzone",
		"callbackFun": "shine0",
		"_":           strconv.FormatInt(time.Now().UnixMilli(), 10),
	}

	raw, err := c.get(ctx, shareListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get shares: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &ShareList{
		Total: toInt(raw["total"]),
	}

	shares, _ := raw["shares"].([]any)
	for _, item := range shares {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		s := Share{
			ID:         toStr(m["id"]),
			UIN:        int64(toInt(m["uin"])),
			Nickname:   toStr(m["nickname"]),
			Type:       toInt(m["type"]),
			Title:      toStr(m["title"]),
			Desc:       toStr(m["desc"]),
			ShareURL:   toStr(m["share_url"]),
			SourceName: toStr(m["source_name"]),
			SourceURL:  toStr(m["source_url"]),
			ShareTime:  int64(toInt(m["sharetime"])),
			ShareCount: toInt(m["sharecount"]),
			CommentNum: toInt(m["cmtnum"]),
			LikeNum:    toInt(m["likenum"]),
		}
		// 提取配图
		if pics, ok := m["images"].([]any); ok {
			for _, p := range pics {
				if u := toStr(p); u != "" {
					s.Images = append(s.Images, u)
				}
			}
		}
		result.Items = append(result.Items, s)
	}
	return result, nil
}

// GetShareComments 获取分享评论
func (c *Client) GetShareComments(ctx context.Context, targetUIN int64, shareID string, pos, num int) ([]Comment, error) {
	if num == 0 {
		num = 20
	}

	sess := c.session
	t := strconv.FormatFloat(rand.Float64(), 'f', 9, 64)
	params := map[string]string{
		"g_tk":        sess.GTK2(),
		"callback":    "shine0_Callback",
		"t":           t,
		"uin":         sess.QQ(),
		"hostUin":     strconv.FormatInt(targetUIN, 10),
		"sId":         shareID,
		"start":       strconv.Itoa(pos),
		"num":         strconv.Itoa(num),
		"inCharset":   "utf-8",
		"outCharset":  "utf-8",
		"refer":       "qzone",
		"source":      "qzone",
		"callbackFun": "shine0",
		"_":           strconv.FormatInt(time.Now().UnixMilli(), 10),
	}

	raw, err := c.get(ctx, shareCommentsURL, params)
	if err != nil {
		return nil, fmt.Errorf("get share comments: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseGeneralComments(raw), nil
}

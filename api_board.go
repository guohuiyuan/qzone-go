package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
)

// ──────────────────────────────────────────
// 留言板 API
// ──────────────────────────────────────────

// GetBoardMessagesOption 获取留言列表选项
type GetBoardMessagesOption struct {
	Pos int // 起始位置（默认 0）
	Num int // 获取数量（默认 20）
}

func (o *GetBoardMessagesOption) defaults() {
	if o.Num == 0 {
		o.Num = 20
	}
}

// GetBoardMessages 获取留言板列表
//
// targetUIN: 目标 QQ 号
func (c *Client) GetBoardMessages(ctx context.Context, targetUIN int64, opt *GetBoardMessagesOption) (*BoardList, error) {
	if opt == nil {
		opt = &GetBoardMessagesOption{}
	}
	opt.defaults()

	sess := c.session
	params := map[string]string{
		"uin":        sess.QQ(),
		"hostUin":    strconv.FormatInt(targetUIN, 10),
		"start":      strconv.Itoa(opt.Pos),
		"s":          strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"format":     "jsonp",
		"num":        strconv.Itoa(opt.Num),
		"inCharset":  "utf-8",
		"outCharset": "utf-8",
		"g_tk":       sess.GTK2(),
	}

	raw, err := c.get(ctx, boardListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get board messages: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &BoardList{
		Total: toInt(raw["total"]),
	}

	if data, ok := raw["data"].(map[string]any); ok {
		if items, ok := data["commentList"].([]any); ok {
			for _, item := range items {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				msg := BoardMessage{
					ID:          int64(toInt(m["id"])),
					UIN:         int64(toInt(m["uin"])),
					Nickname:    toStr(m["nickname"]),
					Content:     toStr(m["htmlContent"]),
					HTMLContent: toStr(m["htmlContent"]),
					CreateTime:  int64(toInt(m["pubtime"])),
					ReplyNum:    toInt(m["replyNum"]),
					Secret:      toInt(m["secret"]),
				}
				// 如果有 ubbContent，用作纯文本
				if plain := toStr(m["ubbContent"]); plain != "" {
					msg.Content = plain
				}
				result.Items = append(result.Items, msg)
			}
		}
	}
	return result, nil
}

// GetMyBoardMessages 获取自己的留言板
func (c *Client) GetMyBoardMessages(ctx context.Context, opt *GetBoardMessagesOption) (*BoardList, error) {
	return c.GetBoardMessages(ctx, c.UIN(), opt)
}

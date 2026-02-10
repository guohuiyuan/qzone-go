package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// ──────────────────────────────────────────
// 视频 API
// ──────────────────────────────────────────

// GetVideosOption 获取视频列表的选项
type GetVideosOption struct {
	Pos int // 起始位置（默认 0）
	Num int // 获取数量（默认 20）
}

func (o *GetVideosOption) defaults() {
	if o.Num == 0 {
		o.Num = 20
	}
}

// GetVideos 获取视频列表
//
// targetUIN: 目标 QQ 号
func (c *Client) GetVideos(ctx context.Context, targetUIN int64, opt *GetVideosOption) (*VideoList, error) {
	if opt == nil {
		opt = &GetVideosOption{}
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
		"appid":       "4",
		"getMethod":   "2",
		"start":       strconv.Itoa(opt.Pos),
		"count":       strconv.Itoa(opt.Num),
		"need_old":    "0",
		"getUserInfo": "0",
		"inCharset":   "utf-8",
		"outCharset":  "utf-8",
		"refer":       "qzone",
		"source":      "qzone",
		"callbackFun": "shine0",
		"_":           strconv.FormatInt(time.Now().UnixMilli(), 10),
	}

	raw, err := c.get(ctx, videoListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get videos: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &VideoList{
		Total: toInt(raw["total"]),
	}

	videos, _ := raw["videos"].([]any)
	for _, item := range videos {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		v := Video{
			TID:        toStr(m["tid"]),
			Title:      toStr(m["title"]),
			Desc:       toStr(m["desc"]),
			URL:        toStr(m["url"]),
			PreviewURL: toStr(m["pre"]),
			Width:      toInt(m["width"]),
			Height:     toInt(m["height"]),
			Duration:   toInt(m["duration"]),
			UploadTime: int64(toInt(m["uploadtime"])),
			CommentNum: toInt(m["cmtnum"]),
		}
		result.Items = append(result.Items, v)
	}
	return result, nil
}

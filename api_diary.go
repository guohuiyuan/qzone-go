package qzone

import (
	"context"
	"fmt"
	"strconv"
)

// ──────────────────────────────────────────
// 私密日记 API
// ──────────────────────────────────────────

// GetDiariesOption 获取私密日记列表选项
type GetDiariesOption struct {
	Pos int // 起始位置
	Num int // 获取数量（默认 15）
}

func (o *GetDiariesOption) defaults() {
	if o.Num == 0 {
		o.Num = 15
	}
}

// GetDiaries 获取私密日记列表（仅自己可见）
func (c *Client) GetDiaries(ctx context.Context, opt *GetDiariesOption) (*DiaryList, error) {
	if opt == nil {
		opt = &GetDiariesOption{}
	}
	opt.defaults()

	sess := c.session
	params := map[string]string{
		"uin":  sess.QQ(),
		"pos":  strconv.Itoa(opt.Pos),
		"num":  strconv.Itoa(opt.Num),
		"g_tk": sess.GTK2(),
	}

	raw, err := c.get(ctx, diaryListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get diaries: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &DiaryList{
		Total: toInt(raw["totalCnt"]),
	}

	list, _ := raw["titlelist"].([]any)
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		d := Diary{
			DiaryID:    toStr(m["diaryid"]),
			Title:      toStr(m["title"]),
			Summary:    toStr(m["summary"]),
			CreateTime: int64(toInt(m["pubtime"])),
		}
		result.Items = append(result.Items, d)
	}
	return result, nil
}

// GetDiaryDetail 获取私密日记详情
//
// diaryID: 日记 ID
func (c *Client) GetDiaryDetail(ctx context.Context, diaryID string) (*Diary, error) {
	sess := c.session
	params := map[string]string{
		"uin":     sess.QQ(),
		"diaryid": diaryID,
		"g_tk":    sess.GTK2(),
	}

	raw, err := c.get(ctx, diaryInfoURL, params)
	if err != nil {
		return nil, fmt.Errorf("get diary detail: %w", err)
	}

	return &Diary{
		DiaryID: diaryID,
		Title:   toStr(raw["title"]),
		Content: toStr(raw["blogText"]),
	}, nil
}

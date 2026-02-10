package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
)

// ──────────────────────────────────────────
// 日志 API
// ──────────────────────────────────────────

// GetBlogsOption 获取日志列表的选项
type GetBlogsOption struct {
	Pos      int // 起始位置（默认 0）
	Num      int // 获取数量（默认 15）
	ViewType int // 0=列表视图, 1=摘要视图（默认 0）
}

func (o *GetBlogsOption) defaults() {
	if o.Num == 0 {
		o.Num = 15
	}
}

// GetBlogs 获取日志列表
//
// targetUIN: 目标 QQ 号
// opt:       可选参数，传 nil 使用默认值
func (c *Client) GetBlogs(ctx context.Context, targetUIN int64, opt *GetBlogsOption) (*BlogList, error) {
	if opt == nil {
		opt = &GetBlogsOption{}
	}
	opt.defaults()

	sess := c.session
	params := map[string]string{
		"hostUin":  strconv.FormatInt(targetUIN, 10),
		"uin":      sess.QQ(),
		"blogType": "0",
		"cateName": "",
		"cateHex":  "",
		"reqInfo":  "7",
		"pos":      strconv.Itoa(opt.Pos),
		"num":      strconv.Itoa(opt.Num),
		"sortType": "0",
		"absType":  strconv.Itoa(opt.ViewType),
		"source":   "0",
		"rand":     strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"ref":      "qzone",
		"g_tk":     sess.GTK2(),
		"verbose":  "1",
	}

	raw, err := c.get(ctx, blogsListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get blogs: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &BlogList{
		Total: toInt(raw["totalCnt"]),
	}

	list, _ := raw["list"].([]any)
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		blog := Blog{
			BlogID:     toStr(m["blogid"]),
			Title:      toStr(m["title"]),
			Summary:    toStr(m["abstract"]),
			Category:   toStr(m["cate"]),
			ReadCount:  toInt(m["readNum"]),
			CommentNum: toInt(m["replyNum"]),
			CreateTime: int64(toInt(m["pubtime"])),
			ModifyTime: int64(toInt(m["modifytime"])),
		}
		result.Items = append(result.Items, blog)
	}
	return result, nil
}

// GetMyBlogs 获取自己的日志列表
func (c *Client) GetMyBlogs(ctx context.Context, opt *GetBlogsOption) (*BlogList, error) {
	return c.GetBlogs(ctx, c.UIN(), opt)
}

// GetBlogDetail 获取日志详情（HTML 内容）
func (c *Client) GetBlogDetail(ctx context.Context, targetUIN int64, blogID string) (*Blog, error) {
	sess := c.session
	params := map[string]string{
		"uin":        strconv.FormatInt(targetUIN, 10),
		"blogid":     blogID,
		"styledm":    "qzonestyle.gtimg.cn",
		"imgdm":      "qzs.qq.com",
		"bdm":        "b.qzone.qq.com",
		"mode":       "2",
		"numperpage": "50",
		"timestamp":  strconv.FormatInt(sess.now(), 10),
		"ref":        "qzone",
		"page":       "1",
		"g_tk":       sess.GTK2(),
	}

	raw, err := c.get(ctx, blogsInfoURL, params)
	if err != nil {
		return nil, fmt.Errorf("get blog detail: %w", err)
	}

	return &Blog{
		BlogID:  blogID,
		Title:   toStr(raw["title"]),
		Content: toStr(raw["blogText"]),
	}, nil
}

// GetBlogComments 获取日志评论
//
// targetUIN: 目标 QQ 号
// blogID:    日志 ID
// pos:       起始位置
// num:       获取数量
func (c *Client) GetBlogComments(ctx context.Context, targetUIN int64, blogID string, pos, num int) ([]Comment, error) {
	if num == 0 {
		num = 20
	}
	sess := c.session
	params := map[string]string{
		"uin":        sess.QQ(),
		"num":        strconv.Itoa(num),
		"topicId":    fmt.Sprintf("%d_%s", targetUIN, blogID),
		"start":      strconv.Itoa(pos),
		"r":          strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"iNotice":    "0",
		"inCharset":  "utf-8",
		"outCharset": "utf-8",
		"format":     "jsonp",
		"ref":        "qzone",
		"g_tk":       sess.GTK2(),
	}

	raw, err := c.get(ctx, blogsCommentsURL, params)
	if err != nil {
		return nil, fmt.Errorf("get blog comments: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseGeneralComments(raw), nil
}

// GetBlogReadCount 获取日志阅读数
//
// targetUIN: 日志所有者 QQ 号
// blogIDs:   日志 ID 列表
func (c *Client) GetBlogReadCount(ctx context.Context, targetUIN int64, blogIDs []string) (map[string]int, error) {
	sess := c.session

	idStr := ""
	for i, id := range blogIDs {
		if i > 0 {
			idStr += "_"
		}
		idStr += id
	}

	params := map[string]string{
		"type":       "1",
		"uinList":    strconv.FormatInt(targetUIN, 10),
		"idList":     idStr,
		"r":          strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"iNotice":    "0",
		"inCharset":  "utf-8",
		"outCharset": "utf-8",
		"format":     "jsonp",
		"ref":        "qzone",
		"g_tk":       sess.GTK2(),
	}

	raw, err := c.get(ctx, blogsReadCntURL, params)
	if err != nil {
		return nil, fmt.Errorf("get blog read count: %w", err)
	}

	result := make(map[string]int)
	if data, ok := raw["data"].([]any); ok {
		for _, item := range data {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id := toStr(m["blogid"])
			count := toInt(m["readNum"])
			if id != "" {
				result[id] = count
			}
		}
	}
	return result, nil
}

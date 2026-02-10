package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// ──────────────────────────────────────────
// 增强 API: 点赞列表/计数, 说说配图, 说说评论分页, 单条访客
// ──────────────────────────────────────────

// ----- 点赞增强 -----

// GetLikeCount 获取指定内容的点赞数
//
// unikey: 格式如 "https://user.qzone.qq.com/{uin}/mood/{tid}"
func (c *Client) GetLikeCount(ctx context.Context, unikey string) (int, error) {
	sess := c.session
	params := map[string]string{
		"fupdate": "1",
		"unikey":  unikey,
		"g_tk":    sess.GTK2(),
	}

	raw, err := c.get(ctx, likeCountURL, params)
	if err != nil {
		return 0, fmt.Errorf("get like count: %w", err)
	}

	// 响应在 data[0].current.likedata.cnt
	if data, ok := raw["data"].([]any); ok && len(data) > 0 {
		if item, ok := data[0].(map[string]any); ok {
			if cur, ok := item["current"].(map[string]any); ok {
				if ld, ok := cur["likedata"].(map[string]any); ok {
					return toInt(ld["cnt"]), nil
				}
			}
		}
	}
	return 0, nil
}

// GetLikeList 获取点赞的人列表
//
// unikey:   格式如 "https://user.qzone.qq.com/{uin}/mood/{tid}"
// beginUIN: 翻页用，传 0 获取第一页
func (c *Client) GetLikeList(ctx context.Context, unikey string, beginUIN int64) (*LikeInfo, error) {
	sess := c.session
	ifFirstPage := "0"
	if beginUIN == 0 {
		ifFirstPage = "1"
	}

	params := map[string]string{
		"uin":           sess.QQ(),
		"unikey":        unikey,
		"begin_uin":     strconv.FormatInt(beginUIN, 10),
		"query_count":   "60",
		"if_first_page": ifFirstPage,
		"g_tk":          sess.GTK2(),
	}

	raw, err := c.get(ctx, likeListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get like list: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &LikeInfo{
		TotalCount: toInt(raw["total_number"]),
	}

	if data, ok := raw["data"].(map[string]any); ok {
		result.TotalCount = toInt(data["total_number"])
		if items, ok := data["like_uin_info"].([]any); ok {
			for _, item := range items {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				liker := Liker{
					UIN:      int64(toInt(m["fuin"])),
					Nickname: toStr(m["nick"]),
					Gender:   toInt(m["gender"]),
					Time:     int64(toInt(m["time"])),
				}
				result.Items = append(result.Items, liker)
			}
		}
	}
	return result, nil
}

// MakeLikeUnikey 构造说说点赞 unikey
func MakeLikeUnikey(uin int64, tid string) string {
	return fmt.Sprintf("%s/%d/mood/%s", baseURL, uin, tid)
}

// ----- 说说配图增强 -----

// GetMessageImages 获取说说的完整配图列表（超过 9 张时使用）
//
// targetUIN: 说说所有者 QQ 号
// tid:       说说 ID
func (c *Client) GetMessageImages(ctx context.Context, targetUIN int64, tid string) ([]string, error) {
	sess := c.session
	params := map[string]string{
		"r":         strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"tid":       tid,
		"uin":       strconv.FormatInt(targetUIN, 10),
		"t1_source": "1",
		"random":    strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"g_tk":      sess.GTK2(),
	}

	raw, err := c.get(ctx, msgImagesURL, params)
	if err != nil {
		return nil, fmt.Errorf("get message images: %w", err)
	}

	var urls []string
	if pics, ok := raw["pic"].([]any); ok {
		for _, p := range pics {
			pm, ok := p.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range []string{"url2", "url3", "url1", "smallurl"} {
				if u := toStr(pm[key]); u != "" {
					urls = append(urls, u)
					break
				}
			}
		}
	}
	return urls, nil
}

// ----- 说说评论分页 -----

// GetMessageComments 分页获取说说评论
//
// targetUIN: 说说所有者 QQ 号
// tid:       说说 ID
// pos:       起始位置
// num:       获取数量（默认 20）
func (c *Client) GetMessageComments(ctx context.Context, targetUIN int64, tid string, pos, num int) ([]Comment, error) {
	if num == 0 {
		num = 20
	}
	sess := c.session
	topicID := fmt.Sprintf("%d_%s", targetUIN, tid)

	params := map[string]string{
		"need_private_comment": "1",
		"uin":                  sess.QQ(),
		"hostUin":              strconv.FormatInt(targetUIN, 10),
		"start":                strconv.Itoa(pos),
		"num":                  strconv.Itoa(num),
		"order":                "0",
		"topicId":              topicID,
		"format":               "jsonp",
		"inCharset":            "utf-8",
		"outCharset":           "utf-8",
		"ref":                  "qzone",
		"random":               strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"g_tk":                 sess.GTK2(),
	}

	raw, err := c.get(ctx, msgCommentsURL, params)
	if err != nil {
		return nil, fmt.Errorf("get message comments: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseGeneralComments(raw), nil
}

// ----- 访客增强 -----

// AppID 常量：不同内容类型的访客查询
const (
	AppIDMessage = 311 // 说说
	AppIDBlog    = 2   // 日志
)

// GetItemVisitors 获取单条内容（说说/日志）的浏览记录
//
// appID:    内容类型（AppIDMessage=311 说说, AppIDBlog=2 日志）
// targetID: 内容 ID（如 tid）
// pos:      起始位置
// num:      获取数量
func (c *Client) GetItemVisitors(ctx context.Context, targetUIN int64, appID int, targetID string, pos, num int) (*VisitorSummary, error) {
	if num == 0 {
		num = 20
	}
	sess := c.session
	params := map[string]string{
		"uin":        strconv.FormatInt(targetUIN, 10),
		"appid":      strconv.Itoa(appID),
		"param":      targetID,
		"beginNum":   strconv.Itoa(pos + 1), // 1-based
		"num":        strconv.Itoa(num),
		"needFriend": "1",
		"g_tk":       sess.GTK2(),
	}

	raw, err := c.get(ctx, visitorSingleURL, params)
	if err != nil {
		return nil, fmt.Errorf("get item visitors: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseVisitors(raw), nil
}

// GetSimpleVisitors 获取简要访客列表（相册等场景）
func (c *Client) GetSimpleVisitors(ctx context.Context) (*VisitorSummary, error) {
	sess := c.session
	params := map[string]string{
		"uin":     sess.QQ(),
		"mask":    "7",
		"g_tk":    sess.GTK2(),
		"page":    "1",
		"fupdate": "1",
	}

	raw, err := c.get(ctx, visitorSimpleURL, params)
	if err != nil {
		return nil, fmt.Errorf("get simple visitors: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseVisitors(raw), nil
}

// ----- 说说 unikey 便捷点赞 -----

// GetPostLikeCount 获取说说点赞数（便捷方法）
func (c *Client) GetPostLikeCount(ctx context.Context, post *Post) (int, error) {
	unikey := MakeLikeUnikey(post.UIN, post.TID)
	return c.GetLikeCount(ctx, unikey)
}

// GetPostLikers 获取说说点赞人列表（便捷方法）
func (c *Client) GetPostLikers(ctx context.Context, post *Post) (*LikeInfo, error) {
	unikey := MakeLikeUnikey(post.UIN, post.TID)
	return c.GetLikeList(ctx, unikey, 0)
}

// ----- 说说评论全量获取 -----

// GetAllMessageComments 获取说说的所有评论（自动翻页）
//
// targetUIN: 说说所有者 QQ 号
// tid:       说说 ID
func (c *Client) GetAllMessageComments(ctx context.Context, targetUIN int64, tid string) ([]Comment, error) {
	var all []Comment
	pos := 0
	pageSize := 20
	for {
		comments, err := c.GetMessageComments(ctx, targetUIN, tid, pos, pageSize)
		if err != nil {
			if len(all) > 0 && strings.Contains(err.Error(), "parse") {
				break // 解析失败但已有数据，返回已获取的
			}
			return all, err
		}
		if len(comments) == 0 {
			break
		}
		all = append(all, comments...)
		pos += pageSize
	}
	return all, nil
}

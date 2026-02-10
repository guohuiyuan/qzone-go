package qzone

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var (
	// 匹配 JSONP callback
	jsonpRe = regexp.MustCompile(`(?is)callback\s*\(\s*([^{]*(\{.*\})[^)]*)\s*\)`)
	// 匹配 JS 对象中未加引号的键名，如: {code:0, message:"ok"}
	// 匹配 { 或 , 后紧跟的 标识符:
	unquotedKeyRe = regexp.MustCompile(`([{,])\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*:`)
)

// parseJSONP 解析 QQ 空间的 JSONP / JSON / 非标准 JSON 响应
func parseJSONP(text string) (map[string]any, error) {
	var jsonStr string

	if m := jsonpRe.FindStringSubmatch(text); len(m) >= 3 {
		jsonStr = m[2]
	} else {
		// 尝试提取最外层 {}
		start := strings.Index(text, "{")
		end := strings.LastIndex(text, "}")
		if start >= 0 && end > start {
			jsonStr = text[start : end+1]
		} else {
			return nil, fmt.Errorf("%w: no JSON found in response", ErrParseFailed)
		}
	}

	// QQ 空间有时会返回 undefined
	jsonStr = strings.ReplaceAll(jsonStr, "undefined", "null")
	jsonStr = strings.TrimSpace(jsonStr)

	// 先尝试标准 JSON 解析
	if result, err := decodeJSON(jsonStr); err == nil {
		return result, nil
	}

	// 标准解析失败，尝试修复 JS 风格的未引用键: {code:0} -> {"code":0}
	fixed := fixUnquotedKeys(jsonStr)
	if result, err := decodeJSON(fixed); err == nil {
		return result, nil
	}

	// 返回错误时附带响应片段方便调试
	snippet := jsonStr
	if len(snippet) > 300 {
		snippet = snippet[:300] + "..."
	}
	return nil, fmt.Errorf("%w: failed to parse response: %s", ErrParseFailed, snippet)
}

// decodeJSON 标准 JSON 解析
func decodeJSON(s string) (map[string]any, error) {
	var result map[string]any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// fixUnquotedKeys 将 JS 对象中未加引号的键加上引号
// 如: {code:0, message:"ok"} -> {"code":0, "message":"ok"}
func fixUnquotedKeys(s string) string {
	// 用全局替换处理顶层键名（不处理字符串值内部的内容，但对 QQ 空间响应足够）
	return unquotedKeyRe.ReplaceAllString(s, `$1"$2":`)
}

// parseUploadResult 从上传图片响应中提取 picBo 和 richVal
func parseUploadResult(data map[string]any) (picBo, richVal string, err error) {
	dataMap, ok := data["data"].(map[string]any)
	if !ok {
		return "", "", fmt.Errorf("upload result missing 'data' field")
	}

	urlStr := toStr(dataMap["url"])
	parts := strings.SplitN(urlStr, "&bo=", 2)
	if len(parts) < 2 {
		return "", "", fmt.Errorf("upload result url missing 'bo' param")
	}
	picBo = parts[1]

	albumid := toStr(dataMap["albumid"])
	lloc := toStr(dataMap["lloc"])
	sloc := toStr(dataMap["sloc"])
	typ := toInt(dataMap["type"])
	height := toInt(dataMap["height"])
	width := toInt(dataMap["width"])

	richVal = fmt.Sprintf(",%s,%s,%s,%d,%d,%d,,%d,%d",
		albumid, lloc, sloc, typ, height, width, height, width)
	return picBo, richVal, nil
}

// parseFeeds 从 emotion_cgi_msglist_v6 响应解析说说列表
func parseFeeds(msglist []any) []Post {
	posts := make([]Post, 0, len(msglist))
	for _, item := range msglist {
		msg, ok := item.(map[string]any)
		if !ok {
			continue
		}

		// 提取图片 URL
		var images []string
		if pics, ok := msg["pic"].([]any); ok {
			for _, p := range pics {
				pic, ok := p.(map[string]any)
				if !ok {
					continue
				}
				for _, key := range []string{"url2", "url3", "url1", "smallurl"} {
					if u := toStr(pic[key]); u != "" {
						images = append(images, u)
						break
					}
				}
			}
		}

		// 视频封面也算图片
		var videos []string
		if vids, ok := msg["video"].([]any); ok {
			for _, v := range vids {
				vid, ok := v.(map[string]any)
				if !ok {
					continue
				}
				if cover := toStr(vid["url1"]); cover == "" {
					if cover = toStr(vid["pic_url"]); cover != "" {
						images = append(images, cover)
					}
				} else {
					images = append(images, cover)
				}
				if u := toStr(vid["url3"]); u != "" {
					videos = append(videos, u)
				}
			}
		}

		// 转发内容
		var rtCon string
		if rt, ok := msg["rt_con"].(map[string]any); ok {
			rtCon = toStr(rt["content"])
		}

		// 评论
		comments := parseCommentList(msg)

		post := Post{
			TID:        toStr(msg["tid"]),
			UIN:        int64(toInt(msg["uin"])),
			Name:       toStr(msg["name"]),
			Content:    strings.TrimSpace(toStr(msg["content"])),
			Images:     images,
			Videos:     videos,
			RTContent:  rtCon,
			Comments:   comments,
			CreateTime: int64(toInt(msg["created_time"])),
			SourceName: toStr(msg["source_name"]),
		}
		posts = append(posts, post)
	}
	return posts
}

// parseCommentList 解析评论列表
func parseCommentList(msg map[string]any) []Comment {
	commentList, ok := msg["commentlist"].([]any)
	if !ok {
		return nil
	}
	var comments []Comment
	for _, c := range commentList {
		cm, ok := c.(map[string]any)
		if !ok {
			continue
		}
		mainTID := int64(toInt(cm["tid"]))
		main := Comment{
			TID:           mainTID,
			UIN:           int64(toInt(cm["uin"])),
			Nickname:      toStr(cm["name"]),
			Content:       toStr(cm["content"]),
			CreateTime:    int64(toInt(cm["create_time"])),
			CreateTimeStr: toStr(cm["createTime2"]),
			SourceName:    toStr(cm["source_name"]),
			SourceURL:     toStr(cm["source_url"]),
		}
		comments = append(comments, main)

		// 楼中楼
		if subs, ok := cm["list_3"].([]any); ok {
			for _, s := range subs {
				sub, ok := s.(map[string]any)
				if !ok {
					continue
				}
				parentTID := mainTID
				reply := Comment{
					TID:           int64(toInt(sub["tid"])),
					UIN:           int64(toInt(sub["uin"])),
					Nickname:      toStr(sub["name"]),
					Content:       toStr(sub["content"]),
					CreateTime:    int64(toInt(sub["create_time"])),
					CreateTimeStr: toStr(sub["createTime2"]),
					ParentTID:     &parentTID,
					SourceName:    toStr(sub["source_name"]),
					SourceURL:     toStr(sub["source_url"]),
				}
				comments = append(comments, reply)
			}
		}
	}
	return comments
}

// parseGeneralComments 解析通用评论列表（日志/相册/分享等）
// 尝试多种字段名: commentlist, comments, data.commentList
func parseGeneralComments(raw map[string]any) []Comment {
	// 尝试顶层 commentlist
	if list, ok := raw["commentlist"].([]any); ok {
		return parseCommentItems(list)
	}
	// 尝试顶层 comments
	if list, ok := raw["comments"].([]any); ok {
		return parseCommentItems(list)
	}
	// 尝试 data.commentList
	if data, ok := raw["data"].(map[string]any); ok {
		if list, ok := data["commentList"].([]any); ok {
			return parseCommentItems(list)
		}
		if list, ok := data["commentlist"].([]any); ok {
			return parseCommentItems(list)
		}
		if list, ok := data["comments"].([]any); ok {
			return parseCommentItems(list)
		}
	}
	return nil
}

// parseCommentItems 从 []any 解析评论列表
func parseCommentItems(items []any) []Comment {
	var comments []Comment
	for _, c := range items {
		cm, ok := c.(map[string]any)
		if !ok {
			continue
		}
		mainTID := int64(toInt(cm["tid"]))
		main := Comment{
			TID:           mainTID,
			UIN:           int64(toInt(cm["uin"])),
			Nickname:      toStr(cm["name"]),
			Content:       toStr(cm["content"]),
			CreateTime:    int64(toInt(cm["create_time"])),
			CreateTimeStr: toStr(cm["createTime2"]),
			SourceName:    toStr(cm["source_name"]),
			SourceURL:     toStr(cm["source_url"]),
		}
		// 备选名称
		if main.Nickname == "" {
			main.Nickname = toStr(cm["nickname"])
		}
		if main.CreateTime == 0 {
			main.CreateTime = int64(toInt(cm["createTime"]))
		}
		comments = append(comments, main)

		// 楼中楼
		replies, _ := cm["list_3"].([]any)
		if replies == nil {
			replies, _ = cm["replies"].([]any)
		}
		for _, s := range replies {
			sub, ok := s.(map[string]any)
			if !ok {
				continue
			}
			parentTID := mainTID
			reply := Comment{
				TID:           int64(toInt(sub["tid"])),
				UIN:           int64(toInt(sub["uin"])),
				Nickname:      toStr(sub["name"]),
				Content:       toStr(sub["content"]),
				CreateTime:    int64(toInt(sub["create_time"])),
				CreateTimeStr: toStr(sub["createTime2"]),
				ParentTID:     &parentTID,
				SourceName:    toStr(sub["source_name"]),
				SourceURL:     toStr(sub["source_url"]),
			}
			if reply.Nickname == "" {
				reply.Nickname = toStr(sub["nickname"])
			}
			comments = append(comments, reply)
		}
	}
	return comments
}

// parseVisitors 解析访客数据
func parseVisitors(raw map[string]any) *VisitorSummary {
	dataMap, ok := raw["data"].(map[string]any)
	if !ok {
		return &VisitorSummary{}
	}

	summary := &VisitorSummary{
		TodayCount: toInt(dataMap["todaycount"]),
		TotalCount: toInt(dataMap["totalcount"]),
	}

	items, ok := dataMap["items"].([]any)
	if !ok {
		return summary
	}

	for _, item := range items {
		v, ok := item.(map[string]any)
		if !ok {
			continue
		}
		isHidden := false
		if h, ok := v["is_hide_visit"].(bool); ok {
			isHidden = h
		}
		visitor := Visitor{
			UIN:      int64(toInt(v["uin"])),
			Name:     toStr(v["name"]),
			Time:     int64(toInt(v["time"])),
			Source:   toInt(v["src"]),
			IsHidden: isHidden,
			YellowLV: toInt(v["yellow"]),
		}
		summary.Items = append(summary.Items, visitor)
	}
	return summary
}

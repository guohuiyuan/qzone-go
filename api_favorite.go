package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// ──────────────────────────────────────────
// 收藏 API
// ──────────────────────────────────────────

// GetFavoritesOption 获取收藏列表的选项
type GetFavoritesOption struct {
	Pos int // 起始位置（默认 0）
	Num int // 获取数量（默认 20）
}

func (o *GetFavoritesOption) defaults() {
	if o.Num == 0 {
		o.Num = 20
	}
}

// GetFavorites 获取收藏列表
func (c *Client) GetFavorites(ctx context.Context, opt *GetFavoritesOption) (*FavoriteList, error) {
	if opt == nil {
		opt = &GetFavoritesOption{}
	}
	opt.defaults()

	sess := c.session
	t := strconv.FormatFloat(rand.Float64(), 'f', 9, 64)
	params := map[string]string{
		"g_tk":        sess.GTK2(),
		"callback":    "shine0_Callback",
		"t":           t,
		"uin":         sess.QQ(),
		"ra":          "0.1",
		"start":       strconv.Itoa(opt.Pos),
		"num":         strconv.Itoa(opt.Num),
		"inCharset":   "utf-8",
		"outCharset":  "utf-8",
		"refer":       "qzone",
		"source":      "qzone",
		"callbackFun": "shine0",
		"_":           strconv.FormatInt(time.Now().UnixMilli(), 10),
	}

	raw, err := c.get(ctx, favoriteListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get favorites: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &FavoriteList{
		Total: toInt(raw["total"]),
	}

	items, _ := raw["data"].([]any)
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		f := Favorite{
			ID:         int64(toInt(m["id"])),
			Type:       toInt(m["type"]),
			Title:      toStr(m["title"]),
			Abstract:   toStr(m["abstract"]),
			URL:        toStr(m["url"]),
			CreateTime: int64(toInt(m["createTime"])),
			OwnerUIN:   int64(toInt(m["owner_uin"])),
			OwnerName:  toStr(m["owner_name"]),
		}
		// 提取配图
		if pics, ok := m["images"].([]any); ok {
			for _, p := range pics {
				if u := toStr(p); u != "" {
					f.Images = append(f.Images, u)
				}
			}
		}
		result.Items = append(result.Items, f)
	}
	return result, nil
}

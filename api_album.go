package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// ──────────────────────────────────────────
// 相册 & 相片 API
// ──────────────────────────────────────────

// GetAlbumsOption 获取相册列表的选项
type GetAlbumsOption struct {
	Pos int // 起始位置（默认 0）
	Num int // 获取数量（默认 100）
}

func (o *GetAlbumsOption) defaults() {
	if o.Num == 0 {
		o.Num = 100
	}
}

// GetAlbums 获取相册列表
//
// targetUIN: 目标 QQ 号
func (c *Client) GetAlbums(ctx context.Context, targetUIN int64, opt *GetAlbumsOption) (*AlbumList, error) {
	if opt == nil {
		opt = &GetAlbumsOption{}
	}
	opt.defaults()

	sess := c.session
	t := strconv.FormatFloat(rand.Float64(), 'f', 9, 64)
	params := map[string]string{
		"g_tk":         sess.GTK2(),
		"t":            t,
		"hostUin":      strconv.FormatInt(targetUIN, 10),
		"uin":          sess.QQ(),
		"appid":        "4",
		"inCharset":    "utf-8",
		"outCharset":   "utf-8",
		"source":       "qzone",
		"plat":         "qzone",
		"format":       "jsonp",
		"notice":       "0",
		"filter":       "1",
		"handset":      "4",
		"needUserInfo": "1",
		"mode":         "2",
		"sortOrder":    "2",
		"pageStart":    strconv.Itoa(opt.Pos),
		"pageNum":      strconv.Itoa(opt.Num),
		"callback":     "shine0_Callback",
		"_":            strconv.FormatInt(time.Now().UnixMilli(), 10),
	}

	raw, err := c.get(ctx, albumListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get albums: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &AlbumList{
		Total: toInt(raw["albumsInUser"]),
	}

	if albums, ok := raw["albumListModeSort"].([]any); ok {
		for _, item := range albums {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			a := Album{
				ID:             toStr(m["id"]),
				Name:           toStr(m["name"]),
				Desc:           toStr(m["desc"]),
				CreateTime:     int64(toInt(m["createtime"])),
				ModifyTime:     int64(toInt(m["modifytime"])),
				LastUploadTime: int64(toInt(m["lastuploadtime"])),
				PhotoCount:     toInt(m["total"]),
				CoverURL:       toStr(m["url"]),
				PreCoverURL:    toStr(m["pre"]),
				ClassID:        toInt(m["classid"]),
				ViewType:       toInt(m["priv"]),
				CommentNum:     toInt(m["comment"]),
			}
			result.Items = append(result.Items, a)
		}
	}
	// 备选字段名
	if len(result.Items) == 0 {
		if albums, ok := raw["albumList"].([]any); ok {
			for _, item := range albums {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				a := Album{
					ID:         toStr(m["id"]),
					Name:       toStr(m["name"]),
					Desc:       toStr(m["desc"]),
					CreateTime: int64(toInt(m["createtime"])),
					PhotoCount: toInt(m["total"]),
					CoverURL:   toStr(m["url"]),
				}
				result.Items = append(result.Items, a)
			}
		}
	}
	return result, nil
}

// GetPhotosOption 获取相片列表的选项
type GetPhotosOption struct {
	Pos int // 起始位置（默认 0）
	Num int // 获取数量（默认 500）
}

func (o *GetPhotosOption) defaults() {
	if o.Num == 0 {
		o.Num = 500
	}
}

// GetPhotos 获取相册中的相片列表
//
// targetUIN: 相册所有者 QQ 号
// albumID:   相册 ID
func (c *Client) GetPhotos(ctx context.Context, targetUIN int64, albumID string, opt *GetPhotosOption) (*PhotoList, error) {
	if opt == nil {
		opt = &GetPhotosOption{}
	}
	opt.defaults()

	sess := c.session
	t := strconv.FormatFloat(rand.Float64(), 'f', 9, 64)
	params := map[string]string{
		"g_tk":         sess.GTK2(),
		"callback":     "shine0_Callback",
		"t":            t,
		"mode":         "0",
		"hostUin":      strconv.FormatInt(targetUIN, 10),
		"topicId":      albumID,
		"noTopic":      "0",
		"uin":          sess.QQ(),
		"pageStart":    strconv.Itoa(opt.Pos),
		"pageNum":      strconv.Itoa(opt.Num),
		"skipCmtCount": "0",
		"singleurl":    "1",
		"batchId":      "",
		"notice":       "0",
		"appid":        "4",
		"inCharset":    "utf-8",
		"outCharset":   "utf-8",
		"source":       "qzone",
		"plat":         "qzone",
		"outstyle":     "json",
		"format":       "jsonp",
		"json_esc":     "1",
		"callbackFun":  "shine0",
		"_":            strconv.FormatInt(time.Now().UnixMilli(), 10),
	}

	raw, err := c.get(ctx, photoListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get photos: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &PhotoList{
		Total: toInt(raw["totalInAlbum"]),
	}

	if photos, ok := raw["photoList"].([]any); ok {
		for _, item := range photos {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			photo := Photo{
				Lloc:         toStr(m["lloc"]),
				Sloc:         toStr(m["sloc"]),
				Name:         toStr(m["name"]),
				Desc:         toStr(m["desc"]),
				AlbumID:      albumID,
				URL:          toStr(m["url"]),
				OriginURL:    toStr(m["origin_url"]),
				RawURL:       toStr(m["raw"]),
				Width:        toInt(m["width"]),
				Height:       toInt(m["height"]),
				PhotoType:    toInt(m["phototype"]),
				UploadTime:   int64(toInt(m["uploadtime"])),
				ShootTime:    int64(toInt(m["shootTime"])),
				RawShootTime: int64(toInt(m["rawshoottime"])),
				CommentNum:   toInt(m["forum"]),
				Forum:        toInt(m["forum"]),
			}
			result.Items = append(result.Items, photo)
		}
	}
	return result, nil
}

// GetPhotoComments 获取相册/相片评论
//
// targetUIN: 所有者 QQ 号
// topicID:   "albumID" 或 "albumID_picKey"
// pos:       起始位置
// num:       获取数量
func (c *Client) GetPhotoComments(ctx context.Context, targetUIN int64, topicID string, pos, num int) ([]Comment, error) {
	if num == 0 {
		num = 20
	}
	sess := c.session
	params := map[string]string{
		"need_private_comment": "1",
		"uin":                  sess.QQ(),
		"hostUin":              strconv.FormatInt(targetUIN, 10),
		"start":                strconv.Itoa(pos),
		"num":                  strconv.Itoa(num),
		"order":                "1",
		"topicId":              topicID,
		"format":               "jsonp",
		"inCharset":            "utf-8",
		"outCharset":           "utf-8",
		"plat":                 "qzone",
		"source":               "qzone",
		"random":               strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"g_tk":                 sess.GTK2(),
	}

	raw, err := c.get(ctx, photoCommentsURL, params)
	if err != nil {
		return nil, fmt.Errorf("get photo comments: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	return parseGeneralComments(raw), nil
}

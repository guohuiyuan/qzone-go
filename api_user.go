package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// ──────────────────────────────────────────
// 用户信息 API
// ──────────────────────────────────────────

// GetUserInfo 获取用户详细信息
func (c *Client) GetUserInfo(ctx context.Context, targetUIN int64) (*UserInfo, error) {
	sess := c.session
	params := map[string]string{
		"uin":     strconv.FormatInt(targetUIN, 10),
		"vuin":    sess.QQ(),
		"fupdate": "1",
		"rd":      strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"g_tk":    sess.GTK2(),
	}

	raw, err := c.get(ctx, userInfoURL, params)
	if err != nil {
		return nil, fmt.Errorf("get user info: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	// 数据可能在顶层或嵌套在 data 字段中
	data := raw
	if d, ok := raw["data"].(map[string]any); ok {
		data = d
	}

	gender := toInt(data["gender"])
	genderStr := "未知"
	switch gender {
	case 1:
		genderStr = "男"
	case 2:
		genderStr = "女"
	}

	info := &UserInfo{
		UIN:       int64(toInt(data["uin"])),
		Nickname:  toStr(data["nickname"]),
		Gender:    gender,
		GenderStr: genderStr,
		Birthyear: toInt(data["birthyear"]),
		Birthday:  toStr(data["birthday"]),
		Province:  toStr(data["province"]),
		City:      toStr(data["city"]),
		Company:   toStr(data["company"]),
		Email:     toStr(data["email"]),
		Desc:      toStr(data["desc"]),
		Spacename: toStr(data["spacename"]),
		AvatarURL: toStr(data["avatar"]),
	}
	// UIN 如果响应没有，用入参
	if info.UIN == 0 {
		info.UIN = targetUIN
	}
	return info, nil
}

// GetMyInfo 获取当前登录用户的信息
func (c *Client) GetMyInfo(ctx context.Context) (*UserInfo, error) {
	return c.GetUserInfo(ctx, c.UIN())
}

// GetUserOverview 获取空间概览信息（可用于判断权限）
func (c *Client) GetUserOverview(ctx context.Context, targetUIN int64) (*ApiResponse, error) {
	sess := c.session
	params := map[string]string{
		"uin":   strconv.FormatInt(targetUIN, 10),
		"param": "16",
		"g_tk":  sess.GTK2(),
	}

	raw, err := c.get(ctx, userOverviewURL, params)
	if err != nil {
		return nil, fmt.Errorf("get user overview: %w", err)
	}
	return NewApiResponse(raw), nil
}

// GetUserCard 获取用户名片（含好友关系、亲密度等）
func (c *Client) GetUserCard(ctx context.Context, targetUIN int64) (*UserCard, error) {
	sess := c.session
	params := map[string]string{
		"uin":     strconv.FormatInt(targetUIN, 10),
		"fupdate": "1",
		"rd":      strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"g_tk":    sess.GTK2(),
	}

	raw, err := c.get(ctx, userCardURL, params)
	if err != nil {
		return nil, fmt.Errorf("get user card: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	card := &UserCard{
		UIN:           int64(toInt(raw["uin"])),
		Nickname:      toStr(raw["nickname"]),
		Remark:        toStr(raw["remark"]),
		SmartRemark:   toStr(raw["smart_remark"]),
		Gender:        toInt(raw["gender"]),
		IsFriend:      toInt(raw["is_friend"]),
		IsSpecialCare: toInt(raw["specialflag"]) == 1,
		Intimacy:      toInt(raw["intimacy_score"]),
		CommonFriends: toInt(raw["common_friend_num"]),
		IsQzone:       toInt(raw["is_qzone"]) == 1,
		City:          toStr(raw["city"]),
	}

	// UIN 如果 raw 中没有，使用入参
	if card.UIN == 0 {
		card.UIN = targetUIN
	}
	return card, nil
}

// GetAvatarURL 获取指定 QQ 的头像地址
func GetAvatarURL(uin int64, size int) string {
	if size == 0 {
		size = 100
	}
	host := uin%4 + 1
	if host == 0 {
		host = 1
	}
	return fmt.Sprintf("https://qlogo%d.store.qq.com/qzone/%d/%d/%d",
		host, uin, uin, size)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

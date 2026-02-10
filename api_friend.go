package qzone

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
)

// ──────────────────────────────────────────
// 好友 API
// ──────────────────────────────────────────

// GetFriends 获取 QQ 好友列表
func (c *Client) GetFriends(ctx context.Context) (*FriendList, error) {
	sess := c.session
	params := map[string]string{
		"uin":            sess.QQ(),
		"follow_flag":    "0",
		"groupface_flag": "0",
		"fupdate":        "1",
		"g_tk":           sess.GTK2(),
	}

	raw, err := c.get(ctx, friendsListURL, params)
	if err != nil {
		return nil, fmt.Errorf("get friends: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &FriendList{}

	// 解析分组名称
	if gpnames, ok := raw["gpnames"].([]any); ok {
		for _, g := range gpnames {
			if gm, ok := g.(map[string]any); ok {
				result.GPNames = append(result.GPNames, toStr(gm["gpname"]))
			}
		}
	}

	// 解析好友列表
	if items, ok := raw["items"].([]any); ok {
		for _, item := range items {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			f := Friend{
				UIN:     int64(toInt(m["uin"])),
				Name:    toStr(m["name"]),
				Remark:  toStr(m["remark"]),
				GroupID: toInt(m["groupid"]),
				Online:  toInt(m["online"]),
				Yellow:  toInt(m["yellow"]),
			}
			result.Items = append(result.Items, f)
		}
		result.Total = len(result.Items)
	}
	return result, nil
}

// GetFriendship 获取与好友的关系信息（添加时间等）
//
// targetUIN: 对方 QQ 号
func (c *Client) GetFriendship(ctx context.Context, targetUIN int64) (*Friendship, error) {
	sess := c.session
	params := map[string]string{
		"activeuin":  sess.QQ(),
		"passiveuin": strconv.FormatInt(targetUIN, 10),
		"situation":  "1",
		"isCalendar": "1",
		"g_tk":       sess.GTK2(),
	}

	raw, err := c.get(ctx, friendshipInfoURL, params)
	if err != nil {
		return nil, fmt.Errorf("get friendship: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	result := &Friendship{}
	if data, ok := raw["data"].(map[string]any); ok {
		result.AddTime = int64(toInt(data["addFriendTime"]))
		result.CommonGroup = toInt(data["common_group_num"])
	}
	return result, nil
}

// GetSpecialCare 获取特别关心列表（及被关心个数）
func (c *Client) GetSpecialCare(ctx context.Context) ([]Friend, error) {
	sess := c.session
	params := map[string]string{
		"uin":     sess.QQ(),
		"do":      "3",
		"fupdate": "1",
		"rd":      strconv.FormatFloat(rand.Float64(), 'f', -1, 64),
		"g_tk":    sess.GTK2(),
	}

	raw, err := c.get(ctx, specialCareURL, params)
	if err != nil {
		return nil, fmt.Errorf("get special care: %w", err)
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		return nil, &APIError{Code: resp.Code, Message: resp.Message, Raw: raw}
	}

	var friends []Friend
	if items, ok := raw["items"].([]any); ok {
		for _, item := range items {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			friends = append(friends, Friend{
				UIN:  int64(toInt(m["uin"])),
				Name: toStr(m["name"]),
			})
		}
	}
	return friends, nil
}

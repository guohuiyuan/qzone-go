package qzone

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// Session 管理 QQ 空间的登录会话凭据
type Session struct {
	mu     sync.RWMutex
	uin    int64  // QQ 号
	skey   string // skey
	pSkey  string // p_skey
	cookie string // 原始 cookie 字符串
	gtk    string // 基于 skey 计算
	gtk2   string // 基于 p_skey 计算
}

// NewSession 从 cookie 字符串初始化 Session
func NewSession(cookie string) (*Session, error) {
	s := &Session{}
	if err := s.Update(cookie); err != nil {
		return nil, err
	}
	return s, nil
}

// Update 使用新 cookie 更新 Session
func (s *Session) Update(cookie string) error {
	cookie = strings.ReplaceAll(cookie, " ", "")
	var uin, skey, pSkey string
	for _, part := range strings.Split(cookie, ";") {
		if part == "" {
			continue
		}
		name, val, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch name {
		case "uin":
			uin = val
		case "skey":
			skey = val
		case "p_skey":
			pSkey = val
		}
	}

	if uin == "" || pSkey == "" {
		return ErrInvalidCookie
	}

	// uin 格式: o1234567
	qq := strings.TrimPrefix(uin, "o")
	var qqi int64
	_, _ = fmt.Sscanf(qq, "%d", &qqi)
	if qqi == 0 {
		return ErrInvalidCookie
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.uin = qqi
	s.skey = skey
	s.pSkey = pSkey
	s.cookie = cookie
	s.gtk = computeGTK(skey, 5381)
	s.gtk2 = computeGTK(pSkey, 5381)
	return nil
}

// UIN 返回 QQ 号
func (s *Session) UIN() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.uin
}

// QQ 返回 QQ 号字符串
func (s *Session) QQ() string {
	return fmt.Sprintf("%d", s.UIN())
}

// GTK2 返回 g_tk (基于 p_skey)
func (s *Session) GTK2() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.gtk2
}

// Cookie 返回完整 cookie 字符串
func (s *Session) Cookie() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cookie
}

// Cookies 返回 cookie map（用于 HTTP 请求）
func (s *Session) Cookies() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]string{
		"uin":    fmt.Sprintf("o%d", s.uin),
		"skey":   s.skey,
		"p_skey": s.pSkey,
	}
}

// Headers 返回默认请求头
func (s *Session) Headers() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]string{
		"User-Agent": userAgent,
		"Referer":    fmt.Sprintf("%s/%d", baseURL, s.uin),
		"Origin":     baseURL,
	}
}

// Valid 判断 Session 是否有效
func (s *Session) Valid() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.uin > 0 && s.pSkey != ""
}

// now 返回当前时间戳（秒）
func (s *Session) now() int64 {
	return time.Now().Unix()
}

// computeGTK 计算 g_tk 值
func computeGTK(key string, hash int) string {
	for _, ch := range key {
		hash += (hash << 5) + int(ch)
	}
	return fmt.Sprintf("%d", hash&0x7FFFFFFF)
}

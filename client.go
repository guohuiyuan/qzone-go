package qzone

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client 是 qzone-go 的核心入口，包含所有 QQ 空间 API 操作
type Client struct {
	session          *Session
	httpClient       *http.Client
	maxRetry         int
	logger           Logger
	onSessionExpired func() (string, error)
}

// NewClient 使用 cookie 创建客户端
//
//	client, err := qzone.NewClient("uin=o123456;skey=xxx;p_skey=xxx",
//	    qzone.WithTimeout(30*time.Second),
//	    qzone.WithLogger(myLogger),
//	)
func NewClient(cookie string, opts ...Option) (*Client, error) {
	sess, err := NewSession(cookie)
	if err != nil {
		return nil, err
	}

	c := &Client{
		session: sess,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		maxRetry: 2,
		logger:   nopLogger{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// NewClientFromSession 从已有 Session 创建客户端（高级用法）
func NewClientFromSession(sess *Session, opts ...Option) *Client {
	c := &Client{
		session: sess,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		maxRetry: 2,
		logger:   nopLogger{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Session 返回底层 Session 以便高级操作
func (c *Client) Session() *Session {
	return c.session
}

// UpdateCookie 动态更新 cookie（登录刷新后使用）
func (c *Client) UpdateCookie(cookie string) error {
	return c.session.Update(cookie)
}

// UIN 返回当前登录的 QQ 号
func (c *Client) UIN() int64 {
	return c.session.UIN()
}

// ──────────────────────────────────────────
// 内部 HTTP 请求方法
// ──────────────────────────────────────────

// doRequest 执行 HTTP 请求并解析响应
func (c *Client) doRequest(ctx context.Context, method, rawURL string, params, data map[string]string, headers map[string]string, retry int) (map[string]any, error) {
	// 构建 URL 参数
	if len(params) > 0 {
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, err
		}
		q := u.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
		rawURL = u.String()
	}

	// 构建请求体
	var body io.Reader
	if len(data) > 0 {
		form := url.Values{}
		for k, v := range data {
			form.Set(k, v)
		}
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}

	// 默认 headers
	defaultHeaders := c.session.Headers()
	for k, v := range defaultHeaders {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	// 自定义 headers
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// Cookie
	req.Header.Set("Cookie", c.session.Cookie())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	text, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	parsed, err := parseJSONP(string(text))
	if err != nil {
		return nil, err
	}

	// 检测登录过期
	code := toInt(parsed["code"])
	if resp.StatusCode == 401 || resp.StatusCode == 403 || code == -3000 {
		if retry >= c.maxRetry {
			return nil, ErrLoginExpired
		}
		c.logger.Warn("登录失效，尝试刷新 session", "retry", retry+1)

		if c.onSessionExpired != nil {
			newCookie, err := c.onSessionExpired()
			if err != nil {
				return nil, fmt.Errorf("session refresh failed: %w", err)
			}
			if err = c.session.Update(newCookie); err != nil {
				return nil, err
			}
		} else {
			return nil, ErrLoginExpired
		}
		return c.doRequest(ctx, method, rawURL, nil, data, headers, retry+1)
	}

	return parsed, nil
}

// get 发起 GET 请求
func (c *Client) get(ctx context.Context, url string, params map[string]string) (map[string]any, error) {
	return c.doRequest(ctx, http.MethodGet, url, params, nil, nil, 0)
}

// post 发起 POST 请求
func (c *Client) post(ctx context.Context, url string, params, data map[string]string) (map[string]any, error) {
	return c.doRequest(ctx, http.MethodPost, url, params, data, nil, 0)
}

// postWithHeaders 发起带自定义 headers 的 POST 请求
func (c *Client) postWithHeaders(ctx context.Context, url string, params, data, headers map[string]string) (map[string]any, error) {
	return c.doRequest(ctx, http.MethodPost, url, params, data, headers, 0)
}

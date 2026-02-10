package qzone

import (
	"net/http"
	"time"
)

const (
	baseURL   = "https://user.qzone.qq.com"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36"
)

// Option 客户端配置选项
type Option func(*Client)

// WithHTTPClient 自定义底层 HTTP 客户端
func WithHTTPClient(c *http.Client) Option {
	return func(client *Client) {
		client.httpClient = c
	}
}

// WithTimeout 设置请求超时时间
func WithTimeout(d time.Duration) Option {
	return func(client *Client) {
		client.httpClient.Timeout = d
	}
}

// WithMaxRetry 设置登录过期后的最大重试次数
func WithMaxRetry(n int) Option {
	return func(client *Client) {
		client.maxRetry = n
	}
}

// WithLogger 设置日志接口
func WithLogger(l Logger) Option {
	return func(client *Client) {
		client.logger = l
	}
}

// WithOnSessionExpired 设置会话过期回调
// 当检测到登录失效时触发，用户可在此回调中实现自动重新获取 cookie 的逻辑
func WithOnSessionExpired(fn func() (newCookie string, err error)) Option {
	return func(client *Client) {
		client.onSessionExpired = fn
	}
}

// Logger 日志接口，方便用户接入自己的日志系统
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

// nopLogger 空日志实现
type nopLogger struct{}

func (nopLogger) Debug(_ string, _ ...any) {}
func (nopLogger) Info(_ string, _ ...any)  {}
func (nopLogger) Warn(_ string, _ ...any)  {}
func (nopLogger) Error(_ string, _ ...any) {}

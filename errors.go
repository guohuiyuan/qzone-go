package qzone

import "fmt"

// Error 是 qzone 库的基础错误类型
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("qzone: code=%d, message=%s", e.Code, e.Message)
}

// 预定义错误
var (
	ErrLoginExpired    = &Error{Code: -3000, Message: "登录已过期"}
	ErrUploadFailed    = &Error{Code: -1, Message: "图片上传失败"}
	ErrParseFailed     = &Error{Code: -2, Message: "响应解析失败"}
	ErrInvalidCookie   = &Error{Code: -3, Message: "Cookie 无效或缺少必要字段"}
	ErrQRCodeExpired   = &Error{Code: -4, Message: "二维码已过期"}
	ErrRetryExhausted  = &Error{Code: -5, Message: "重试次数用尽"}
	ErrSessionNotReady = &Error{Code: -6, Message: "会话未就绪，请先登录"}
)

// IsLoginExpired 判断是否为登录过期错误
func IsLoginExpired(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == ErrLoginExpired.Code
	}
	return false
}

// APIError 表示 QQ 空间接口返回的业务错误
type APIError struct {
	Code    int
	Message string
	Raw     map[string]any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("qzone api: code=%d, message=%s", e.Code, e.Message)
}

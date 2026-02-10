package qzone

import (
	"encoding/json"
	"fmt"
)

// ApiResponse 统一 API 响应封装
type ApiResponse struct {
	OK      bool           `json:"ok"`
	Code    int            `json:"code"`
	Message string         `json:"message,omitempty"`
	Data    map[string]any `json:"data,omitempty"`
	Raw     map[string]any `json:"raw,omitempty"`
}

// responseOption 解析选项
type responseOption struct {
	codeKey     string
	msgKeys     []string
	dataKey     string
	successCode int
}

var defaultResponseOption = responseOption{
	codeKey:     "code",
	msgKeys:     []string{"message", "msg"},
	dataKey:     "",
	successCode: 0,
}

// ResponseOptionFunc 响应解析选项函数
type ResponseOptionFunc func(*responseOption)

// WithCodeKey 自定义 code 字段名
func WithCodeKey(key string) ResponseOptionFunc {
	return func(o *responseOption) { o.codeKey = key }
}

// WithMsgKeys 自定义 message 字段名
func WithMsgKeys(keys ...string) ResponseOptionFunc {
	return func(o *responseOption) { o.msgKeys = keys }
}

// WithDataKey 自定义 data 字段名（为空则用整个 raw）
func WithDataKey(key string) ResponseOptionFunc {
	return func(o *responseOption) { o.dataKey = key }
}

// WithSuccessCode 自定义成功状态码
func WithSuccessCode(code int) ResponseOptionFunc {
	return func(o *responseOption) { o.successCode = code }
}

// NewApiResponse 从原始 map 构建统一响应
func NewApiResponse(raw map[string]any, opts ...ResponseOptionFunc) *ApiResponse {
	o := defaultResponseOption
	for _, fn := range opts {
		fn(&o)
	}

	code := -1
	if v, ok := raw[o.codeKey]; ok {
		code = toInt(v)
	}

	var message string
	for _, k := range o.msgKeys {
		if v, ok := raw[k]; ok && v != nil {
			message = toStr(v)
			if message != "" {
				break
			}
		}
	}

	if code == o.successCode {
		data := raw
		if o.dataKey != "" {
			if d, ok := raw[o.dataKey]; ok {
				if dm, ok := d.(map[string]any); ok {
					data = dm
				}
			}
		}
		return &ApiResponse{
			OK:   true,
			Code: code,
			Data: data,
			Raw:  raw,
		}
	}

	return &ApiResponse{
		OK:      false,
		Code:    code,
		Message: message,
		Raw:     raw,
	}
}

// Unwrap 成功时返回 Data，否则返回 error
func (r *ApiResponse) Unwrap() (map[string]any, error) {
	if !r.OK {
		return nil, &APIError{Code: r.Code, Message: r.Message, Raw: r.Raw}
	}
	return r.Data, nil
}

// Get 安全读取 Data 中的字段
func (r *ApiResponse) Get(key string) any {
	if r.Data == nil {
		return nil
	}
	return r.Data[key]
}

// GetString 安全读取 string 字段
func (r *ApiResponse) GetString(key string) string {
	v := r.Get(key)
	if v == nil {
		return ""
	}
	return toStr(v)
}

// GetInt 安全读取 int 字段
func (r *ApiResponse) GetInt(key string) int {
	v := r.Get(key)
	if v == nil {
		return 0
	}
	return toInt(v)
}

// toInt 将各种数字类型转为 int
func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	}
	return 0
}

// toStr 将值转为 string
func toStr(v any) string {
	switch s := v.(type) {
	case string:
		return s
	case json.Number:
		return s.String()
	case float64:
		return fmt.Sprintf("%v", s)
	case int:
		return fmt.Sprintf("%d", s)
	case int64:
		return fmt.Sprintf("%d", s)
	case bool:
		return fmt.Sprintf("%v", s)
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", v)
	}
}

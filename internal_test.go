package qzone

import (
	"testing"
)

func TestComputeGTK(t *testing.T) {
	tests := []struct {
		key  string
		hash int
		want string
	}{
		{"test_key", 5381, computeGTK("test_key", 5381)},
		{"", 5381, "5381"},
	}

	for _, tt := range tests {
		got := computeGTK(tt.key, tt.hash)
		if got != tt.want {
			t.Errorf("computeGTK(%q, %d) = %q, want %q", tt.key, tt.hash, got, tt.want)
		}
	}
}

func TestNewSession(t *testing.T) {
	cookie := "uin=o1234567; skey=@testSkey; p_skey=testPSkey"
	sess, err := NewSession(cookie)
	if err != nil {
		t.Fatal(err)
	}

	if sess.UIN() != 1234567 {
		t.Errorf("UIN() = %d, want 1234567", sess.UIN())
	}
	if sess.QQ() != "1234567" {
		t.Errorf("QQ() = %q, want '1234567'", sess.QQ())
	}
	if !sess.Valid() {
		t.Error("session should be valid")
	}
	if sess.GTK2() == "" {
		t.Error("GTK2 should not be empty")
	}
}

func TestNewSession_InvalidCookie(t *testing.T) {
	_, err := NewSession("invalid=cookie")
	if err != ErrInvalidCookie {
		t.Errorf("expected ErrInvalidCookie, got %v", err)
	}
}

func TestParseJSONP(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantOk  bool
		wantKey string
	}{
		{
			name:    "standard json",
			input:   `{"code": 0, "message": "ok"}`,
			wantOk:  true,
			wantKey: "code",
		},
		{
			name:    "jsonp callback",
			input:   `_Callback({"code": 0, "data": {"tid": "abc123"}})`,
			wantOk:  true,
			wantKey: "code",
		},
		{
			name:    "with undefined",
			input:   `{"code": 0, "data": undefined}`,
			wantOk:  true,
			wantKey: "code",
		},
		{
			name:   "no json",
			input:  `hello world`,
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseJSONP(tt.input)
			if tt.wantOk {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if _, ok := result[tt.wantKey]; !ok {
					t.Errorf("expected key %q in result", tt.wantKey)
				}
			} else {
				if err == nil {
					t.Error("expected error")
				}
			}
		})
	}
}

func TestApiResponse(t *testing.T) {
	raw := map[string]any{
		"code":    float64(0),
		"message": "ok",
		"t1_tid":  "abc123",
	}

	resp := NewApiResponse(raw)
	if !resp.OK {
		t.Error("expected OK=true")
	}
	if resp.GetString("t1_tid") != "abc123" {
		t.Errorf("GetString('t1_tid') = %q, want 'abc123'", resp.GetString("t1_tid"))
	}

	// 失败场景
	raw2 := map[string]any{
		"code":    float64(-3000),
		"message": "登录过期",
	}
	resp2 := NewApiResponse(raw2)
	if resp2.OK {
		t.Error("expected OK=false")
	}
	_, err := resp2.Unwrap()
	if err == nil {
		t.Error("Unwrap should return error for failed response")
	}
}

func TestComment(t *testing.T) {
	c := Comment{
		TID:      1,
		UIN:      12345,
		Nickname: "TestUser",
		Content:  "nice [em]e100[/em] pic!",
	}
	if c.IsReply() {
		t.Error("should not be reply")
	}
	if c.PlainContent() != "nice  pic!" {
		t.Errorf("PlainContent() = %q", c.PlainContent())
	}

	parentTID := int64(1)
	reply := Comment{
		TID:       2,
		ParentTID: &parentTID,
		Content:   "thanks",
	}
	if !reply.IsReply() {
		t.Error("should be reply")
	}
}

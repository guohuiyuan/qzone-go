package qzone_test

import (
	"testing"

	qzone "github.com/guohuiyuan/qzone-go"
)

// ──────────────────────────────────────────────────
// 模型 & 解析器 单元测试（不依赖网络）
// ──────────────────────────────────────────────────

func TestParseGeneralComments(t *testing.T) {
	tests := []struct {
		name    string
		raw     map[string]any
		wantLen int
	}{
		{
			name: "commentlist 格式",
			raw: map[string]any{
				"commentlist": []any{
					map[string]any{
						"tid":     float64(1001),
						"uin":     float64(12345),
						"name":    "用户A",
						"content": "好文章",
					},
					map[string]any{
						"tid":     float64(1002),
						"uin":     float64(67890),
						"name":    "用户B",
						"content": "赞一个",
					},
				},
			},
			wantLen: 2,
		},
		{
			name: "data.commentList 格式",
			raw: map[string]any{
				"data": map[string]any{
					"commentList": []any{
						map[string]any{
							"tid":     float64(2001),
							"uin":     float64(11111),
							"name":    "用户C",
							"content": "测试评论",
						},
					},
				},
			},
			wantLen: 1,
		},
		{
			name: "带楼中楼回复",
			raw: map[string]any{
				"commentlist": []any{
					map[string]any{
						"tid":     float64(3001),
						"uin":     float64(10000),
						"name":    "主评论者",
						"content": "主评论",
						"list_3": []any{
							map[string]any{
								"tid":     float64(3002),
								"uin":     float64(20000),
								"name":    "回复者",
								"content": "回复内容",
							},
						},
					},
				},
			},
			wantLen: 2, // 1 主评论 + 1 回复
		},
		{
			name:    "空数据",
			raw:     map[string]any{},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comments := qzone.ExportParseGeneralComments(tt.raw)
			if len(comments) != tt.wantLen {
				t.Errorf("got %d comments, want %d", len(comments), tt.wantLen)
			}
			if tt.name == "带楼中楼回复" && len(comments) == 2 {
				if comments[1].ParentTID == nil {
					t.Error("回复的 ParentTID 不应为 nil")
				} else if *comments[1].ParentTID != 3001 {
					t.Errorf("回复的 ParentTID = %d, want 3001", *comments[1].ParentTID)
				}
			}
		})
	}
}

func TestMakeLikeUnikey(t *testing.T) {
	unikey := qzone.MakeLikeUnikey(12345, "abc123")
	expected := "https://user.qzone.qq.com/12345/mood/abc123"
	if unikey != expected {
		t.Errorf("MakeLikeUnikey = %q, want %q", unikey, expected)
	}
}

func TestGetAvatarURL(t *testing.T) {
	tests := []struct {
		uin  int64
		size int
	}{
		{12345, 100},
		{12345, 0}, // size 默认 100
		{99999, 40},
	}
	for _, tt := range tests {
		url := qzone.GetAvatarURL(tt.uin, tt.size)
		if url == "" {
			t.Errorf("GetAvatarURL(%d, %d) = empty", tt.uin, tt.size)
		}
		t.Logf("GetAvatarURL(%d, %d) = %s", tt.uin, tt.size, url)
	}
}

func TestDiaryTime(t *testing.T) {
	d := qzone.Diary{
		DiaryID:    "123",
		Title:      "测试日记",
		CreateTime: 1700000000,
	}
	if d.Time().Year() < 2023 {
		t.Errorf("Diary.Time() year = %d, expected >= 2023", d.Time().Year())
	}
}

func TestFavoriteTypeName(t *testing.T) {
	tests := []struct {
		typ  int
		want string
	}{
		{1, "网页"}, {2, "照片"}, {5, "说说"}, {99, "未知"},
	}
	for _, tt := range tests {
		f := qzone.Favorite{Type: tt.typ}
		if got := f.TypeName(); got != tt.want {
			t.Errorf("Favorite{Type:%d}.TypeName() = %q, want %q", tt.typ, got, tt.want)
		}
	}
}

func TestShareTypeName(t *testing.T) {
	tests := []struct {
		typ  int
		want string
	}{
		{1, "日志"}, {4, "网页"}, {5, "视频"}, {18, "音乐"}, {999, "其他"},
	}
	for _, tt := range tests {
		s := qzone.Share{Type: tt.typ}
		if got := s.TypeName(); got != tt.want {
			t.Errorf("Share{Type:%d}.TypeName() = %q, want %q", tt.typ, got, tt.want)
		}
	}
}

func TestBlogTime(t *testing.T) {
	b := qzone.Blog{BlogID: "test", CreateTime: 1700000000}
	if b.Time().Year() < 2023 {
		t.Errorf("Blog.Time() year unexpected: %d", b.Time().Year())
	}
}

func TestAlbumTime(t *testing.T) {
	a := qzone.Album{ID: "album1", CreateTime: 1700000000}
	if a.Time().Year() < 2023 {
		t.Errorf("Album.Time() year unexpected: %d", a.Time().Year())
	}
}

func TestPhotoTime(t *testing.T) {
	p := qzone.Photo{UploadTime: 1700000000}
	if p.Time().Year() < 2023 {
		t.Errorf("Photo.Time() year unexpected: %d", p.Time().Year())
	}
}

func TestVideoTime(t *testing.T) {
	v := qzone.Video{UploadTime: 1700000000}
	if v.Time().Year() < 2023 {
		t.Errorf("Video.Time() year unexpected: %d", v.Time().Year())
	}
}

func TestBoardMessageTime(t *testing.T) {
	b := qzone.BoardMessage{CreateTime: 1700000000}
	if b.Time().Year() < 2023 {
		t.Errorf("BoardMessage.Time() year unexpected: %d", b.Time().Year())
	}
}

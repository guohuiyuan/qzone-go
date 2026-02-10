package qzone_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	qzone "github.com/guohuiyuan/qzone-go"
)

// ──────────────────────────────────────────────────
// 辅助函数
// ──────────────────────────────────────────────────

// qrLogin 扫码登录，返回已登录的 client 和 cookie
func qrLogin(t *testing.T) (*qzone.Client, string) {
	t.Helper()

	qr, err := qzone.GetQRCode()
	if err != nil {
		t.Fatalf("获取二维码失败: %v", err)
	}
	if err := os.WriteFile("qrcode.png", qr.Image, 0644); err != nil {
		t.Fatalf("保存二维码失败: %v", err)
	}
	t.Log(">>> 请用手机 QQ 扫描 qrcode.png 登录 <<<")

	for {
		time.Sleep(2 * time.Second)
		state, cookie, err := qzone.PollQRLogin(qr)
		if err != nil {
			t.Fatalf("轮询登录状态失败: %v", err)
		}
		switch state {
		case qzone.LoginWaiting:
			// 静默等待
		case qzone.LoginScanned:
			t.Log("已扫码，请在手机上确认...")
		case qzone.LoginSuccess:
			_ = os.Remove("qrcode.png")
			client, err := qzone.NewClient(cookie, qzone.WithTimeout(30*time.Second))
			if err != nil {
				t.Fatalf("创建客户端失败: %v", err)
			}
			t.Logf("登录成功! QQ: %d", client.UIN())
			_ = os.WriteFile("cookie.txt", []byte(cookie), 0644)
			return client, cookie
		case qzone.LoginExpired:
			t.Fatal("二维码已过期，请重新运行测试")
		}
	}
}

// getClient 优先从 cookie.txt / 环境变量获取，否则走扫码
func getClient(t *testing.T) *qzone.Client {
	t.Helper()

	cookie := os.Getenv("QZONE_COOKIE")

	if cookie == "" {
		if data, err := os.ReadFile("cookie.txt"); err == nil && len(data) > 0 {
			cookie = string(data)
			t.Log("从 cookie.txt 读取 cookie")
		}
	}

	if cookie == "" {
		client, _ := qrLogin(t)
		return client
	}

	client, err := qzone.NewClient(cookie, qzone.WithTimeout(30*time.Second))
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	t.Logf("已登录 QQ: %d", client.UIN())
	return client
}

// truncate 截取字符串
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "…"
}

// ──────────────────────────────────────────────────
// 纯本地测试
// ──────────────────────────────────────────────────

// TestNewClient 纯本地测试，不依赖网络
func TestNewClient(t *testing.T) {
	cookie := "uin=o123456;skey=@xxx;p_skey=yyy"
	client, err := qzone.NewClient(cookie, qzone.WithTimeout(30*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if client.UIN() != 123456 {
		t.Errorf("UIN() = %d, want 123456", client.UIN())
	}
	t.Logf("已登录 QQ: %d", client.UIN())
}

// ──────────────────────────────────────────────────
// 集成测试：扫码登录 → 串行测试所有 API
// 使用方式：QZONE_QR_LOGIN=1 go test -v -timeout 180s -run ^TestIntegration$
// ──────────────────────────────────────────────────

func TestIntegration(t *testing.T) {
	if os.Getenv("QZONE_QR_LOGIN") == "" && os.Getenv("QZONE_COOKIE") == "" {
		if _, err := os.Stat("cookie.txt"); err != nil {
			t.Skip("跳过集成测试: 设置 QZONE_QR_LOGIN=1 扫码, 或 QZONE_COOKIE 环境变量, 或提供 cookie.txt")
		}
	}

	client := getClient(t)
	ctx := context.Background()
	myUIN := client.UIN()

	var publishedTID string

	// ═══════════════════════════════════════════
	// 说说 CRUD
	// ═══════════════════════════════════════════

	t.Run("Publish", func(t *testing.T) {
		text := fmt.Sprintf("qzone-go 集成测试 %s", time.Now().Format("2006-01-02 15:04:05"))
		resp, err := client.Publish(ctx, text, nil)
		if err != nil {
			t.Fatalf("发表说说失败: %v", err)
		}
		if !resp.OK {
			t.Fatalf("发表说说返回失败: code=%d, msg=%s", resp.Code, resp.Message)
		}
		for _, key := range []string{"tid", "t1_tid", "feedskey"} {
			if v := resp.GetString(key); v != "" {
				publishedTID = v
				break
			}
		}
		t.Logf("发表成功, tid=%s", publishedTID)
	})

	if publishedTID == "" {
		t.Fatal("发表说说未获得 tid，后续测试无法继续")
	}

	t.Run("GetMyFeeds", func(t *testing.T) {
		posts, err := client.GetMyFeeds(ctx, &qzone.GetFeedsOption{Num: 5})
		if err != nil {
			t.Fatalf("获取说说列表失败: %v", err)
		}
		t.Logf("获取到 %d 条说说", len(posts))
		for i, p := range posts {
			t.Logf("  [%d] tid=%s, %s: %s", i+1, p.TID, p.Name, truncate(p.Content, 50))
		}
	})

	t.Run("GetDetail", func(t *testing.T) {
		post, err := client.GetDetail(ctx, myUIN, publishedTID)
		if err != nil {
			t.Errorf("获取说说详情失败: %v", err)
			return
		}
		t.Logf("详情: tid=%s, content=%s", post.TID, truncate(post.Content, 80))
	})

	t.Run("Like", func(t *testing.T) {
		resp, err := client.Like(ctx, myUIN, publishedTID)
		if err != nil {
			t.Fatalf("点赞失败: %v", err)
		}
		t.Logf("点赞结果: ok=%v, code=%d", resp.OK, resp.Code)
	})

	t.Run("Comment", func(t *testing.T) {
		resp, err := client.PostComment(ctx, myUIN, publishedTID, "来自 qzone-go 的自动评论")
		if err != nil {
			t.Fatalf("评论失败: %v", err)
		}
		t.Logf("评论结果: ok=%v, code=%d", resp.OK, resp.Code)
	})

	t.Run("GetRecentFeeds", func(t *testing.T) {
		resp, err := client.GetRecentFeeds(ctx, 1)
		if err != nil {
			t.Logf("获取好友动态失败(非致命): %v", err)
			return
		}
		t.Logf("好友动态: ok=%v, code=%d", resp.OK, resp.Code)
	})

	t.Run("GetVisitors", func(t *testing.T) {
		visitors, err := client.GetVisitors(ctx)
		if err != nil {
			t.Fatalf("获取访客失败: %v", err)
		}
		t.Logf("今日访客: %d, 总访客: %d, 记录数: %d",
			visitors.TodayCount, visitors.TotalCount, len(visitors.Items))
	})

	// ═══════════════════════════════════════════
	// 用户信息 API
	// ═══════════════════════════════════════════

	t.Run("UserInfo", func(t *testing.T) {
		t.Run("GetMyInfo", func(t *testing.T) {
			info, err := client.GetMyInfo(ctx)
			if err != nil {
				t.Fatalf("GetMyInfo 失败: %v", err)
			}
			t.Logf("UIN=%d, 昵称=%s, 性别=%s, 省=%s, 市=%s, 空间名=%s",
				info.UIN, info.Nickname, info.GenderStr, info.Province, info.City, info.Spacename)
		})

		t.Run("GetUserInfo", func(t *testing.T) {
			info, err := client.GetUserInfo(ctx, myUIN)
			if err != nil {
				t.Fatalf("GetUserInfo 失败: %v", err)
			}
			t.Logf("UIN=%d, 昵称=%s", info.UIN, info.Nickname)
		})

		t.Run("GetUserOverview", func(t *testing.T) {
			resp, err := client.GetUserOverview(ctx, myUIN)
			if err != nil {
				t.Fatalf("GetUserOverview 失败: %v", err)
			}
			t.Logf("概览: ok=%v, code=%d", resp.OK, resp.Code)
		})

		t.Run("GetUserCard", func(t *testing.T) {
			card, err := client.GetUserCard(ctx, myUIN)
			if err != nil {
				t.Logf("GetUserCard 失败(非致命): %v", err)
				return
			}
			t.Logf("名片: UIN=%d, 昵称=%s, 好友=%d, 亲密度=%d",
				card.UIN, card.Nickname, card.IsFriend, card.Intimacy)
		})

		t.Run("GetAvatarURL", func(t *testing.T) {
			url := qzone.GetAvatarURL(myUIN, 100)
			if url == "" {
				t.Error("头像 URL 不应为空")
			}
			t.Logf("头像: %s", url)
		})
	})

	// ═══════════════════════════════════════════
	// 好友 API
	// ═══════════════════════════════════════════

	t.Run("Friends", func(t *testing.T) {
		t.Run("GetFriends", func(t *testing.T) {
			list, err := client.GetFriends(ctx)
			if err != nil {
				t.Fatalf("GetFriends 失败: %v", err)
			}
			t.Logf("好友总数: %d, 分组: %v", list.Total, list.GPNames)
			for i, f := range list.Items {
				if i >= 5 {
					t.Logf("  ... 还有 %d 个好友", len(list.Items)-5)
					break
				}
				t.Logf("  [%d] %s(%d) 备注=%s 分组=%d", i+1, f.Name, f.UIN, f.Remark, f.GroupID)
			}
		})

		t.Run("GetSpecialCare", func(t *testing.T) {
			friends, err := client.GetSpecialCare(ctx)
			if err != nil {
				t.Logf("GetSpecialCare 失败(非致命): %v", err)
				return
			}
			t.Logf("特别关心: %d 人", len(friends))
			for i, f := range friends {
				if i >= 5 {
					break
				}
				t.Logf("  [%d] %s(%d)", i+1, f.Name, f.UIN)
			}
		})

		t.Run("GetFriendship", func(t *testing.T) {
			fs, err := client.GetFriendship(ctx, myUIN)
			if err != nil {
				t.Logf("GetFriendship 失败(非致命): %v", err)
				return
			}
			t.Logf("添加时间: %d, 共同群: %d", fs.AddTime, fs.CommonGroup)
		})
	})

	// ═══════════════════════════════════════════
	// 日志 API
	// ═══════════════════════════════════════════

	var firstBlogID string

	t.Run("Blogs", func(t *testing.T) {
		t.Run("GetMyBlogs", func(t *testing.T) {
			list, err := client.GetMyBlogs(ctx, &qzone.GetBlogsOption{Num: 5})
			if err != nil {
				t.Logf("GetMyBlogs 失败(非致命): %v", err)
				return
			}
			t.Logf("日志总数: %d", list.Total)
			for i, b := range list.Items {
				t.Logf("  [%d] id=%s, 标题=%s, 阅读=%d, 评论=%d",
					i+1, b.BlogID, b.Title, b.ReadCount, b.CommentNum)
				if i == 0 {
					firstBlogID = b.BlogID
				}
			}
		})

		if firstBlogID != "" {
			t.Run("GetBlogDetail", func(t *testing.T) {
				blog, err := client.GetBlogDetail(ctx, myUIN, firstBlogID)
				if err != nil {
					t.Logf("GetBlogDetail 失败(非致命): %v", err)
					return
				}
				t.Logf("日志详情: 标题=%s, 内容长度=%d", blog.Title, len(blog.Content))
			})

			t.Run("GetBlogComments", func(t *testing.T) {
				comments, err := client.GetBlogComments(ctx, myUIN, firstBlogID, 0, 10)
				if err != nil {
					t.Logf("GetBlogComments 失败(非致命): %v", err)
					return
				}
				t.Logf("日志评论: %d 条", len(comments))
				for i, c := range comments {
					if i >= 3 {
						break
					}
					t.Logf("  [%d] %s: %s", i+1, c.Nickname, truncate(c.Content, 40))
				}
			})

			t.Run("GetBlogReadCount", func(t *testing.T) {
				counts, err := client.GetBlogReadCount(ctx, myUIN, []string{firstBlogID})
				if err != nil {
					t.Logf("GetBlogReadCount 失败(非致命): %v", err)
					return
				}
				t.Logf("日志阅读数: %v", counts)
			})
		}
	})

	// ═══════════════════════════════════════════
	// 留言板 API
	// ═══════════════════════════════════════════

	t.Run("Board", func(t *testing.T) {
		t.Run("GetMyBoardMessages", func(t *testing.T) {
			list, err := client.GetMyBoardMessages(ctx, &qzone.GetBoardMessagesOption{Num: 5})
			if err != nil {
				t.Logf("GetMyBoardMessages 失败(非致命): %v", err)
				return
			}
			t.Logf("留言总数: %d", list.Total)
			for i, m := range list.Items {
				if i >= 3 {
					break
				}
				t.Logf("  [%d] %s(%d): %s", i+1, m.Nickname, m.UIN, truncate(m.Content, 40))
			}
		})
	})

	// ═══════════════════════════════════════════
	// 相册 API
	// ═══════════════════════════════════════════

	var firstAlbumID string

	t.Run("Albums", func(t *testing.T) {
		t.Run("GetAlbums", func(t *testing.T) {
			list, err := client.GetAlbums(ctx, myUIN, &qzone.GetAlbumsOption{Num: 10})
			if err != nil {
				t.Logf("GetAlbums 失败(非致命): %v", err)
				return
			}
			t.Logf("相册总数: %d", list.Total)
			for i, a := range list.Items {
				if i >= 5 {
					t.Logf("  ... 还有 %d 个相册", len(list.Items)-5)
					break
				}
				t.Logf("  [%d] id=%s, 名称=%s, 照片=%d, 权限=%d",
					i+1, a.ID, a.Name, a.PhotoCount, a.ViewType)
				if i == 0 && a.PhotoCount > 0 {
					firstAlbumID = a.ID
				}
			}
		})

		if firstAlbumID != "" {
			t.Run("GetPhotos", func(t *testing.T) {
				list, err := client.GetPhotos(ctx, myUIN, firstAlbumID, &qzone.GetPhotosOption{Num: 10})
				if err != nil {
					t.Logf("GetPhotos 失败(非致命): %v", err)
					return
				}
				t.Logf("相片总数: %d", list.Total)
				for i, p := range list.Items {
					if i >= 3 {
						break
					}
					t.Logf("  [%d] lloc=%s, %dx%d, 评论=%d",
						i+1, p.Lloc, p.Width, p.Height, p.CommentNum)
				}
			})
		}
	})

	// ═══════════════════════════════════════════
	// 视频 API
	// ═══════════════════════════════════════════

	t.Run("Videos", func(t *testing.T) {
		t.Run("GetVideos", func(t *testing.T) {
			list, err := client.GetVideos(ctx, myUIN, &qzone.GetVideosOption{Num: 5})
			if err != nil {
				t.Logf("GetVideos 失败(非致命): %v", err)
				return
			}
			t.Logf("视频总数: %d", list.Total)
			for i, v := range list.Items {
				if i >= 3 {
					break
				}
				t.Logf("  [%d] tid=%s, 标题=%s, 时长=%ds",
					i+1, v.TID, v.Title, v.Duration)
			}
		})
	})

	// ═══════════════════════════════════════════
	// 收藏 API
	// ═══════════════════════════════════════════

	t.Run("Favorites", func(t *testing.T) {
		t.Run("GetFavorites", func(t *testing.T) {
			list, err := client.GetFavorites(ctx, &qzone.GetFavoritesOption{Num: 5})
			if err != nil {
				t.Logf("GetFavorites 失败(非致命): %v", err)
				return
			}
			t.Logf("收藏总数: %d", list.Total)
			for i, f := range list.Items {
				if i >= 3 {
					break
				}
				t.Logf("  [%d] id=%d, 类型=%s, 标题=%s",
					i+1, f.ID, f.TypeName(), f.Title)
			}
		})
	})

	// ═══════════════════════════════════════════
	// 分享 API
	// ═══════════════════════════════════════════

	t.Run("Shares", func(t *testing.T) {
		t.Run("GetShares", func(t *testing.T) {
			list, err := client.GetShares(ctx, myUIN, &qzone.GetSharesOption{Num: 5})
			if err != nil {
				t.Logf("GetShares 失败(非致命): %v", err)
				return
			}
			t.Logf("分享总数: %d", list.Total)
			for i, s := range list.Items {
				if i >= 3 {
					break
				}
				t.Logf("  [%d] id=%s, 类型=%s, 标题=%s",
					i+1, s.ID, s.TypeName(), s.Title)
			}
		})
	})

	// ═══════════════════════════════════════════
	// 私密日记 API
	// ═══════════════════════════════════════════

	t.Run("Diaries", func(t *testing.T) {
		t.Run("GetDiaries", func(t *testing.T) {
			list, err := client.GetDiaries(ctx, &qzone.GetDiariesOption{Num: 5})
			if err != nil {
				t.Logf("GetDiaries 失败(非致命): %v", err)
				return
			}
			t.Logf("私密日记总数: %d", list.Total)
			for i, d := range list.Items {
				if i >= 3 {
					break
				}
				t.Logf("  [%d] id=%s, 标题=%s, 时间=%s",
					i+1, d.DiaryID, d.Title, d.Time().Format("2006-01-02"))
			}
		})
	})

	// ═══════════════════════════════════════════
	// 增强 API: 点赞/评论/配图/访客
	// ═══════════════════════════════════════════

	t.Run("Enhanced", func(t *testing.T) {
		// 追加评论到之前发布的说说，供增强 API 查询
		_, _ = client.PostComment(ctx, myUIN, publishedTID, "增强 API 测试评论1")
		_, _ = client.PostComment(ctx, myUIN, publishedTID, "增强 API 测试评论2")
		time.Sleep(2 * time.Second) // 等待数据生效

		t.Run("GetLikeCount", func(t *testing.T) {
			unikey := qzone.MakeLikeUnikey(myUIN, publishedTID)
			count, err := client.GetLikeCount(ctx, unikey)
			if err != nil {
				t.Logf("GetLikeCount 失败(非致命): %v", err)
				return
			}
			t.Logf("点赞数: %d", count)
		})

		t.Run("GetLikeList", func(t *testing.T) {
			unikey := qzone.MakeLikeUnikey(myUIN, publishedTID)
			info, err := client.GetLikeList(ctx, unikey, 0)
			if err != nil {
				t.Logf("GetLikeList 失败(非致命): %v", err)
				return
			}
			t.Logf("点赞总数: %d, 记录: %d", info.TotalCount, len(info.Items))
			for i, l := range info.Items {
				if i >= 3 {
					break
				}
				t.Logf("  [%d] %s(%d)", i+1, l.Nickname, l.UIN)
			}
		})

		t.Run("GetMessageComments", func(t *testing.T) {
			comments, err := client.GetMessageComments(ctx, myUIN, publishedTID, 0, 20)
			if err != nil {
				t.Logf("GetMessageComments 失败(非致命): %v", err)
				return
			}
			t.Logf("说说评论: %d 条", len(comments))
			for i, c := range comments {
				if i >= 5 {
					break
				}
				t.Logf("  [%d] %s: %s", i+1, c.Nickname, truncate(c.Content, 40))
			}
		})

		t.Run("GetAllMessageComments", func(t *testing.T) {
			all, err := client.GetAllMessageComments(ctx, myUIN, publishedTID)
			if err != nil {
				t.Logf("GetAllMessageComments 失败(非致命): %v", err)
				return
			}
			t.Logf("说说全部评论: %d 条", len(all))
		})

		t.Run("GetMessageImages", func(t *testing.T) {
			urls, err := client.GetMessageImages(ctx, myUIN, publishedTID)
			if err != nil {
				t.Logf("GetMessageImages 失败(非致命): %v", err)
				return
			}
			t.Logf("说说配图: %d 张", len(urls))
		})

		t.Run("GetItemVisitors", func(t *testing.T) {
			visitors, err := client.GetItemVisitors(ctx, myUIN, qzone.AppIDMessage, publishedTID, 0, 10)
			if err != nil {
				t.Logf("GetItemVisitors 失败(非致命): %v", err)
				return
			}
			t.Logf("说说访客: 今日=%d, 总计=%d, 记录=%d",
				visitors.TodayCount, visitors.TotalCount, len(visitors.Items))
		})

		t.Run("GetSimpleVisitors", func(t *testing.T) {
			visitors, err := client.GetSimpleVisitors(ctx)
			if err != nil {
				t.Logf("GetSimpleVisitors 失败(非致命): %v", err)
				return
			}
			t.Logf("简要访客: 今日=%d, 总计=%d",
				visitors.TodayCount, visitors.TotalCount)
		})

		t.Run("GetPostLikeCount", func(t *testing.T) {
			post := &qzone.Post{UIN: myUIN, TID: publishedTID}
			count, err := client.GetPostLikeCount(ctx, post)
			if err != nil {
				t.Logf("GetPostLikeCount 失败(非致命): %v", err)
				return
			}
			t.Logf("便捷点赞数: %d", count)
		})
	})

	// ═══════════════════════════════════════════
	// 清理：删除测试说说
	// ═══════════════════════════════════════════

	t.Run("Delete", func(t *testing.T) {
		resp, err := client.Delete(ctx, publishedTID)
		if err != nil {
			t.Fatalf("删除说说失败: %v", err)
		}
		t.Logf("删除结果: ok=%v, code=%d", resp.OK, resp.Code)
	})

	t.Log("=== 全部集成测试完成 ===")
}

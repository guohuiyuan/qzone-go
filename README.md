# qzone-go

Go 写的 QQ 空间 API 库。纯标准库，零依赖。

## 能干啥

说说的发、删、查，点赞评论回复，好友列表，日志相册视频收藏分享留言板私密日记——基本上 QQ 空间网页版有的接口这里都有。支持二维码扫码登录，也可以直接传 cookie。

所有请求都走 `context.Context`，可以随时超时或取消。

## 安装

```bash
go get github.com/guohuiyuan/qzone-go
```

## 用法

### Cookie 登录

```go
client, err := qzone.NewClient("uin=o123456;skey=@xxx;p_skey=yyy")
if err != nil {
    log.Fatal(err)
}

resp, err := client.Publish(context.Background(), "Hello from Go!", nil)
fmt.Println(resp.OK)
```

### 扫码登录

```go
qr, _ := qzone.GetQRCode()
os.WriteFile("qrcode.png", qr.Image, 0644)

for {
    time.Sleep(2 * time.Second)
    state, cookie, _ := qzone.PollQRLogin(qr)
    if state == qzone.LoginSuccess {
        client, _ := qzone.NewClient(cookie)
        fmt.Printf("登录成功, QQ: %d\n", client.UIN())
        break
    }
}
```

## API 列表

### 说说

| 方法 | 说明 |
|------|------|
| `Publish(ctx, text, opt)` | 发说说，opt 可带图片 |
| `Delete(ctx, tid)` | 删说说 |
| `GetFeeds(ctx, uin, opt)` | 获取指定人的说说列表 |
| `GetMyFeeds(ctx, opt)` | 获取自己的说说列表 |
| `GetDetail(ctx, uin, tid)` | 获取单条说说详情 |
| `GetRecentFeeds(ctx, page)` | 好友动态 |

### 互动

| 方法 | 说明 |
|------|------|
| `Like(ctx, uin, tid)` | 点赞 |
| `LikePost(ctx, post)` | 点赞（传 Post 对象） |
| `PostComment(ctx, uin, tid, content)` | 评论 |
| `CommentPost(ctx, post, content)` | 评论（传 Post 对象） |
| `Reply(ctx, post, comment, content)` | 回复评论 |

### 用户

| 方法 | 说明 |
|------|------|
| `GetMyInfo(ctx)` | 自己的详细信息 |
| `GetUserInfo(ctx, uin)` | 指定用户信息 |
| `GetUserCard(ctx, uin)` | 用户名片（好友关系、亲密度） |
| `GetUserOverview(ctx, uin)` | 用户概览 |
| `GetAvatarURL(uin, size)` | 头像 URL（不需要登录） |

### 好友

| 方法 | 说明 |
|------|------|
| `GetFriends(ctx)` | 好友列表（含分组） |
| `GetFriendship(ctx, uin)` | 好友关系详情 |
| `GetSpecialCare(ctx)` | 特别关心列表 |

### 日志

| 方法 | 说明 |
|------|------|
| `GetBlogs(ctx, uin, opt)` / `GetMyBlogs(ctx, opt)` | 日志列表 |
| `GetBlogDetail(ctx, uin, blogID)` | 日志详情 |
| `GetBlogComments(ctx, uin, blogID, pos, num)` | 日志评论 |
| `GetBlogReadCount(ctx, uin, blogIDs)` | 日志阅读数 |

### 相册

| 方法 | 说明 |
|------|------|
| `GetAlbums(ctx, uin, opt)` | 相册列表 |
| `GetPhotos(ctx, uin, albumID, opt)` | 相片列表 |
| `GetPhotoComments(ctx, uin, topicID, pos, num)` | 照片评论 |
| `UploadImage(ctx, data)` | 上传图片 |

### 视频 / 收藏 / 分享 / 留言板 / 私密日记

| 方法 | 说明 |
|------|------|
| `GetVideos(ctx, uin, opt)` | 视频列表 |
| `GetFavorites(ctx, opt)` | 收藏列表 |
| `GetShares(ctx, uin, opt)` | 分享列表 |
| `GetShareComments(ctx, uin, shareID, pos, num)` | 分享评论 |
| `GetBoardMessages(ctx, uin, opt)` / `GetMyBoardMessages(ctx, opt)` | 留言板 |
| `GetDiaries(ctx, opt)` | 私密日记列表 |
| `GetDiaryDetail(ctx, diaryID)` | 私密日记详情 |

### 访客 / 点赞详情

| 方法 | 说明 |
|------|------|
| `GetVisitors(ctx)` | 空间访客 |
| `GetSimpleVisitors(ctx)` | 简要访客统计 |
| `GetItemVisitors(ctx, uin, appID, tid, pos, num)` | 单条内容的访客 |
| `GetLikeCount(ctx, unikey)` | 点赞数 |
| `GetLikeList(ctx, unikey, beginUIN)` | 点赞人列表 |
| `GetMessageComments(ctx, uin, tid, pos, num)` | 说说评论（分页） |
| `GetAllMessageComments(ctx, uin, tid)` | 说说全部评论 |
| `GetMessageImages(ctx, uin, tid)` | 说说配图 URL |

## 配置

```go
// 自定义超时
client, _ := qzone.NewClient(cookie, qzone.WithTimeout(30*time.Second))

// 自定义 HTTP 客户端（比如加代理）
client, _ := qzone.NewClient(cookie, qzone.WithHTTPClient(myHTTPClient))

// 自定义日志
client, _ := qzone.NewClient(cookie, qzone.WithLogger(myLogger))

// 登录过期时自动刷新
client, _ := qzone.NewClient(cookie,
    qzone.WithOnSessionExpired(func() (string, error) {
        return getNewCookie()
    }),
)
```

## 项目结构

```
qzone-go/
├── client.go            # Client 入口，HTTP 请求封装
├── session.go           # 会话管理，g_tk 计算
├── option.go            # 函数式选项，Logger 接口
├── model.go             # 所有数据模型
├── response.go          # 统一 API 响应
├── parser.go            # JSONP/JSON 解析
├── errors.go            # 错误定义
├── urls.go              # API 地址常量
├── login.go             # 二维码登录
│
├── api_emotion.go       # 发说说、删说说
├── api_feed.go          # 说说列表、详情、好友动态
├── api_like.go          # 点赞
├── api_comment.go       # 评论、回复
├── api_image.go         # 图片上传
├── api_visitor.go       # 访客记录
├── api_user.go          # 用户信息、名片、头像
├── api_friend.go        # 好友列表、关系、特别关心
├── api_blog.go          # 日志
├── api_board.go         # 留言板
├── api_album.go         # 相册、相片
├── api_video.go         # 视频
├── api_favorite.go      # 收藏
├── api_share.go         # 分享
├── api_diary.go         # 私密日记
├── api_enhanced.go      # 点赞详情、评论分页、配图、内容访客
│
├── internal_test.go     # 内部函数单元测试
├── model_test.go        # 模型和解析器单元测试
├── export_test.go       # 导出内部函数给外部测试用
└── integration_test.go  # 集成测试（需要登录）
```

## 测试

```bash
# 跑单元测试（不需要网络）
go test -v -run "^Test(ComputeGTK|NewSession|NewClient|ParseJSONP|ApiResponse|Comment|ParseGeneralComments|MakeLikeUnikey|GetAvatarURL|DiaryTime|FavoriteTypeName|ShareTypeName|BlogTime|AlbumTime|PhotoTime|VideoTime|BoardMessageTime)$" .

# 跑集成测试（扫码登录）
QZONE_QR_LOGIN=1 go test -v -timeout 180s -run ^TestIntegration$ .

# 也可以直接用 cookie
QZONE_COOKIE="uin=o123;skey=@xxx;p_skey=yyy" go test -v -run ^TestIntegration$ .
```

## License

SPDX-License-Identifier: AGPL-3.0-only

See LICENSE.

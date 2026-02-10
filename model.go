package qzone

import (
	"fmt"
	"regexp"
	"time"
)

// ──────────────────────────────────────────
// Post 说说
// ──────────────────────────────────────────

// Post 表示一条 QQ 空间说说
type Post struct {
	TID        string    `json:"tid"`                  // 说说 ID
	UIN        int64     `json:"uin"`                  // 发布者 QQ 号
	Name       string    `json:"name"`                 // 发布者昵称
	Content    string    `json:"content"`              // 文本内容
	Images     []string  `json:"images,omitempty"`     // 图片 URL 列表
	Videos     []string  `json:"videos,omitempty"`     // 视频 URL 列表
	RTContent  string    `json:"rt_content,omitempty"` // 转发内容
	Comments   []Comment `json:"comments,omitempty"`   // 评论列表
	CreateTime int64     `json:"create_time"`          // 创建时间戳
	SourceName string    `json:"source_name,omitempty"`
	SourceURL  string    `json:"source_url,omitempty"`
}

// Time 返回说说的创建时间
func (p *Post) Time() time.Time {
	return time.Unix(p.CreateTime, 0)
}

// HasImages 是否包含图片
func (p *Post) HasImages() bool {
	return len(p.Images) > 0
}

// HasVideos 是否包含视频
func (p *Post) HasVideos() bool {
	return len(p.Videos) > 0
}

// ──────────────────────────────────────────
// Comment 评论
// ──────────────────────────────────────────

// Comment 表示一条评论（含楼中楼回复）
type Comment struct {
	TID           int64  `json:"tid"`                       // 评论 ID
	UIN           int64  `json:"uin"`                       // 评论者 QQ 号
	Nickname      string `json:"nickname"`                  // 评论者昵称
	Content       string `json:"content"`                   // 评论内容
	CreateTime    int64  `json:"create_time"`               // 创建时间戳
	CreateTimeStr string `json:"create_time_str,omitempty"` // 可读时间字符串
	ParentTID     *int64 `json:"parent_tid,omitempty"`      // 父评论 ID，nil 表示主评论
	SourceName    string `json:"source_name,omitempty"`
	SourceURL     string `json:"source_url,omitempty"`
}

// IsReply 是否是回复（楼中楼）
func (c *Comment) IsReply() bool {
	return c.ParentTID != nil
}

// Time 返回评论的创建时间
func (c *Comment) Time() time.Time {
	return time.Unix(c.CreateTime, 0)
}

var emTagRe = regexp.MustCompile(`\[em\]e?\d+\[/em\]`)

// PlainContent 去掉 QQ 内置表情标记后的纯文本
func (c *Comment) PlainContent() string {
	return emTagRe.ReplaceAllString(c.Content, "")
}

// String 实现 fmt.Stringer
func (c *Comment) String() string {
	flag := "●"
	if c.IsReply() {
		flag = "└─↩"
	}
	return fmt.Sprintf("%s %s(%d): %s", flag, c.Nickname, c.UIN, c.PlainContent())
}

// ──────────────────────────────────────────
// Visitor 访客
// ──────────────────────────────────────────

// Visitor 一条访客记录
type Visitor struct {
	UIN      int64  `json:"uin"`
	Name     string `json:"name"`
	Time     int64  `json:"time"`
	Source   int    `json:"src"`
	IsHidden bool   `json:"is_hide_visit"`
	YellowLV int    `json:"yellow"`
}

// VisitorSummary 访客统计
type VisitorSummary struct {
	TodayCount int       `json:"today_count"`
	TotalCount int       `json:"total_count"`
	Items      []Visitor `json:"items"`
}

// ──────────────────────────────────────────
// 图片上传
// ──────────────────────────────────────────

// UploadResult 图片上传结果
type UploadResult struct {
	URL          string `json:"url"`
	AlbumID      string `json:"albumid"`
	Lloc         string `json:"lloc"`
	Sloc         string `json:"sloc"`
	Type         int    `json:"type"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	OriginURL    string `json:"origin_url"`
	OriginWidth  int    `json:"origin_width"`
	OriginHeight int    `json:"origin_height"`

	// 内部使用：发说说时的拼接参数
	PicBo   string `json:"-"`
	RichVal string `json:"-"`
}

// ──────────────────────────────────────────
// 发布说说请求
// ──────────────────────────────────────────

// PublishOption 发说说的可选参数
type PublishOption struct {
	// ImageBytes 直接传入图片二进制
	ImageBytes [][]byte
	// ImageURLs 传入图片 URL（库会自动下载后上传）
	ImageURLs []string
}

// ──────────────────────────────────────────
// QR 码登录
// ──────────────────────────────────────────

// QRCode 二维码登录信息
type QRCode struct {
	Image     []byte // PNG 图片数据
	QRSig     string // qrsig cookie
	PTQRToken string // ptqrtoken
}

// LoginState 登录状态
type LoginState int

const (
	LoginWaiting LoginState = iota // 等待扫码
	LoginScanned                   // 已扫码待确认
	LoginSuccess                   // 登录成功
	LoginExpired                   // 二维码过期
	LoginError                     // 其它错误
)

// ──────────────────────────────────────────
// UserInfo 用户信息
// ──────────────────────────────────────────

// UserInfo 用户详细信息
type UserInfo struct {
	UIN        int64  `json:"uin"`
	Nickname   string `json:"nickname"`
	Gender     int    `json:"gender"`     // 1=男, 2=女, 0=未知
	GenderStr  string `json:"gender_str"` // 男/女/未知
	Birthyear  int    `json:"birthyear"`
	Birthday   string `json:"birthday"` // MM-DD
	Province   string `json:"province"`
	City       string `json:"city"`
	Company    string `json:"company"`
	Email      string `json:"email"`
	Desc       string `json:"desc"`       // 个人说明
	Spacename  string `json:"spacename"`  // 空间名称
	AvatarURL  string `json:"avatar_url"` // 头像地址
	FeedCount  int    `json:"feedcount,omitempty"`
	AlbumCount int    `json:"albumcount,omitempty"`
	BlogCount  int    `json:"blogcount,omitempty"`
}

// UserCard 用户名片（含好友关系、亲密度）
type UserCard struct {
	UIN           int64  `json:"uin"`
	Nickname      string `json:"nickname"`
	Remark        string `json:"remark,omitempty"`       // 好友备注
	SmartRemark   string `json:"smart_remark,omitempty"` // 智能备注
	Gender        int    `json:"gender"`
	IsFriend      int    `json:"is_friend"` // 1=好友, 2=单向, 0=非好友
	IsSpecialCare bool   `json:"is_special_care"`
	Intimacy      int    `json:"intimacy"` // 亲密度
	CommonFriends int    `json:"common_friends"`
	IsQzone       bool   `json:"is_qzone"` // 是否开通空间
	City          string `json:"city"`
}

// ──────────────────────────────────────────
// Blog 日志
// ──────────────────────────────────────────

// Blog 日志条目
type Blog struct {
	BlogID     string `json:"blogid"`
	Title      string `json:"title"`
	Summary    string `json:"summary,omitempty"`
	Content    string `json:"content,omitempty"` // 详情模式下才有
	Category   string `json:"category,omitempty"`
	ReadCount  int    `json:"read_count"`
	CommentNum int    `json:"comment_num"`
	CreateTime int64  `json:"create_time"`
	ModifyTime int64  `json:"modify_time,omitempty"`
}

// Time 返回创建时间
func (b *Blog) Time() time.Time {
	return time.Unix(b.CreateTime, 0)
}

// BlogList 日志列表响应
type BlogList struct {
	Total int    `json:"total"`
	Items []Blog `json:"items"`
}

// ──────────────────────────────────────────
// Friend 好友
// ──────────────────────────────────────────

// Friend 好友信息
type Friend struct {
	UIN      int64  `json:"uin"`
	Name     string `json:"name"`
	Remark   string `json:"remark,omitempty"` // 备注名
	GroupID  int    `json:"groupid"`
	Online   int    `json:"online"` // 在线状态
	IsFriend int    `json:"is_friend"`
	Yellow   int    `json:"yellow"` // 黄钻等级
}

// Friendship 好友关系信息
type Friendship struct {
	AddTime     int64  `json:"add_time"` // 添加好友时间
	AddTimeStr  string `json:"add_time_str,omitempty"`
	CommonGroup int    `json:"common_group"` // 共同群数
}

// FriendList 好友列表响应
type FriendList struct {
	Total   int      `json:"total"`
	Items   []Friend `json:"items"`
	GPNames []string `json:"gp_names,omitempty"` // 分组名称列表
}

// ──────────────────────────────────────────
// Board 留言板
// ──────────────────────────────────────────

// BoardMessage 留言条目
type BoardMessage struct {
	ID          int64  `json:"id"`
	UIN         int64  `json:"uin"`
	Nickname    string `json:"nickname"`
	Content     string `json:"content"`
	HTMLContent string `json:"htmlcontent,omitempty"`
	CreateTime  int64  `json:"create_time"`
	ReplyNum    int    `json:"replynum"`
	Secret      int    `json:"secret"` // 0=公开, 1=私密
}

// Time 返回创建时间
func (b *BoardMessage) Time() time.Time {
	return time.Unix(b.CreateTime, 0)
}

// BoardList 留言板列表响应
type BoardList struct {
	Total int            `json:"total"`
	Items []BoardMessage `json:"items"`
}

// ──────────────────────────────────────────
// Album & Photo 相册 & 相片
// ──────────────────────────────────────────

// Album 相册
type Album struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Desc           string `json:"desc,omitempty"`
	CreateTime     int64  `json:"create_time"`
	ModifyTime     int64  `json:"modify_time,omitempty"`
	LastUploadTime int64  `json:"last_upload_time,omitempty"`
	PhotoCount     int    `json:"photo_count"`
	CoverURL       string `json:"cover_url,omitempty"`
	PreCoverURL    string `json:"pre_cover_url,omitempty"`
	ClassID        int    `json:"classid"`   // 相册分类
	ViewType       int    `json:"view_type"` // 权限：0=公开, 1=好友, 3=加密, 4=仅自己
	CommentNum     int    `json:"comment_num"`
}

// Time 返回创建时间
func (a *Album) Time() time.Time {
	return time.Unix(a.CreateTime, 0)
}

// AlbumList 相册列表响应
type AlbumList struct {
	Total int     `json:"total"`
	Items []Album `json:"items"`
}

// Photo 相片
type Photo struct {
	Lloc         string `json:"lloc"`
	Sloc         string `json:"sloc"`
	Name         string `json:"name,omitempty"`
	Desc         string `json:"desc,omitempty"`
	AlbumID      string `json:"albumid"`
	URL          string `json:"url"`
	OriginURL    string `json:"origin_url,omitempty"`
	RawURL       string `json:"raw_url,omitempty"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	PhotoType    int    `json:"phototype"`  // 1=JPEG, 2=GIF, 3=PNG, 4=BMP
	UploadTime   int64  `json:"uploadtime"` // 上传时间
	ShootTime    int64  `json:"shoottime"`  // 拍摄时间
	RawShootTime int64  `json:"rawshoottime,omitempty"`
	CommentNum   int    `json:"comment_num"`
	Forum        int    `json:"forum"` // 点赞数
}

// Time 返回上传时间
func (p *Photo) Time() time.Time {
	return time.Unix(p.UploadTime, 0)
}

// PhotoList 相片列表响应
type PhotoList struct {
	Total int     `json:"total"`
	Items []Photo `json:"items"`
}

// ──────────────────────────────────────────
// Video 视频
// ──────────────────────────────────────────

// Video 视频条目
type Video struct {
	TID        string `json:"tid"`
	Title      string `json:"title,omitempty"`
	Desc       string `json:"desc,omitempty"`
	URL        string `json:"url,omitempty"`         // 播放地址
	PreviewURL string `json:"preview_url,omitempty"` // 封面/预览图
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Duration   int    `json:"duration"`
	UploadTime int64  `json:"upload_time"`
	CommentNum int    `json:"comment_num"`
}

// Time 返回上传时间
func (v *Video) Time() time.Time {
	return time.Unix(v.UploadTime, 0)
}

// VideoList 视频列表响应
type VideoList struct {
	Total int     `json:"total"`
	Items []Video `json:"items"`
}

// ──────────────────────────────────────────
// Favorite 收藏
// ──────────────────────────────────────────

// Favorite 收藏条目
type Favorite struct {
	ID         int64    `json:"id"`
	Type       int      `json:"type"` // 1=网页, 2=照片, 3=日志, 4=相册, 5=说说, 6=文本, 7=分享
	Title      string   `json:"title,omitempty"`
	Abstract   string   `json:"abstract,omitempty"`
	URL        string   `json:"url,omitempty"` // 原始链接
	CreateTime int64    `json:"create_time"`
	OwnerUIN   int64    `json:"owner_uin,omitempty"`
	OwnerName  string   `json:"owner_name,omitempty"`
	Images     []string `json:"images,omitempty"` // 配图列表
}

// TypeName 返回收藏类型名称
func (f *Favorite) TypeName() string {
	names := map[int]string{
		1: "网页", 2: "照片", 3: "日志",
		4: "相册", 5: "说说", 6: "文本", 7: "分享",
	}
	if n, ok := names[f.Type]; ok {
		return n
	}
	return "未知"
}

// Time 返回收藏时间
func (f *Favorite) Time() time.Time {
	return time.Unix(f.CreateTime, 0)
}

// FavoriteList 收藏列表响应
type FavoriteList struct {
	Total int        `json:"total"`
	Items []Favorite `json:"items"`
}

// ──────────────────────────────────────────
// Share 分享
// ──────────────────────────────────────────

// Share 分享条目
type Share struct {
	ID         string   `json:"id"`
	UIN        int64    `json:"uin"`
	Nickname   string   `json:"nickname,omitempty"`
	Type       int      `json:"type"` // 1=日志, 2=相册, 3=照片, 4=网页, 5=视频, 18=音乐
	Title      string   `json:"title,omitempty"`
	Desc       string   `json:"desc,omitempty"`      // 分享说明
	ShareURL   string   `json:"share_url,omitempty"` // 分享链接
	SourceName string   `json:"source_name,omitempty"`
	SourceURL  string   `json:"source_url,omitempty"`
	ShareTime  int64    `json:"share_time"`
	ShareCount int      `json:"share_count"` // 转发数
	CommentNum int      `json:"comment_num"`
	LikeNum    int      `json:"like_num"`
	Images     []string `json:"images,omitempty"`
}

// TypeName 返回分享类型名称
func (s *Share) TypeName() string {
	names := map[int]string{
		1: "日志", 2: "相册", 3: "照片", 4: "网页",
		5: "视频", 10: "商品", 13: "新闻", 17: "微博", 18: "音乐",
	}
	if n, ok := names[s.Type]; ok {
		return n
	}
	return "其他"
}

// Time 返回分享时间
func (s *Share) Time() time.Time {
	return time.Unix(s.ShareTime, 0)
}

// ShareList 分享列表响应
type ShareList struct {
	Total int     `json:"total"`
	Items []Share `json:"items"`
}

// ──────────────────────────────────────────
// LikeInfo 点赞信息
// ──────────────────────────────────────────

// LikeInfo 点赞统计
type LikeInfo struct {
	TotalCount int     `json:"total_count"`
	Items      []Liker `json:"items"`
}

// Liker 点赞人
type Liker struct {
	UIN      int64  `json:"uin"`
	Nickname string `json:"nickname"`
	Gender   int    `json:"gender"`
	Time     int64  `json:"time,omitempty"`
}

// ──────────────────────────────────────────
// Diary 私密日记
// ──────────────────────────────────────────

// Diary 私密日记条目
type Diary struct {
	DiaryID    string `json:"diaryid"`
	Title      string `json:"title"`
	Summary    string `json:"summary,omitempty"`
	Content    string `json:"content,omitempty"` // 详情才有
	CreateTime int64  `json:"create_time"`
}

// Time 返回创建时间
func (d *Diary) Time() time.Time {
	return time.Unix(d.CreateTime, 0)
}

// DiaryList 私密日记列表响应
type DiaryList struct {
	Total int     `json:"total"`
	Items []Diary `json:"items"`
}

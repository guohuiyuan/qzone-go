package qzone

// ──────────────────────────────────────────
// QQ 空间 REST API URLs
// ──────────────────────────────────────────

const (
	// ── 用户 ──
	// 空间概览，可用于判断权限
	userOverviewURL = "https://user.qzone.qq.com/proxy/domain/r.qzone.qq.com/cgi-bin/main_page_cgi"
	// 用户详细信息
	userInfoURL = "https://user.qzone.qq.com/proxy/domain/base.qzone.qq.com/cgi-bin/user/cgi_userinfo_get_all"
	// 用户名片（昵称、备注、亲密度、共同好友、性别等）
	userCardURL = "https://h5.qzone.qq.com/proxy/domain/r.qzone.qq.com/cgi-bin/user/cgi_personal_card"

	// ── 日志 ──
	blogsListURL     = "https://user.qzone.qq.com/proxy/domain/b.qzone.qq.com/cgi-bin/blognew/get_abs"
	blogsInfoURL     = "https://user.qzone.qq.com/proxy/domain/b.qzone.qq.com/cgi-bin/blognew/blog_output_data"
	blogsCommentsURL = "https://user.qzone.qq.com/proxy/domain/b.qzone.qq.com/cgi-bin/blognew/get_comment_list"
	blogsReadCntURL  = "https://user.qzone.qq.com/proxy/domain/b.qzone.qq.com/cgi-bin/blognew/get_count"

	// ── 私密日志 ──
	diaryListURL = "https://user.qzone.qq.com/proxy/domain/b.qzone.qq.com/cgi-bin/privateblog/privateblog_get_titlelist"
	diaryInfoURL = "https://user.qzone.qq.com/proxy/domain/b.qzone.qq.com/cgi-bin/privateblog/privateblog_output_data"

	// ── 好友 ──
	friendsListURL    = "https://user.qzone.qq.com/proxy/domain/r.qzone.qq.com/cgi-bin/tfriend/friend_show_qqfriends.cgi"
	friendshipInfoURL = "https://user.qzone.qq.com/proxy/domain/r.qzone.qq.com/cgi-bin/friendship/cgi_friendship"
	specialCareURL    = "https://user.qzone.qq.com/proxy/domain/r.qzone.qq.com/cgi-bin/tfriend/specialcare_get.cgi"

	// ── 留言板 ──
	boardListURL = "https://user.qzone.qq.com/proxy/domain/m.qzone.qq.com/cgi-bin/new/get_msgb"

	// ── 相册 & 相片 ──
	albumListURL     = "https://user.qzone.qq.com/proxy/domain/photo.qzone.qq.com/fcgi-bin/fcg_list_album_v3"
	photoListURL     = "https://user.qzone.qq.com/proxy/domain/photo.qzone.qq.com/fcgi-bin/cgi_list_photo"
	photoInfoURL     = "https://user.qzone.qq.com/proxy/domain/photo.qzone.qq.com/fcgi-bin/cgi_floatview_photo_list_v2"
	photoCommentsURL = "https://user.qzone.qq.com/proxy/domain/app.photo.qzone.qq.com/cgi-bin/app/cgi_pcomment_xml_v2"

	// ── 视频 ──
	videoListURL = "https://user.qzone.qq.com/proxy/domain/taotao.qq.com/cgi-bin/video_get_data"

	// ── 收藏 ──
	favoriteListURL = "https://user.qzone.qq.com/proxy/domain/fav.qzone.qq.com/cgi-bin/get_fav_list"

	// ── 分享 ──
	shareListURL     = "https://user.qzone.qq.com/p/h5/pc/api/sns.qzone.qq.com/cgi-bin/qzshare/cgi_qzsharegetmylistbytype"
	shareCommentsURL = "https://sns.qzone.qq.com/cgi-bin/qzshare/cgi_qzshareget_comment"

	// ── 点赞 ──
	likeCountURL = "https://user.qzone.qq.com/proxy/domain/r.qzone.qq.com/cgi-bin/user/qz_opcnt2"
	likeListURL  = "https://user.qzone.qq.com/proxy/domain/users.qzone.qq.com/cgi-bin/likes/get_like_list_app"

	// ── 说说扩展 ──
	// 说说配图（超过9张后单独获取）
	msgImagesURL = "https://user.qzone.qq.com/proxy/domain/taotao.qq.com/cgi-bin/emotion_cgi_get_pics_v6"
	// 说说/视频评论列表
	msgCommentsURL = "https://user.qzone.qq.com/proxy/domain/taotao.qzone.qq.com/cgi-bin/emotion_cgi_getcmtreply_v6"

	// ── 访客扩展 ──
	// 单条说说/日志/相册的浏览记录
	visitorSingleURL = "https://user.qzone.qq.com/proxy/domain/g.qzone.qq.com/cgi-bin/friendshow/cgi_get_visitor_single"
	// 相册浏览记录
	visitorSimpleURL = "https://user.qzone.qq.com/proxy/domain/g.qzone.qq.com/cgi-bin/friendshow/cgi_get_visitor_simple"
)

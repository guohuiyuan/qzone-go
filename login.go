package qzone

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	ptqrshowURL  = "https://ssl.ptlogin2.qq.com/ptqrshow?appid=549000912&e=2&l=M&s=3&d=72&v=4&t=0.31232733520361844&daid=5&pt_3rd_aid=0"
	ptqrloginURL = "https://xui.ptlogin2.qq.com/ssl/ptqrlogin?u1=https://qzs.qq.com/qzone/v5/loginsucc.html?para=izone&ptqrtoken=%s&ptredirect=0&h=1&t=1&g=1&from_ui=1&ptlang=2052&action=0-0-1656992258324&js_ver=22070111&js_type=1&login_sig=&pt_uistyle=40&aid=549000912&daid=5&has_onekey=1&&o1vId=1e61428d61cb5015701ad73d5fb59f73"
	checkSigURL  = "https://ptlogin2.qzone.qq.com/check_sig?pttype=1&uin=%s&service=ptqrlogin&nodirect=1&ptsigx=%s&s_url=https://qzs.qq.com/qzone/v5/loginsucc.html?para=izone&f_url=&ptlang=2052&ptredirect=100&aid=549000912&daid=5&j_later=0&low_login_hour=0&regmaster=0&pt_login_type=3&pt_aid=0&pt_aaid=16&pt_light=0&pt_3rd_aid=0"
)

// noRedirectClient 不跟随 302 的 HTTP Client
func noRedirectClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// GetQRCode 获取登录二维码
//
// 返回的 QRCode 包含 PNG 图片数据和后续轮询所需的 token
func GetQRCode() (*QRCode, error) {
	client := noRedirectClient()
	req, err := http.NewRequest(http.MethodGet, ptqrshowURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var qrsig string
	for _, c := range resp.Cookies() {
		if c.Name == "qrsig" {
			qrsig = c.Value
			break
		}
	}
	if qrsig == "" {
		return nil, fmt.Errorf("qrsig not found in response cookies")
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &QRCode{
		Image:     data,
		QRSig:     qrsig,
		PTQRToken: computeGTK(qrsig, 0),
	}, nil
}

// PollQRLogin 轮询二维码登录状态
//
// 返回值:
//   - state: 当前登录状态
//   - cookie: 登录成功时的完整 cookie（仅 LoginSuccess 时非空）
//   - err: 网络等异常错误
func PollQRLogin(qr *QRCode) (state LoginState, cookie string, err error) {
	client := noRedirectClient()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf(ptqrloginURL, qr.PTQRToken), nil)
	if err != nil {
		return LoginError, "", err
	}
	req.Header.Set("Cookie", "qrsig="+qr.QRSig)

	resp, err := client.Do(req)
	if err != nil {
		return LoginError, "", err
	}
	defer resp.Body.Close()

	// 从请求收集 cookie
	var ptCookie string
	for _, c := range resp.Cookies() {
		if c.Value != "" {
			ptCookie += c.Name + "=" + c.Value + ";"
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return LoginError, "", err
	}
	text := string(body)

	switch {
	case strings.Contains(text, "二维码已失效"):
		return LoginExpired, "", nil
	case strings.Contains(text, "二维码认证中") || strings.Contains(text, "已扫描"):
		return LoginScanned, "", nil
	case strings.Contains(text, "登录成功"):
		// 从响应中提取 redirect URL
		dealedText := strings.ReplaceAll(text, "'", "")
		parts := strings.Split(dealedText, ",")
		if len(parts) < 3 {
			return LoginError, "", fmt.Errorf("unexpected login response format")
		}
		redirectURL := parts[2]

		// 执行 redirect 获取最终 cookie
		redirectCookie, err := loginRedirect(redirectURL)
		if err != nil {
			return LoginError, "", err
		}

		return LoginSuccess, ptCookie + redirectCookie, nil
	default:
		return LoginWaiting, "", nil
	}
}

// loginRedirect 登录成功后的重定向以获取完整 cookie
func loginRedirect(redirectURL string) (string, error) {
	client := noRedirectClient()
	u, err := url.Parse(redirectURL)
	if err != nil {
		return "", err
	}
	values := u.Query()
	uin := values.Get("uin")
	ptsigx := values.Get("ptsigx")
	if uin == "" || ptsigx == "" {
		return "", fmt.Errorf("missing uin or ptsigx in redirect URL")
	}

	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf(checkSigURL, uin, ptsigx), nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var cookie string
	for _, c := range resp.Cookies() {
		if c.Value != "" {
			cookie += c.Name + "=" + c.Value + ";"
		}
	}
	return cookie, nil
}

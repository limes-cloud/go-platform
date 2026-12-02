// Package probe 实现外部账号登录态探测。
package probe

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

const (
	baiduQRCodeURL   = "https://passport.baidu.com/v2/api/getqrcode?lp=pc&qrloginfrom=pc"
	baiduQRChannel   = "https://passport.baidu.com/channel/unicast"
	baiduQRLoginURL  = "https://passport.baidu.com/v3/login/main/qrbdusslogin"
	baiduQRAuthURL   = "https://passport.baidu.com/v3/login/api/auth/"
	baiduLoginInfo   = "https://zhidao.baidu.com/api/loginInfo"
	baiduUserAgent   = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/151.0.0.0 Safari/537.36"
	baiduQRMaxCookie = 8192
)

// Baidu 百度账号登录态和二维码登录客户端。
type Baidu struct {
	client *http.Client
}

// NewBaidu 创建百度账号客户端。
func NewBaidu() *Baidu {
	return &Baidu{client: newBaiduHTTPClient(15 * time.Second)}
}

type loginInfo struct {
	IsLogin int    `json:"isLogin"`
	UserID  uint64 `json:"userId"`
	Name    string `json:"userName"`
	Stoken  string `json:"stoken"`
}

// Probe 检查百度账号 Cookie 是否有效。
func (b *Baidu) Probe(
	ctx core.Context,
	platform, token string,
) (*types.AccountProbeResult, error) {
	if platform != "baidu" {
		return nil, fmt.Errorf("unsupported platform %q", platform)
	}
	info, err := b.loginInfo(ctx, token)
	if err != nil {
		return nil, err
	}
	if info.IsLogin != 1 {
		return &types.AccountProbeResult{
			Valid: false, Status: -1, Reason: "百度账号未登录或 token 已失效",
		}, nil
	}
	return &types.AccountProbeResult{
		Valid: true, Status: 1, UserID: strconv.FormatUint(info.UserID, 10), Name: info.Name,
	}, nil
}

func (b *Baidu) loginInfo(ctx core.Context, token string) (*loginInfo, error) {
	req, err := http.NewRequestWithContext(
		ctx.Ctx(),
		http.MethodGet,
		baiduLoginInfo+"?t="+strconv.FormatInt(time.Now().UnixMilli(), 10),
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", token)
	setBaiduHeaders(req, "https://zhidao.baidu.com/")
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := requireOK(resp, "probe"); err != nil {
		return nil, err
	}
	var info loginInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

// Create 创建百度二维码登录会话。
func (b *Baidu) Create(ctx core.Context, platform string) (*types.QRCode, error) {
	if platform != "baidu" {
		return nil, fmt.Errorf("unsupported platform %q", platform)
	}
	req, err := http.NewRequestWithContext(ctx.Ctx(), http.MethodGet, baiduQRCodeURL, nil)
	if err != nil {
		return nil, err
	}
	setBaiduHeaders(req, "https://passport.baidu.com/")
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("baidu qr: get qrcode status=%d", resp.StatusCode)
	}
	var qrReply struct {
		Errno  int    `json:"errno"`
		Sign   string `json:"sign"`
		ImgURL string `json:"imgurl"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&qrReply); err != nil {
		return nil, err
	}
	if qrReply.Errno != 0 || qrReply.Sign == "" || qrReply.ImgURL == "" {
		return nil, fmt.Errorf("baidu qr: get qrcode errno=%d", qrReply.Errno)
	}
	imageURL := qrReply.ImgURL
	if strings.HasPrefix(imageURL, "//") {
		imageURL = "https:" + imageURL
	} else if !strings.Contains(imageURL, "://") {
		imageURL = "https://" + imageURL
	}
	parsedImageURL, err := url.Parse(imageURL)
	if err != nil {
		return nil, fmt.Errorf("baidu qr: invalid image URL: %w", err)
	}
	if err := validateBaiduURL(parsedImageURL); err != nil {
		return nil, fmt.Errorf("baidu qr: unsafe image URL: %w", err)
	}
	cookies := make(map[string]string)
	for _, cookie := range resp.Cookies() {
		cookies[cookie.Name] = cookie.Value
	}
	seedCookie := serializeCookies(cookies)
	imageReq, err := http.NewRequestWithContext(ctx.Ctx(), http.MethodGet, parsedImageURL.String(), nil)
	if err != nil {
		return nil, err
	}
	setBaiduHeaders(imageReq, "https://passport.baidu.com/")
	if seedCookie != "" {
		imageReq.Header.Set("Cookie", seedCookie)
	}
	imageResp, err := b.client.Do(imageReq)
	if err != nil {
		return nil, err
	}
	defer func() { _ = imageResp.Body.Close() }()
	if err := requireOK(imageResp, "get qrcode image"); err != nil {
		return nil, err
	}
	image, err := io.ReadAll(io.LimitReader(imageResp.Body, 1<<20+1))
	if err != nil {
		return nil, err
	}
	if len(image) == 0 || len(image) > 1<<20 {
		return nil, errors.New("baidu qr: invalid image")
	}
	if !strings.HasPrefix(imageResp.Header.Get("Content-Type"), "image/") &&
		!bytes.HasPrefix(image, []byte("\x89PNG")) {
		return nil, errors.New("baidu qr: response is not an image")
	}
	return &types.QRCode{
		Sign: qrReply.Sign, Image: image, SeedToken: seedCookie,
		ExpiresAt: time.Now().Add(3 * time.Minute).Unix(),
	}, nil
}

// Poll 查询百度二维码登录状态。
func (b *Baidu) Poll(
	ctx core.Context,
	platform, sign, seedToken string,
) (*types.QRStatus, error) {
	if platform != "baidu" {
		return nil, fmt.Errorf("unsupported platform %q", platform)
	}
	pollCtx, cancel := context.WithTimeout(ctx.Ctx(), 2500*time.Millisecond)
	defer cancel()
	query := url.Values{}
	query.Set("channel_id", sign)
	query.Set("t", strconv.FormatInt(time.Now().UnixMilli(), 10))
	req, err := http.NewRequestWithContext(pollCtx, http.MethodGet, baiduQRChannel+"?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	setBaiduHeaders(req, "https://passport.baidu.com/")
	if seedToken != "" {
		req.Header.Set("Cookie", seedToken)
	}
	resp, err := b.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &types.QRStatus{State: "pending"}, nil
		}
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := requireOK(resp, "poll qrcode"); err != nil {
		return nil, err
	}
	var reply struct {
		Errno    int             `json:"errno"`
		ChannelV json.RawMessage `json:"channel_v"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&reply); err != nil {
		return nil, err
	}
	switch reply.Errno {
	case 1:
		return &types.QRStatus{State: "pending"}, nil
	case 2:
		return &types.QRStatus{State: "expired"}, nil
	case 0:
		payload, ok := decodeChannelPayload(reply.ChannelV)
		if !ok {
			return &types.QRStatus{State: "pending"}, nil
		}
		if payload.V != "" {
			return &types.QRStatus{State: "confirmed", Credential: payload.V}, nil
		}
		if payload.Status == 1 {
			return &types.QRStatus{State: "scanned"}, nil
		}
		return &types.QRStatus{State: "pending"}, nil
	default:
		return nil, fmt.Errorf("baidu qr: poll errno=%d", reply.Errno)
	}
}

// Complete 完成百度二维码登录并返回 Cookie。
func (b *Baidu) Complete(
	ctx core.Context,
	platform, seedToken, credential string,
) (string, error) {
	if platform != "baidu" {
		return "", fmt.Errorf("unsupported platform %q", platform)
	}
	if strings.TrimSpace(credential) == "" {
		return "", errors.New("baidu qr: empty credential")
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return "", err
	}
	seed, _ := url.Parse("https://passport.baidu.com/")
	for name, value := range parseCookieHeader(seedToken) {
		if name == "STOKEN" || name == "PANPSC" || name == "PCSESSID" || name == "BDCLND" {
			continue
		}
		jar.SetCookies(seed, []*http.Cookie{{
			Name: name, Value: value, Domain: ".baidu.com", Path: "/",
		}})
	}
	jar.SetCookies(seed, []*http.Cookie{
		{Name: "BDUSS", Value: credential, Domain: ".baidu.com", Path: "/"},
		{Name: "BDUSS_BFESS", Value: credential, Domain: ".baidu.com", Path: "/"},
	})
	client := newBaiduHTTPClient(10 * time.Second)
	client.Jar = jar
	now := time.Now()
	query := url.Values{}
	query.Set("v", strconv.FormatInt(now.UnixMilli(), 10))
	query.Set("bduss", credential)
	query.Set("loginVersion", "v4")
	query.Set("qrcode", "1")
	query.Set("tpl", "netdisk")
	query.Set("apiver", "v3")
	query.Set("tt", strconv.FormatInt(now.UnixMilli(), 10))
	query.Set("time", strconv.FormatInt(now.Unix(), 10))
	query.Set("alg", "v3")
	query.Set("callback", fmt.Sprintf("qr_login_%d", now.UnixMilli()))
	req, err := http.NewRequestWithContext(ctx.Ctx(), http.MethodGet, baiduQRLoginURL+"?"+query.Encode(), nil)
	if err != nil {
		return "", err
	}
	setBaiduHeaders(req, "https://passport.baidu.com/")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	if err := requireOK(resp, "complete qrcode login"); err != nil {
		_ = resp.Body.Close()
		return "", err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()

	authQuery := url.Values{}
	authQuery.Set("return_type", "5")
	authQuery.Set("tpl", "netdisk")
	authQuery.Set("u", "https://pan.baidu.com/disk/main")
	authReq, err := http.NewRequestWithContext(
		ctx.Ctx(),
		http.MethodGet,
		baiduQRAuthURL+"?"+authQuery.Encode(),
		nil,
	)
	if err != nil {
		return "", err
	}
	setBaiduHeaders(authReq, "https://passport.baidu.com/")
	authResp, err := client.Do(authReq)
	if err != nil {
		return "", fmt.Errorf("baidu qr: complete auth redirect: %w", err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(authResp.Body, 64<<10))
	_ = authResp.Body.Close()
	if authResp.Request != nil && authResp.Request.URL != nil {
		finalURL := authResp.Request.URL
		if strings.EqualFold(finalURL.Hostname(), "passport.baidu.com") &&
			strings.Contains(strings.ToLower(finalURL.Path), "login") {
			return "", errors.New("baidu qr: passport login was not completed")
		}
	}

	validatedCookie := cookieHeaderFromJar(client.Jar)
	if strings.TrimSpace(parseCookieHeader(validatedCookie)["BDUSS"]) == "" {
		return "", errors.New("baidu qr: validated cookie is missing BDUSS")
	}
	completeClient := &Baidu{client: client}
	info, err := completeClient.loginInfo(ctx, validatedCookie)
	if err != nil {
		return "", fmt.Errorf("baidu qr: validate login info: %w", err)
	}
	if info.IsLogin != 1 {
		return "", errors.New("baidu qr: login info is not authenticated")
	}

	cookies := parseCookieHeader(validatedCookie)
	if strings.TrimSpace(cookies["STOKEN"]) == "" {
		cookies["STOKEN"] = strings.TrimSpace(info.Stoken)
	}
	token := serializeCookies(cookies)
	if len(token) > baiduQRMaxCookie {
		return "", errors.New("baidu qr: cookie exceeds size limit")
	}
	if strings.ContainsAny(token, "\r\n") {
		return "", errors.New("baidu qr: cookie contains invalid characters")
	}
	finalInfo, err := b.loginInfo(ctx, token)
	if err != nil {
		return "", fmt.Errorf("baidu qr: validate serialized cookie: %w", err)
	}
	if finalInfo.IsLogin != 1 {
		return "", errors.New("baidu qr: serialized cookie is not authenticated")
	}
	return token, nil
}

func validateBaiduURL(target *url.URL) error {
	if target == nil {
		return errors.New("URL is nil")
	}
	if target.Scheme != "https" {
		return fmt.Errorf("unsupported scheme %q", target.Scheme)
	}
	if target.User != nil {
		return errors.New("URL must not contain user information")
	}
	if port := target.Port(); port != "" && port != "443" {
		return fmt.Errorf("unsupported port %q", port)
	}
	host := strings.ToLower(target.Hostname())
	if host != "baidu.com" && !strings.HasSuffix(host, ".baidu.com") {
		return fmt.Errorf("untrusted host %q", host)
	}
	return nil
}

func newBaiduHTTPClient(timeout time.Duration) *http.Client {
	client := &http.Client{Timeout: timeout}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("baidu request redirected too many times")
		}
		return validateBaiduURL(req.URL)
	}
	return client
}

func setBaiduHeaders(req *http.Request, referer string) {
	req.Header.Set("User-Agent", baiduUserAgent)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", referer)
}

func requireOK(resp *http.Response, operation string) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	return fmt.Errorf("baidu %s status=%d", operation, resp.StatusCode)
}

type channelPayload struct {
	Status int    `json:"status"`
	V      string `json:"v"`
}

func decodeChannelPayload(raw json.RawMessage) (*channelPayload, bool) {
	if len(raw) == 0 {
		return nil, false
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		text = string(raw)
	}
	var payload channelPayload
	if json.Unmarshal([]byte(text), &payload) != nil {
		return nil, false
	}
	return &payload, true
}

func serializeCookies(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key, value := range values {
		if key != "" && value != "" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+values[key])
	}
	return strings.Join(parts, "; ")
}

func parseCookieHeader(raw string) map[string]string {
	values := make(map[string]string)
	for _, part := range strings.Split(raw, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok && name != "" {
			values[name] = value
		}
	}
	return values
}

func cookieHeaderFromJar(jar http.CookieJar) string {
	return serializeCookies(jarCookies(jar, "https://zhidao.baidu.com/"))
}

func jarCookies(jar http.CookieJar, rawURL string) map[string]string {
	target, err := url.Parse(rawURL)
	if err != nil || jar == nil {
		return map[string]string{}
	}
	selected := make(map[string]*http.Cookie)
	for _, cookie := range jar.Cookies(target) {
		if cookie.Name == "" || cookie.Value == "" {
			continue
		}
		current := selected[cookie.Name]
		if current == nil || jarCookieMoreSpecific(cookie, current, target.Hostname()) {
			selected[cookie.Name] = cookie
		}
	}
	values := make(map[string]string, len(selected))
	for name, cookie := range selected {
		values[name] = cookie.Value
	}
	return values
}

func jarCookieMoreSpecific(candidate, current *http.Cookie, host string) bool {
	candidateScore := jarCookieDomainScore(candidate.Domain, host)
	currentScore := jarCookieDomainScore(current.Domain, host)
	if candidateScore != currentScore {
		return candidateScore > currentScore
	}
	return len(candidate.Path) > len(current.Path)
}

func jarCookieDomainScore(domain, host string) int {
	domain = strings.TrimPrefix(strings.TrimSpace(domain), ".")
	switch {
	case domain == "":
		return 1
	case strings.EqualFold(domain, host):
		return 3
	case strings.HasSuffix(strings.ToLower(host), "."+strings.ToLower(domain)):
		return 2
	default:
		return 1
	}
}

// ImageDataURL 将二维码图片编码为 data URL。
func ImageDataURL(image []byte) string {
	contentType := http.DetectContentType(image)
	if !strings.HasPrefix(contentType, "image/") {
		contentType = "image/png"
	}
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(image)
}

var _ repository.AccountProbe = (*Baidu)(nil)
var _ repository.AccountQRClient = (*Baidu)(nil)

package tieba

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/limes-cloud/amei/internal/types"
)

const (
	defaultWebBaseURL   = "https://tieba.baidu.com"
	defaultAppBaseURL   = "https://tiebac.baidu.com"
	defaultClientVer    = "12.52.1.0"
	defaultPostVersion  = "7.2.0.0"
	defaultChunkSize    = 512_000
	defaultMaxImageSize = 5 * 1024 * 1024
	defaultPublishGap   = 2 * time.Second
)

// Config Tieba Client 配置。
type Config struct {
	HTTPClient   *http.Client  // 自定义 HTTP 客户端
	Timeout      time.Duration // 默认请求超时
	WebBaseURL   string        // Web 接口基础地址
	AppBaseURL   string        // App 接口基础地址
	ClientID     string        // 稳定客户端 ID
	CUID         string        // 稳定 CUID
	Model        string        // 设备型号
	OSVersion    string        // 系统版本
	UserAgent    string        // User-Agent
	ChunkSize    int           // 图片分片大小
	MaxImageSize int64         // 单图大小上限
	PublishGap   time.Duration // 同账号发布最小间隔
}

// Option 修改 Tieba Client 配置。
type Option func(*Config)

// WithHTTPClient 设置自定义 HTTP 客户端。
func WithHTTPClient(client *http.Client) Option {
	return func(config *Config) {
		config.HTTPClient = client
	}
}

// WithTimeout 设置请求超时。
func WithTimeout(timeout time.Duration) Option {
	return func(config *Config) {
		config.Timeout = timeout
	}
}

// WithBaseURLs 设置 Web 和 App 接口基础地址。
func WithBaseURLs(webBaseURL, appBaseURL string) Option {
	return func(config *Config) {
		config.WebBaseURL = strings.TrimRight(webBaseURL, "/")
		config.AppBaseURL = strings.TrimRight(appBaseURL, "/")
	}
}

// WithStableProfile 设置稳定客户端 ID 和 CUID。
func WithStableProfile(clientID, cuid string) Option {
	return func(config *Config) {
		config.ClientID = clientID
		config.CUID = cuid
	}
}

// WithDeviceProfile 设置设备型号和系统版本。
func WithDeviceProfile(model, osVersion string) Option {
	return func(config *Config) {
		config.Model = model
		config.OSVersion = osVersion
	}
}

// WithUploadLimits 设置图片分片大小和单图大小上限。
func WithUploadLimits(chunkSize int, maxImageSize int64) Option {
	return func(config *Config) {
		config.ChunkSize = chunkSize
		config.MaxImageSize = maxImageSize
	}
}

// WithPublishGap 设置同账号发布最小间隔。
func WithPublishGap(gap time.Duration) Option {
	return func(config *Config) {
		config.PublishGap = gap
	}
}

type profile struct {
	BDUSS      string
	STOKEN     string
	Cookie     string
	ClientID   string
	CUID       string
	CUIDGalaxy string
	Model      string
	OSVersion  string
}

// Session Tieba 登录会话。
type Session struct {
	UserID string // 平台用户 ID
	TBS    string // 发帖校验 token
}

// Client 提供 Tieba HTTP 协议和内容发布能力。
type Client struct {
	httpClient *http.Client
	profile    profile
	config     Config

	mu      sync.Mutex
	session *Session
	forums  map[string]string
}

// NewClient 使用 Cookie 创建 Tieba Client。
func NewClient(cookie string, options ...Option) (*Client, error) {
	config := Config{
		Timeout:      2 * time.Minute,
		WebBaseURL:   defaultWebBaseURL,
		AppBaseURL:   defaultAppBaseURL,
		Model:        "SM-G988N",
		OSVersion:    "9",
		UserAgent:    "bdtb for Android " + defaultClientVer,
		ChunkSize:    defaultChunkSize,
		MaxImageSize: defaultMaxImageSize,
		PublishGap:   defaultPublishGap,
	}
	for _, option := range options {
		option(&config)
	}
	if config.HTTPClient == nil {
		config.HTTPClient = &http.Client{Timeout: config.Timeout}
	}
	if config.ChunkSize <= 0 {
		return nil, errors.New("chunk size must be positive")
	}
	if config.MaxImageSize <= 0 {
		return nil, errors.New("max image size must be positive")
	}
	if config.PublishGap < 0 {
		return nil, errors.New("publish gap must not be negative")
	}

	account, err := newProfile(cookie, config)
	if err != nil {
		return nil, err
	}
	return &Client{
		httpClient: config.HTTPClient,
		profile:    account,
		config:     config,
		forums:     make(map[string]string),
	}, nil
}

func newProfile(cookie string, config Config) (profile, error) {
	values := parseCookie(cookie)
	bduss := values.Get("BDUSS")
	if bduss == "" {
		return profile{}, errors.New("cookie is missing BDUSS")
	}

	sum := sha256.Sum256([]byte(bduss))
	stableID := strings.ToUpper(hex.EncodeToString(sum[:16]))
	cuid := config.CUID
	if cuid == "" {
		cuid = stableID
	}
	clientID := config.ClientID
	if clientID == "" {
		clientID = fmt.Sprintf(
			"wappc_%d_%03d",
			1_780_000_000_000+int64(sum[16])*1_000,
			int(sum[17])*3,
		)
	}

	return profile{
		BDUSS:      bduss,
		STOKEN:     values.Get("STOKEN"),
		Cookie:     mergeCookieHeader(cookie, cuid),
		ClientID:   clientID,
		CUID:       cuid,
		CUIDGalaxy: cuid,
		Model:      config.Model,
		OSVersion:  config.OSVersion,
	}, nil
}

func mergeCookieHeader(cookie, cuid string) string {
	parts := []string{strings.TrimSpace(strings.TrimSuffix(cookie, ";"))}
	values := parseCookie(cookie)
	if values.Get("CUID") == "" {
		parts = append(parts, "CUID="+cuid)
	}
	if values.Get("ka") == "" {
		parts = append(parts, "ka=open")
	}
	return strings.Join(parts, "; ")
}

func parseCookie(cookie string) url.Values {
	values := make(url.Values)
	for _, part := range strings.Split(cookie, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok || name == "" {
			continue
		}
		values.Set(strings.TrimSpace(name), strings.TrimSpace(value))
	}
	return values
}

// Session 获取或复用 Tieba 登录会话。
func (c *Client) Session(ctx context.Context) (*Session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != nil {
		return c.session, nil
	}

	session, err := c.login(ctx)
	if err != nil {
		return nil, err
	}
	c.session = &session
	return c.session, nil
}

// RefreshSession 清除并重新获取登录会话。
func (c *Client) RefreshSession(ctx context.Context) (*Session, error) {
	c.mu.Lock()
	c.session = nil
	c.mu.Unlock()
	return c.Session(ctx)
}

func (c *Client) login(ctx context.Context) (Session, error) {
	fields := make(url.Values)
	fields.Set("_client_version", defaultClientVer)
	fields.Set("bdusstoken", c.profile.BDUSS)
	signValues(fields)

	var response map[string]json.RawMessage
	if err := c.postForm(ctx, c.config.AppBaseURL+"/c/s/login", fields, &response); err != nil {
		return Session{}, err
	}
	if err := responseError(response); err != nil {
		return Session{}, err
	}
	tbs := nestedString(response, "anti", "tbs")
	if tbs == "" {
		return Session{}, errors.New("tieba login response is missing anti.tbs")
	}
	return Session{
		UserID: nestedString(response, "user", "id"),
		TBS:    tbs,
	}, nil
}

// ForumID 查询贴吧对应的 fid。
func (c *Client) ForumID(ctx context.Context, forum string) (string, error) {
	forum = strings.TrimSuffix(strings.TrimSpace(forum), "吧")
	if forum == "" {
		return "", errors.New("forum is required")
	}

	c.mu.Lock()
	if fid := c.forums[forum]; fid != "" {
		c.mu.Unlock()
		return fid, nil
	}
	c.mu.Unlock()

	endpoint := c.config.WebBaseURL +
		"/f/commit/share/fnameShareApi?ie=utf-8&fname=" + url.QueryEscape(forum)
	var response struct {
		No    int             `json:"no"`
		Error string          `json:"error"`
		Data  json.RawMessage `json:"data"`
	}
	if err := c.getJSON(ctx, endpoint, &response); err != nil {
		return "", err
	}
	if response.No != 0 {
		return "", fmt.Errorf("fetch fid: %s", response.Error)
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(response.Data, &data); err != nil {
		return "", fmt.Errorf("decode fid: %w", err)
	}
	fid, err := rawString(data["fid"])
	if err != nil || fid == "" {
		return "", errors.New("forum did not return fid")
	}

	c.mu.Lock()
	c.forums[forum] = fid
	c.mu.Unlock()
	return fid, nil
}

func (c *Client) getJSON(ctx context.Context, endpoint string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	c.setHeaders(req)
	return c.doJSON(req, target)
}

func (c *Client) postForm(
	ctx context.Context,
	endpoint string,
	values url.Values,
	target any,
) error {
	req, err := newFormRequest(ctx, endpoint, values)
	if err != nil {
		return err
	}
	c.setHeaders(req)
	return c.doJSON(req, target)
}

func newFormRequest(ctx context.Context, endpoint string, values url.Values) (*http.Request, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req, nil
}

func (c *Client) doJSON(req *http.Request, target any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tieba HTTP %d: %s", resp.StatusCode, safePreview(body))
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("tieba returned non-JSON response: %s", safePreview(body))
	}
	return nil
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("User-Agent", c.config.UserAgent)
	req.Header.Set("Cookie", c.profile.Cookie)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Charset", "UTF-8")
	req.Header.Set("client_type", "2")
	req.Header.Set("cuid", c.profile.CUID)
	req.Header.Set("cuid_galaxy2", c.profile.CUIDGalaxy)
	req.Header.Set("cuid_gid", "")
}

func (c *Client) commonParams(clientVersion, from string) url.Values {
	values := make(url.Values)
	values.Set("BDUSS", c.profile.BDUSS)
	values.Set("_client_id", c.profile.ClientID)
	values.Set("_client_type", "2")
	values.Set("_client_version", clientVersion)
	values.Set("_os_version", c.profile.OSVersion)
	values.Set("_phone_imei", "000000000000000")
	values.Set("_timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	values.Set("brand", "samsung")
	values.Set("cuid", c.profile.CUID)
	values.Set("cuid_galaxy2", c.profile.CUIDGalaxy)
	values.Set("cuid_gid", "")
	values.Set("from", from)
	values.Set("model", c.profile.Model)
	values.Set("net_type", "1")
	values.Set("pversion", "1.0.3")
	return values
}

func (c *Client) setUserIDHeader(req *http.Request, session *Session) {
	if session != nil && session.UserID != "" {
		req.Header.Set("client_user_token", session.UserID)
	}
}

func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func mapSessionError(err error) *types.ChannelError {
	var channelErr *types.ChannelError
	if errors.As(err, &channelErr) {
		return channelErr
	}
	return &types.ChannelError{
		Code:         types.ErrorTransient,
		PlatformCode: types.PlatformBaidu,
		ChannelCode:  types.ChannelTieba,
		Message:      "failed to check tieba account session",
	}
}

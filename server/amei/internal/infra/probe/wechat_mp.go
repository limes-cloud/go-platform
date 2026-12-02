package probe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/types"
)

const wechatStableTokenURL = "https://api.weixin.qq.com/cgi-bin/stable_token"

// WechatMP 微信公众号账号探测器。
type WechatMP struct {
	client   *http.Client
	endpoint string
}

// NewWechatMP 创建微信公众号账号探测器。
func NewWechatMP() *WechatMP {
	return &WechatMP{
		client:   &http.Client{Timeout: 15 * time.Second},
		endpoint: wechatStableTokenURL,
	}
}

// Probe 使用 AppID 和 AppSecret 获取稳定 access token 验证凭证。
func (p *WechatMP) Probe(
	ctx core.Context,
	platform, token string,
) (*types.AccountProbeResult, error) {
	if platform != "wechat_mp" {
		return nil, fmt.Errorf("unsupported platform %q", platform)
	}
	var credential struct {
		AppID     string `json:"appId"`
		AppSecret string `json:"appSecret"`
	}
	if err := json.Unmarshal([]byte(token), &credential); err != nil ||
		credential.AppID == "" ||
		credential.AppSecret == "" {
		return &types.AccountProbeResult{
			Valid:  false,
			Status: -1,
			Reason: "微信公众号 AppID 或 AppSecret 缺失",
		}, nil
	}
	body, err := json.Marshal(map[string]any{
		"grant_type":    "client_credential",
		"appid":         credential.AppID,
		"secret":        credential.AppSecret,
		"force_refresh": false,
	})
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(
		ctx.Ctx(),
		http.MethodPost,
		p.endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := p.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wechat stable token status=%d", response.StatusCode)
	}
	var reply struct {
		AccessToken string `json:"access_token"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&reply); err != nil {
		return nil, err
	}
	if reply.ErrCode != 0 || reply.AccessToken == "" {
		ctx.Logger().Warnw(
			"msg", "wechat stable token rejected",
			"platform", "wechat_mp",
			"errcode", reply.ErrCode,
		)
		return &types.AccountProbeResult{
			Valid:  false,
			Status: -1,
			Reason: "微信公众号 AppID 或 AppSecret 无效",
		}, nil
	}
	return &types.AccountProbeResult{
		Valid:  true,
		Status: 1,
		UserID: credential.AppID,
		Name:   "微信公众号 " + credential.AppID,
	}, nil
}

// PlatformProbeRouter 按平台分发账号探测。
type PlatformProbeRouter struct {
	baidu  *Baidu
	wechat *WechatMP
}

// NewPlatformProbeRouter 创建平台账号探测路由器。
func NewPlatformProbeRouter() *PlatformProbeRouter {
	return &PlatformProbeRouter{baidu: NewBaidu(), wechat: NewWechatMP()}
}

// Probe 按平台标识选择探测器。
func (r *PlatformProbeRouter) Probe(
	ctx core.Context,
	platform, token string,
) (*types.AccountProbeResult, error) {
	switch platform {
	case "baidu":
		return r.baidu.Probe(ctx, platform, token)
	case "wechat_mp":
		return r.wechat.Probe(ctx, platform, token)
	default:
		return nil, fmt.Errorf("unsupported platform %q", platform)
	}
}

package probe

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/limes-cloud/amei/internal/core"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestValidateBaiduURL(t *testing.T) {
	tests := []struct {
		rawURL  string
		wantErr bool
	}{
		{rawURL: "https://passport.baidu.com/v3/login"},
		{rawURL: "https://zhidao.baidu.com/api/loginInfo"},
		{rawURL: "http://passport.baidu.com/v3/login", wantErr: true},
		{rawURL: "https://baidu.com.example.com/image.png", wantErr: true},
		{rawURL: "https://example.com/image.png", wantErr: true},
	}
	for _, test := range tests {
		target, err := url.Parse(test.rawURL)
		if err != nil {
			t.Fatal(err)
		}
		err = validateBaiduURL(target)
		if test.wantErr && err == nil {
			t.Fatalf("validateBaiduURL(%q) expected error", test.rawURL)
		}
		if !test.wantErr && err != nil {
			t.Fatalf("validateBaiduURL(%q) error = %v", test.rawURL, err)
		}
	}
}

func TestBaiduProbeRejectsHTTPFailure(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"isLogin":0}`)),
		}, nil
	})}
	service := &Baidu{client: client}
	result, err := service.Probe(core.MustContext(context.Background()), "baidu", "BDUSS=test")
	if err == nil {
		t.Fatalf("Probe() result = %+v, want HTTP error", result)
	}
}

func TestBaiduJarPrefersTargetDomainCookie(t *testing.T) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	target, err := url.Parse("https://zhidao.baidu.com/")
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(target, []*http.Cookie{
		{Name: "STOKEN", Value: "zhidao", Path: "/"},
	})
	shared, err := url.Parse("https://baidu.com/")
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(shared, []*http.Cookie{
		{Name: "STOKEN", Value: "shared", Domain: ".baidu.com", Path: "/"},
	})
	if got := jarCookies(jar, target.String())["STOKEN"]; got != "zhidao" {
		t.Fatalf("STOKEN = %q, want target-domain value", got)
	}
}

func TestWechatMPProbeRejectsMalformedCredential(t *testing.T) {
	result, err := NewWechatMP().Probe(
		core.MustContext(context.Background()),
		"wechat_mp",
		`{"appId":"only-id"}`,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatalf("result = %+v, want invalid credential", result)
	}
}

func TestWechatMPProbeHidesPlatformError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(map[string]any{
			"errcode": 40125,
			"errmsg":  "invalid appsecret from upstream",
		})
	}))
	defer server.Close()

	service := NewWechatMP()
	service.endpoint = server.URL
	result, err := service.Probe(
		core.MustContext(context.Background()),
		"wechat_mp",
		`{"appId":"app-id","appSecret":"secret"}`,
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid || strings.Contains(result.Reason, "40125") ||
		strings.Contains(result.Reason, "invalid appsecret") {
		t.Fatalf("result = %+v, want a sanitized invalid credential result", result)
	}
}

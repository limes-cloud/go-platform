package platforms

import (
	"context"
	"net/url"
	"testing"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/types"
)

func TestCatalogDefinesPlatformLogosAndAuthMethods(t *testing.T) {
	list := NewCatalog().ListPlatforms(core.MustContext(context.Background()))
	baidu, found := NewCatalog().ResolvePlatform(core.MustContext(context.Background()), types.PlatformBaidu)
	if !found || baidu.Logo == "" || len(baidu.AuthMethods) < 2 {
		t.Fatalf("unexpected baidu platform: %+v", baidu)
	}
	logoURL, err := url.Parse(baidu.Logo)
	if err != nil || logoURL.Scheme != "https" || logoURL.Host == "" {
		t.Fatalf("baidu logo is not a public HTTPS URL: %q", baidu.Logo)
	}
	wechat, found := NewCatalog().ResolvePlatform(
		core.MustContext(context.Background()),
		types.PlatformWechatMP,
	)
	if !found || wechat.Logo == "" || len(wechat.AuthMethods) != 1 {
		t.Fatalf("unexpected wechat platform: %+v", wechat)
	}
	logoURL, err = url.Parse(wechat.Logo)
	if err != nil || logoURL.Scheme != "https" || logoURL.Host == "" {
		t.Fatalf("wechat logo is not a public HTTPS URL: %q", wechat.Logo)
	}
	fields := wechat.AuthMethods[0].Fields
	if len(fields) != 2 || fields[0].Key != "appId" || fields[1].Key != "appSecret" {
		t.Fatalf("unexpected wechat auth fields: %+v", fields)
	}
	if len(list) != 2 {
		t.Fatalf("platform count = %d, want 2", len(list))
	}
}

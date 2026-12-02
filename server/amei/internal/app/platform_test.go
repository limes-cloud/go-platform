package app

import (
	"context"
	"testing"

	api "github.com/limes-cloud/amei/api/platform"
)

func TestListPlatformReturnsCodeCatalog(t *testing.T) {
	response, err := NewPlatform().ListPlatform(context.Background(), &api.ListPlatformRequest{
		Page: 1, PageSize: 200, Status: int32Pointer(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.Total != 2 || len(response.List) != 2 {
		t.Fatalf("platform response = %+v, want two platforms", response)
	}

	baidu := response.List[0]
	if baidu.Keyword != "baidu" || baidu.Logo == "" || len(baidu.AuthMethods) != 2 {
		t.Fatalf("unexpected baidu platform: %+v", baidu)
	}
	if len(baidu.Channels) != 1 || baidu.Channels[0].Keyword != "tieba" {
		t.Fatalf("unexpected baidu channels: %+v", baidu.Channels)
	}

	wechat := response.List[1]
	if wechat.Keyword != "wechat_mp" || wechat.Logo == "" || len(wechat.Channels) != 0 {
		t.Fatalf("unexpected wechat platform: %+v", wechat)
	}
	if len(wechat.AuthMethods) != 1 || len(wechat.AuthMethods[0].Fields) != 2 {
		t.Fatalf("unexpected wechat auth methods: %+v", wechat.AuthMethods)
	}
	if wechat.AuthMethods[0].Fields[0].Key != "appId" ||
		wechat.AuthMethods[0].Fields[1].Key != "appSecret" {
		t.Fatalf("unexpected wechat auth fields: %+v", wechat.AuthMethods[0].Fields)
	}
}

func int32Pointer(value int32) *int32 {
	return &value
}

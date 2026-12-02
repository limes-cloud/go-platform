package main

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

// TestPoolIndexOf poolIndexOf 按 ip:port 精确判重（同 IP 不同端口视为不同出口）
func TestPoolIndexOf(t *testing.T) {
	pool := []dpsPoolItem{
		{Addr: "1.2.3.4:1001", Expire: 100},
		{Addr: "1.2.3.4:1002", Expire: 200},
		{Addr: "5.6.7.8:9001", Expire: 300},
	}
	cases := []struct {
		addr string
		want int
		ok   bool
	}{
		{"1.2.3.4:1001", 0, true},
		{"1.2.3.4:1002", 1, true},
		{"5.6.7.8:9001", 2, true},
		{"1.2.3.4:1003", 0, false}, // 同 IP 不同端口：不可命中
		{"9.9.9.9:1", 0, false},    // 不在池
	}
	for _, c := range cases {
		if i, ok := poolIndexOf(pool, c.addr); i != c.want || ok != c.ok {
			t.Errorf("poolIndexOf(%s) = (%d, %v), want (%d, %v)", c.addr, i, ok, c.want, c.ok)
		}
	}
}

// TestMergeFetched 去重合并：重复出口只刷新 TTL 不重复入池，新出口入池并计数
func TestMergeFetched(t *testing.T) {
	d := &dps{http: &http.Client{Timeout: time.Second}}
	entry := &dpsCacheEntry{Pool: []dpsPoolItem{
		{Addr: "1.2.3.4:1001", Expire: 100},
		{Addr: "5.6.7.8:9001", Expire: 100},
	}}

	// 全部重复：只刷新 TTL（取较晚值），零新增
	if n := d.mergeFetched(entry, []string{"1.2.3.4:1001", "5.6.7.8:9001"}, 200); n != 0 {
		t.Fatalf("all-dup mergeFetched = %d, want 0", n)
	}
	if got := entry.Pool[0].Expire; got != 200 {
		t.Errorf("dup addr expire not refreshed: %d, want 200", got)
	}
	if len(entry.Pool) != 2 {
		t.Fatalf("pool len = %d, want 2 (no dup entry)", len(entry.Pool))
	}

	// 部分重复：重复项刷新、新项入池
	if n := d.mergeFetched(entry, []string{"1.2.3.4:1001", "9.9.9.9:7777"}, 300); n != 1 {
		t.Fatalf("mixed mergeFetched = %d, want 1", n)
	}
	if len(entry.Pool) != 3 || entry.Pool[2].Addr != "9.9.9.9:7777" {
		t.Fatalf("pool = %v, want 3 items with new addr", entry.Pool)
	}

	// 较早的 expire 不覆盖较晚的（TTL 只增不减）
	if n := d.mergeFetched(entry, []string{"1.2.3.4:1001"}, 150); n != 0 {
		t.Fatalf("older expire mergeFetched = %d, want 0", n)
	}
	if got := entry.Pool[0].Expire; got != 300 {
		t.Errorf("expire regressed: %d, want 300", got)
	}
}

// TestShouldUseDps shouldUseDps 判别：CONNECT 按 host（https 目标），普通转发按 path+host
func TestShouldUseDps(t *testing.T) {
	connect := func(hostport string) *http.Request {
		return &http.Request{
			Method: http.MethodConnect,
			Host:   hostport,
			URL:    &url.URL{Host: hostport, Opaque: hostport},
		}
	}
	httpGet := func(rawurl string) *http.Request {
		u, err := url.Parse(rawurl)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Request{Method: http.MethodGet, Host: u.Host, URL: u}
	}

	cases := []struct {
		name string
		req  *http.Request
		want bool
	}{
		{"baidu sh/verify CONNECT", connect("pan.baidu.com:443"), true},
		{"jutoushe 1.star2.cn CONNECT", connect("1.star2.cn:443"), true},
		{"huban 真实源站 43 CONNECT", connect("43.248.128.118:16969"), true},
		{"tv.yydsys.top 已移除白名单不再走DPS", connect("tv.yydsys.top:443"), false},
		{"quark API CONNECT 不走DPS", connect("drive-h.quark.cn:443"), false},
		{"quark 分享页 CONNECT 不走DPS", connect("pan.quark.cn:443"), false},
		{"aliyun API CONNECT 不走DPS", connect("api.aliyundrive.com:443"), false},
		{"uc CONNECT 不走DPS", connect("drive.uc.cn:443"), false},
		{"t.me CONNECT", connect("t.me:443"), false},
		{"插件源站 CONNECT", connect("example.com:443"), false},
		{"huban 跳板站 38 不走DPS", connect("38.76.197.172:16969"), false},
		{"huban 跳板站 xhban 不走DPS", connect("xhban.xyz:20720"), false},
		{"普通 http /share/verify", httpGet("http://pan.baidu.com/share/verify?surl=x&pwd=y"), true},
		{"普通 http 其它路径", httpGet("http://example.com/s/abc"), false},
		{"nil 请求", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := shouldUseDps(c.req); got != c.want {
				t.Errorf("shouldUseDps() = %v, want %v", got, c.want)
			}
		})
	}
}

// forward_proxy 简单 HTTP/HTTPS 正向代理：普通请求转发 + CONNECT 隧道。
// 命中 dpsHosts 的目标经 DPS 动态出口，其余直连本机出口；PROXY_TOKEN 为空时不鉴权。
package main

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	addr := os.Getenv("PROXY_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	if os.Getenv("PROXY_TOKEN") == "" {
		log.Println("WARN: PROXY_TOKEN not set, proxy has NO auth (debug only)")
	}
	// DPS 动态出口：配置齐全才启用，否则回退本机直连
	dpsIns.cfg = loadDpsConfig()
	if dpsIns.cfg == nil {
		log.Println("WARN: DPS not configured (missing DPS_SECRET_ID/KEY/AUTH_*), proxy uses direct egress")
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           http.HandlerFunc(handle),
		ReadHeaderTimeout: 30 * time.Second,
	}
	log.Printf("forward proxy listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

// checkToken 校验请求令牌，未配置 PROXY_TOKEN 时放行
func checkToken(r *http.Request) bool {
	want := os.Getenv("PROXY_TOKEN")
	if want == "" {
		return true
	}

	// 支持 Basic(user:token)、Bearer 与 X-Proxy-Token 三种形式
	if auth := r.Header.Get("Proxy-Authorization"); auth != "" {
		if strings.HasPrefix(auth, "Basic ") {
			if dec, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(auth, "Basic ")); err == nil {
				if i := strings.IndexByte(string(dec), ':'); i >= 0 {
					got := string(dec)[i+1:]
					return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
				}
			}
		} else if strings.HasPrefix(auth, "Bearer ") {
			got := strings.TrimPrefix(auth, "Bearer ")
			return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
		}
	}
	if got := r.Header.Get("X-Proxy-Token"); got != "" {
		return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
	}
	return false
}

// handle 处理代理入口请求，校验 token 后按 CONNECT/普通请求分流
func handle(w http.ResponseWriter, r *http.Request) {
	if !checkToken(r) {
		http.Error(w, "forbidden: invalid proxy token", http.StatusForbidden)
		return
	}
	// 不提供换出口或清池的 HTTP 接口，出口淘汰由代理内部判定
	if r.Method == http.MethodConnect {
		handleConnect(w, r)
		return
	}
	handleHTTP(w, r)
}

// dpsHosts 需要经 DPS 动态出口的目标站，其余流量走本机直连。
var dpsHosts = map[string]struct{}{
	"pan.baidu.com":  {},
	"1.star2.cn":     {},
	"43.248.128.118": {},
}

// shouldUseDps 判断目标是否走 DPS：host 命中白名单，或路径包含 /share/verify。
func shouldUseDps(r *http.Request) bool {
	if r == nil {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if _, ok := dpsHosts[strings.ToLower(host)]; ok {
		return true
	}
	if r.URL != nil && strings.Contains(r.URL.Path, "/share/verify") {
		return true
	}
	return false
}

// connectViaDpsAttempts 同一 DPS 出口的建连重试次数
const connectViaDpsAttempts = 2

// handleConnect 处理 CONNECT 隧道：DPS 目标经 DPS 建连，失败回退直连。
func handleConnect(w http.ResponseWriter, r *http.Request) {
	var (
		target net.Conn
		err    error
	)
	log.Printf("connect: dps=%t target=%s", shouldUseDps(r), r.Host)
	if !shouldUseDps(r) {
		// 非 DPS 目标直连本机出口
		target, err = net.DialTimeout("tcp", r.Host, 15*time.Second)
		if err != nil {
			http.Error(w, "connect failed: "+err.Error(), http.StatusBadGateway)
			return
		}
	} else if addr, ok := dpsIns.current(context.Background()); ok {
		// 提取用独立 context，避免客户端提前断开导致白耗一次 DPS 提取
		for attempt := 0; attempt < connectViaDpsAttempts; attempt++ {
			target, err = dialViaDps(r.Context(), dpsDialInput{
				addr:   addr,
				user:   dpsIns.cfg.AuthUser,
				pass:   dpsIns.cfg.AuthPass,
				target: r.Host,
			})
			if err == nil {
				break
			}
			if attempt == connectViaDpsAttempts-1 {
				// 连续 2 次建连失败先验活；460/516 直接淘汰换新
				log.Printf("connect via DPS %s failed %d times, markBad & fallback: %v",
					addr, connectViaDpsAttempts, err)
				if strings.Contains(err.Error(), fmt.Sprintf("status=%d", dpsStatusAuthInvalid)) ||
					strings.Contains(err.Error(), fmt.Sprintf("status=%d", dpsStatusUnusable)) {
					dpsIns.evictAuthInvalid(addr)
				} else if evicted := dpsIns.markBad(addr); evicted {
					_ = dpsIns.rotate()
				}
			} else {
				// 首次失败稍候重试同一出口
				time.Sleep(300 * time.Millisecond)
			}
		}
	}
	if target == nil {
		target, err = net.DialTimeout("tcp", r.Host, 15*time.Second)
		if err != nil {
			http.Error(w, "connect failed: "+err.Error(), http.StatusBadGateway)
			return
		}
	}
	defer func() { _ = target.Close() }()

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijacking not supported", http.StatusInternalServerError)
		return
	}
	clientConn, _, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer func() { _ = clientConn.Close() }()

	if _, err := clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(target, clientConn); done <- struct{}{} }()
	go func() { _, _ = io.Copy(clientConn, target); done <- struct{}{} }()
	<-done
}

// handleHTTP 转发普通 HTTP 请求；DPS 目标经 CONNECT 隧道，失败回退直连。
func handleHTTP(w http.ResponseWriter, r *http.Request) {
	req := r.Clone(r.Context())
	req.RequestURI = ""
	req.URL.Scheme = "http"
	req.URL.Host = r.Host
	req.Host = r.Host

	var (
		resp *http.Response
		err  error
	)
	if shouldUseDps(r) {
		resp, err = roundTripViaDps(req)
	} else {
		transport := &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			DialContext:         (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
			MaxIdleConns:        100,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 15 * time.Second,
		}
		resp, err = transport.RoundTrip(req)
	}
	if err != nil {
		http.Error(w, "forward failed: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()
	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

// roundTripViaDps 经 DPS 出口转发普通 HTTP 请求，失败回退本机直连。
func roundTripViaDps(req *http.Request) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		addr, ok := dpsIns.current(context.Background())
		if !ok {
			break
		}
		transport := &http.Transport{
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialViaDps(ctx, dpsDialInput{
					addr:   addr,
					user:   dpsIns.cfg.AuthUser,
					pass:   dpsIns.cfg.AuthPass,
					target: req.Host,
				})
			},
			MaxIdleConns:        4,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 15 * time.Second,
		}
		resp, err := transport.RoundTrip(req)
		transport.CloseIdleConnections()
		if err == nil {
			return resp, nil
		}
		lastErr = err
		log.Printf("http via DPS %s failed: %v", addr, err)
		// 建连失败先验活，确认失效才淘汰
		if evicted := dpsIns.markBad(addr); evicted {
			_ = dpsIns.rotate()
		}
	}
	// DPS 不可用时回退本机直连
	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 15 * time.Second}).DialContext,
		MaxIdleConns:        100,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 15 * time.Second,
	}
	resp, err := transport.RoundTrip(req)
	if err != nil && lastErr != nil {
		return resp, fmt.Errorf("dps: %w; direct: %w", lastErr, err)
	}
	return resp, err
}

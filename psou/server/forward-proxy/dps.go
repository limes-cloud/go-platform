// DPS 快代理私密代理出口（dps.kdlapi.com）接入。
// 提取的出口缓存到 cache/.db，按 IP 独立 TTL 轮询使用。
package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DPS 相关配置项环境变量
const (
	envDpsSecretID    = "DPS_SECRET_ID"    // 订单 SecretId（必填才启用 DPS）
	envDpsSecretKey   = "DPS_SECRET_KEY"   // 订单 SecretKey，直接作为 signature 参数
	envDpsAuthUser    = "DPS_AUTH_USER"    // 订单固定代理用户名
	envDpsAuthPass    = "DPS_AUTH_PASS"    // 订单固定代理密码
	envDpsBaseURL     = "DPS_BASE_URL"     // 可选，提取接口基址，默认 https://dps.kdlapi.com/api
	envDpsTTLSeconds  = "DPS_TTL_SECONDS"  // 可选，出口缓存秒数，默认 14400（4h）
	envDpsFetchNum    = "DPS_FETCH_NUM"    // 可选，单次提取 IP 数，默认 1
	envDpsFetchWindow = "DPS_FETCH_WINDOW" // 可选，提取限流窗口秒数，默认 3600
	envDpsFetchLimit  = "DPS_FETCH_LIMIT"  // 可选，窗口内最大提取次数，默认 4
)

// dpsCacheFile 出口缓存文件，相对服务工作目录。
const dpsCacheFile = "cache/.db"

// dpsCheckTimeout checkdpsvalid 验活超时。
const dpsCheckTimeout = 5 * time.Second

// dpsPoolItem 池中单个出口。
type dpsPoolItem struct {
	Addr   string `json:"addr"`
	Expire int64  `json:"expire"` // Unix 秒，该时刻后失效从池剔除
}

// dpsCacheEntry 出口池缓存内容。
type dpsCacheEntry struct {
	Pool []dpsPoolItem `json:"pool"`
	Next int           `json:"next"` // 轮询游标（下次从 Pool[Next%len] 取）
}

// dpsConfig DPS 出口配置，缺任一必填项即关闭 DPS。
type dpsConfig struct {
	SecretID    string        // 订单 SecretId（DPS_SECRET_ID，必填才启用 DPS）
	SecretKey   string        // 订单 SecretKey（DPS_SECRET_KEY，直接作为 signature 参数）
	AuthUser    string        // 订单固定代理用户名（DPS_AUTH_USER）
	AuthPass    string        // 订单固定代理密码（DPS_AUTH_PASS）
	BaseURL     string        // 提取接口基址（DPS_BASE_URL），默认 https://dps.kdlapi.com/api
	TTL         time.Duration // 出口缓存时长（DPS_TTL_SECONDS），默认 10m
	FetchNum    int           // 单次提取 IP 数（DPS_FETCH_NUM），默认 2
	FetchWindow time.Duration // 提取限流窗口（DPS_FETCH_WINDOW），默认 10m
	FetchLimit  int           // 窗口内最大提取次数（DPS_FETCH_LIMIT），默认 5
}

// loadDpsConfig 从环境变量加载 DPS 配置，凭证不齐返回 nil。
func loadDpsConfig() *dpsConfig {
	cfg := &dpsConfig{
		SecretID:    env(envDpsSecretID),
		SecretKey:   env(envDpsSecretKey),
		AuthUser:    env(envDpsAuthUser),
		AuthPass:    env(envDpsAuthPass),
		BaseURL:     envDefault(envDpsBaseURL, "https://dps.kdlapi.com/api"),
		TTL:         10 * time.Minute,
		FetchNum:    2,
		FetchWindow: dpsFetchWindow, // 默认 10m，可被 DPS_FETCH_WINDOW 覆盖
		FetchLimit:  dpsFetchLimit,  // 默认 5 次/窗口，可被 DPS_FETCH_LIMIT 覆盖
	}
	if n, err := strconv.Atoi(env(envDpsFetchNum)); err == nil && n > 0 {
		cfg.FetchNum = n
	}
	if secs, err := strconv.Atoi(env(envDpsTTLSeconds)); err == nil && secs > 0 {
		cfg.TTL = time.Duration(secs) * time.Second
	}
	if w, err := strconv.Atoi(env(envDpsFetchWindow)); err == nil && w > 0 {
		cfg.FetchWindow = time.Duration(w) * time.Second
	}
	if n, err := strconv.Atoi(env(envDpsFetchLimit)); err == nil && n > 0 {
		cfg.FetchLimit = n
	}
	if cfg.SecretID == "" || cfg.SecretKey == "" || cfg.AuthUser == "" || cfg.AuthPass == "" {
		return nil
	}
	return cfg
}

// env 读取并去除环境变量首尾空白
func env(key string) string { return strings.TrimSpace(os.Getenv(key)) }

// envDefault 读取环境变量，空值时返回默认值
func envDefault(key, def string) string {
	if v := env(key); v != "" {
		return v
	}
	return def
}

// dpsFetchWindow 提取限流窗口默认值。
const dpsFetchWindow = 10 * time.Minute

// dpsFetchLimit 每个 10 分钟窗口最多提取次数，每次提取 2 个出口。
const dpsFetchLimit = 5

// dpsPoolTarget 池中出口数上限。
const dpsPoolTarget = 16

// dpsBadFailThreshold 单个出口连续失败达到该次数后触发验活。
const dpsBadFailThreshold = 2

// dpsFetchDupRetry 整批重复时额外重新提取的最大次数。
const dpsFetchDupRetry = 2

// dps DPS 出口状态。
type dps struct {
	cfg  *dpsConfig
	http *http.Client

	// cacheFile 出口缓存路径，默认 cache/.db。
	cacheFile string

	mu sync.Mutex // 串行化读池、提取与写回

	// fetchTimes 提取时间戳滑动窗口，只在 d.mu 下读写。
	fetchTimes []time.Time

	// fails 出口连续失败计数，只在 d.mu 下读写。
	fails map[string]int

	// lastAddr 最近一次分配的出口，只在 d.mu 下读写。
	lastAddr string

	// fetchBackoffUntil 提取失败退避截止时间，零值表示未退避。
	fetchBackoffUntil time.Time
}

// dpsStatusAuthInvalid 快代理 CONNECT 返回的 460，表示该出口不可用。
const dpsStatusAuthInvalid = 460

// dpsStatusUnusable 快代理 CONNECT 返回的 516，表示该 IP 不可用。
const dpsStatusUnusable = 516

// fetchErrorBackoff 提取失败后的基础退避时长。
const fetchErrorBackoff = 10 * time.Minute

var dpsIns = &dps{http: &http.Client{Timeout: 10 * time.Second}, cacheFile: dpsCacheFile, fails: map[string]int{}}

// markFetchFailed 记录提取失败并进入退避期，连续失败时退避翻倍。
func (d *dps) markFetchFailed() {
	backoff := fetchErrorBackoff
	if !d.fetchBackoffUntil.IsZero() && time.Now().Before(d.fetchBackoffUntil) {
		backoff *= 2 // 连续失败：退避翻倍，最多 1h
		if backoff > time.Hour {
			backoff = time.Hour
		}
	}
	d.fetchBackoffUntil = time.Now().Add(backoff)
	logf("dps fetch failed, backoff %s (next attempt %s)", backoff, d.fetchBackoffUntil.Format("15:04:05"))
}

// inBackoff 当前是否处于提取失败后的退避期
func (d *dps) inBackoff() bool {
	return !d.fetchBackoffUntil.IsZero() && time.Now().Before(d.fetchBackoffUntil)
}

// fetch 批量提取 DPS 私密代理 IP，返回 "ip:port" 列表。
func (d *dps) fetch(ctx context.Context) ([]string, error) {
	// pt=1/format=text/sep=1 为官方固定参数，dedup=1 过滤当天已提取 IP
	q := url.Values{
		"secret_id": {d.cfg.SecretID},
		"signature": {d.cfg.SecretKey},
		"num":       {strconv.Itoa(d.cfg.FetchNum)},
		"pt":        {"1"},
		"format":    {"text"},
		"sep":       {"1"},
		"dedup":     {"1"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.cfg.BaseURL+"/getdps/?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dps getdps: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)

	text := strings.TrimSpace(string(body))
	if text == "" {
		return nil, fmt.Errorf("dps getdps: empty response")
	}
	if strings.HasPrefix(text, "ERROR(") {
		// ERROR(-1): 无效请求 / ERROR(1): 今日提取余额已用尽 / ERROR(2): 订单提取余额已用尽
		return nil, fmt.Errorf("dps getdps: %s", text)
	}
	// text 每个结果一行；严格校验 ip:port，避免异常内容混入池
	var addrs []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		host, _, err := net.SplitHostPort(line)
		if err != nil || net.ParseIP(host) == nil {
			continue
		}
		addrs = append(addrs, line)
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("dps getdps: unexpected response %q", text)
	}
	return addrs, nil
}

// readCache 读缓存文件，不存在或损坏返回 nil。
func (d *dps) readCache() *dpsCacheEntry {
	raw, err := os.ReadFile(d.cacheFile)
	if err != nil {
		return nil
	}
	var e dpsCacheEntry
	if err := json.Unmarshal(raw, &e); err != nil {
		return nil
	}
	return &e
}

// saveCache 原子写缓存：临时文件 + rename。
func (d *dps) saveCache(entry *dpsCacheEntry) error {
	if err := os.MkdirAll(filepath.Dir(d.cacheFile), 0o755); err != nil {
		return err
	}
	raw, _ := json.Marshal(entry)
	tmp := fmt.Sprintf("%s.tmp.%d", d.cacheFile, os.Getpid())
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, d.cacheFile)
}

// prunePool 按 TTL 清理池中出口，无有效出口时返回 nil。
func (d *dps) prunePool(entry *dpsCacheEntry) *dpsCacheEntry {
	if entry == nil {
		return nil
	}
	now := time.Now().Unix()
	kept := entry.Pool[:0]
	for _, it := range entry.Pool {
		if now >= it.Expire {
			continue
		}
		kept = append(kept, it)
	}
	entry.Pool = kept
	if len(entry.Pool) == 0 {
		return nil
	}
	return entry
}

// poolIndexOf 返回池中与 addr 完全一致的条目下标。
func poolIndexOf(pool []dpsPoolItem, addr string) (int, bool) {
	for i := range pool {
		if pool[i].Addr == addr {
			return i, true
		}
	}
	return 0, false
}

// mergeFetched 合并提取结果：重复出口只刷新 TTL，返回新增数量。
func (d *dps) mergeFetched(entry *dpsCacheEntry, addrs []string, expire int64) int {
	added := 0
	for _, a := range addrs {
		if i, ok := poolIndexOf(entry.Pool, a); ok {
			if expire > entry.Pool[i].Expire {
				entry.Pool[i].Expire = expire
			}
			logf("dps proxy %s dup in pool, refresh ttl only (pool=%d)", a, len(entry.Pool))
			continue
		}
		entry.Pool = append(entry.Pool, dpsPoolItem{Addr: a, Expire: expire})
		added++
	}
	return added
}

// current 轮询返回下一个可用出口；池未满且允许提取时顺带补拉。
// 池空或提取被限流/失败时返回 false，由调用方回退直连。
func (d *dps) current(ctx context.Context) (addr string, ok bool) {
	if d.cfg == nil {
		return "", false
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	entry := d.prunePool(d.readCache())

	// 池空或未达 dpsPoolTarget 时，在限流与退避允许下补拉出口
	if entry == nil || len(entry.Pool) < dpsPoolTarget {
		if !d.inBackoff() && d.fetchAllowed(time.Now()) {
			if entry == nil {
				entry = &dpsCacheEntry{Next: 0}
			}
			// 重复出口只刷新 TTL；整批重复时最多重新提取 dpsFetchDupRetry 次
			for retry := 0; ; retry++ {
				addrs, err := d.fetch(ctx)
				d.recordFetch(time.Now())
				if err != nil || len(addrs) == 0 {
					d.markFetchFailed()
					break
				}
				expire := time.Now().Add(d.cfg.TTL).Unix()
				added := d.mergeFetched(entry, addrs, expire)
				logf("dps proxy fetched %d ips (ttl=%s, pool=%d): %v", len(addrs), d.cfg.TTL, len(entry.Pool), addrs)
				if werr := d.saveCache(entry); werr != nil {
					logf("dps save proxy error: %v", werr)
				}
				// 有新增入池即视为提取成功
				if added > 0 || retry >= dpsFetchDupRetry {
					break
				}
			}
		}
	}

	// 池仍空，回退直连
	if entry == nil || len(entry.Pool) == 0 {
		return "", false
	}

	// 按游标轮询取出口，游标加一
	idx := entry.Next % len(entry.Pool)
	entry.Next++
	addr = entry.Pool[idx].Addr
	d.lastAddr = addr
	_ = d.saveCache(entry)
	return addr, true
}

// fetchAllowed 清理窗口外记录后判断是否仍允许提取。
func (d *dps) fetchAllowed(now time.Time) bool {
	cutoff := now.Add(-d.cfg.FetchWindow)
	kept := d.fetchTimes[:0]
	for _, t := range d.fetchTimes {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	d.fetchTimes = kept
	return len(d.fetchTimes) < d.cfg.FetchLimit
}

// recordFetch 记录一次提取，需持 d.mu 调用。
func (d *dps) recordFetch(now time.Time) { d.fetchTimes = append(d.fetchTimes, now) }

// evictAuthInvalid 立即淘汰返回 460/516 的出口并换新。
func (d *dps) evictAuthInvalid(addr string) {
	logf("dps ip %s auth-invalid (460), evict from pool", addr)
	d.evict(addr)
	_ = d.rotate()
}

// markBad 记录出口失败；达到阈值后先验活，确认失效才淘汰并返回 true。
// 验活接口报错时保留出口。
func (d *dps) markBad(addr string) bool {
	d.mu.Lock()
	d.fails[addr]++
	if d.fails[addr] < dpsBadFailThreshold {
		d.mu.Unlock()
		logf("dps ip %s failed x%d, keep in pool (threshold %d)", addr, d.fails[addr], dpsBadFailThreshold)
		return false
	}
	d.mu.Unlock()

	// 验活接口报错不能按失效处理，清空失败计数保留出口
	if alive, err := d.checkAlive(addr); err != nil {
		logf("dps ip %s check alive error, keep in pool: %v", addr, err)
		d.mu.Lock()
		delete(d.fails, addr)
		d.mu.Unlock()
		return false
	} else if alive {
		d.mu.Lock()
		delete(d.fails, addr)
		d.mu.Unlock()
		logf("dps ip %s failed x%d but alive, keep in pool (check ok)", addr, dpsBadFailThreshold)
		return false
	}
	d.evict(addr)
	return true
}

// checkAlive 调用 checkdpsvalid 确认出口在快代理侧是否有效。
// 已过期或不在池中的出口直接返回 false。
func (d *dps) checkAlive(addr string) (bool, error) {
	if d.cfg == nil {
		return false, nil
	}
	check := false
	if e := d.readCache(); e != nil {
		now := time.Now().Unix()
		for _, it := range e.Pool {
			if it.Addr == addr {
				if now >= it.Expire {
					return false, nil // 已过 TTL，直接淘汰
				}
				check = true
				break
			}
		}
	}
	if !check {
		return false, nil
	}
	q := url.Values{
		"secret_id": {d.cfg.SecretID},
		"signature": {d.cfg.SecretKey},
		"proxy":     {addr},
	}
	ctx, cancel := context.WithTimeout(context.Background(), dpsCheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.cfg.BaseURL+"/checkdpsvalid/?"+q.Encode(), nil)
	if err != nil {
		return false, err
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("dps checkdpsvalid: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)

	var out struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data map[string]bool `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return false, fmt.Errorf("dps checkdpsvalid: unmarshal %s", string(body))
	}
	if out.Code != 0 {
		return false, fmt.Errorf("dps checkdpsvalid: code=%d msg=%s", out.Code, out.Msg)
	}
	return out.Data[addr], nil
}

// evict 从池中剔除指定出口，幂等。
func (d *dps) evict(addr string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	logf("dps ip %s failed x%d, evict from pool", addr, dpsBadFailThreshold)
	delete(d.fails, addr)
	if e := d.readCache(); e != nil {
		now := time.Now().Unix()
		kept := e.Pool[:0]
		for _, it := range e.Pool {
			if it.Addr != addr && now < it.Expire {
				kept = append(kept, it)
			}
		}
		e.Pool = kept
		e.Next = 0
		_ = d.saveCache(e)
	}
}

// rotate 淘汰最近一次分配的出口，lastAddr 为空时清空缓存。
func (d *dps) rotate() error {
	if d.cfg == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.lastAddr == "" {
		_ = os.Remove(d.cacheFile)
		_ = os.Remove(d.cacheFile + ".lock")
		logf("dps proxy rotated (no last ip), next request will fetch new")
		return nil
	}
	if entry := d.readCache(); entry != nil {
		kept := entry.Pool[:0]
		for _, it := range entry.Pool {
			if it.Addr != d.lastAddr {
				kept = append(kept, it)
			}
		}
		entry.Pool = kept
		entry.Next = 0
		if werr := d.saveCache(entry); werr != nil {
			return werr
		}
		logf("dps proxy rotated (evict %s, %d left)", d.lastAddr, len(entry.Pool))
	} else {
		_ = os.Remove(d.cacheFile)
	}
	return nil
}

// dpsDialInput 经 DPS 代理建立 CONNECT 隧道所需的参数
type dpsDialInput struct {
	addr   string // DPS 代理地址，host:port
	user   string // 代理认证用户名
	pass   string // 代理认证密码
	target string // 目标地址 host:port，写入 CONNECT 请求
}

// dialViaDps 经 DPS 代理建立到 target 的 CONNECT 隧道
func dialViaDps(ctx context.Context, in dpsDialInput) (net.Conn, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", in.addr)
	if err != nil {
		return nil, err
	}
	cred := base64.StdEncoding.EncodeToString([]byte(in.user + ":" + in.pass))
	if _, err := fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\nProxy-Authorization: Basic %s\r\n\r\n",
		in.target, in.target, cred); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("dps proxy connect status=%d", resp.StatusCode)
	}
	return &bufferedConn{Conn: conn, r: br}, nil
}

// bufferedConn 把 bufio 预读的隧道数据还给上层读取
type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

// Read 返回 bufio 预读的隧道数据。
func (c *bufferedConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// logf 统一输出带时间戳的代理日志
func logf(format string, args ...any) { log.Printf(format, args...) }

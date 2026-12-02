package core

import (
	"os"
	"regexp"
	"time"

	kconfig "github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/limes-cloud/configure/api/configure/client"
	"github.com/limes-cloud/kratosx/config"
)

var conf = &Conf{}

var envPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::([^}]*))?\}`)

// Conf 业务配置。
type Conf struct {
	Account AccountConf // 账号配置
}

// AccountConf 账号业务配置。
type AccountConf struct {
	AppKey       string           // 后台任务使用的应用标识
	Probe        AccountProbeConf // 平台账号登录态探测配置
	ChannelProbe AccountProbeConf // 账号渠道有效性探测配置
}

// AccountProbeConf 账号探测任务配置。
type AccountProbeConf struct {
	Enabled     bool          // 是否启用
	Interval    time.Duration // 探测间隔
	Batch       int           // 单批数量
	Concurrency int           // 并发数
}

func configSource() kconfig.Source {
	host := os.Getenv("CONF_HOST")
	token := os.Getenv("CONF_TOKEN")
	name := os.Getenv("APP_NAME")
	if host != "" && token != "" && name != "" {
		return client.New(host, name, token)
	}

	path := os.Getenv("CONF_FILE")
	if path == "" {
		path = "conf/"
	}
	return &envExpandSource{Source: file.NewSource(path)}
}

type envExpandSource struct {
	kconfig.Source
}

func (s *envExpandSource) Load() ([]*kconfig.KeyValue, error) {
	values, err := s.Source.Load()
	if err != nil {
		return nil, err
	}
	for _, value := range values {
		value.Value = []byte(expandEnv(string(value.Value)))
	}
	return values, nil
}

func (s *envExpandSource) Watch() (kconfig.Watcher, error) {
	watcher, err := s.Source.Watch()
	if err != nil {
		return nil, err
	}
	return &envExpandWatcher{Watcher: watcher}, nil
}

type envExpandWatcher struct {
	kconfig.Watcher
}

func (w *envExpandWatcher) Next() ([]*kconfig.KeyValue, error) {
	values, err := w.Watcher.Next()
	if err != nil {
		return nil, err
	}
	for _, value := range values {
		value.Value = []byte(expandEnv(string(value.Value)))
	}
	return values, nil
}

func expandEnv(value string) string {
	return envPattern.ReplaceAllStringFunc(value, func(match string) string {
		parts := envPattern.FindStringSubmatch(match)
		if current, ok := os.LookupEnv(parts[1]); ok {
			return current
		}
		return parts[2]
	})
}

func configScanWatch(watch config.Watcher) {
	watch("business", func(value config.Value) {
		if err := value.Scan(&conf); err != nil {
			panic(err)
		}
	})
}

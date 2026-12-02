package core

import (
	"os"
	"time"

	kconfig "github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/limes-cloud/configure/api/configure/client"
	"github.com/limes-cloud/kratosx/config"
)

var conf = &Conf{}

// Conf 短链业务配置。
type Conf struct {
	PublicBaseURL string    `json:"publicBaseURL"` // 公共短链基础地址
	Cache         CacheConf `json:"cache"`         // Redis 公共解析缓存
}

// CacheConf 公共解析缓存配置。
type CacheConf struct {
	OpenTTL time.Duration `json:"openTTL"` // 启用短链缓存有效期
}

// configSource 读取远程配置，未配置时回退本地文件。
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
	return file.NewSource(path)
}

// configScanWatch 监听 business 配置变更。
func configScanWatch(watch config.Watcher) {
	watch("business", func(value config.Value) {
		if err := value.Scan(&conf); err != nil {
			panic(err)
		}
	})
}

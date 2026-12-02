// Package core 提供服务启动、配置和业务上下文。
package core

import "github.com/limes-cloud/kratosx"

// InitApp initializes the amei application.
func InitApp(opts ...kratosx.Option) *kratosx.App {
	defaults := []kratosx.Option{
		kratosx.WithConfigSource(configSource()),
		kratosx.WithConfigWatch(configScanWatch),
	}
	return kratosx.New(append(defaults, opts...)...)
}

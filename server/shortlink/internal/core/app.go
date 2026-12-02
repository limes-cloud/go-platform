package core

import "github.com/limes-cloud/kratosx"

// InitApp 初始化短链服务。
func InitApp(opts ...kratosx.Option) *kratosx.App {
	defOpts := []kratosx.Option{
		kratosx.WithConfigSource(configSource()),
		kratosx.WithConfigWatch(configScanWatch),
	}
	return kratosx.New(append(defOpts, opts...)...)
}

package app

import (
	"sync"

	"github.com/limes-cloud/amei/internal/domain/service"
	"github.com/limes-cloud/amei/internal/infra/cache"
	"github.com/limes-cloud/amei/internal/infra/dbs"
	"github.com/limes-cloud/amei/internal/infra/descriptor/platforms"
	tiebadescriptor "github.com/limes-cloud/amei/internal/infra/descriptor/tieba"
	infradistribution "github.com/limes-cloud/amei/internal/infra/distribution"
	"github.com/limes-cloud/amei/internal/infra/probe"
)

var channelRegistry = sync.OnceValue(func() *infradistribution.Registry {
	registry, err := infradistribution.NewRegistry(tiebadescriptor.NewAdapter())
	if err != nil {
		panic(err)
	}
	return registry
})

var platformCatalog = sync.OnceValue(func() *platforms.Catalog {
	return platforms.NewCatalog()
})

var platformService = sync.OnceValue(func() *service.Platform {
	return service.NewPlatform(platformCatalog(), channelRegistry())
})

var baiduProbe = sync.OnceValue(func() *probe.Baidu {
	return probe.NewBaidu()
})

var accountQRService = sync.OnceValue(func() *service.AccountQR {
	return service.NewAccountQR(baiduProbe(), cache.NewAccountQR(), baiduProbe())
})

var accountProbe = sync.OnceValue(func() *probe.PlatformProbeRouter {
	return probe.NewPlatformProbeRouter()
})

var accountService = sync.OnceValue(func() *service.Account {
	return service.NewAccount(
		dbs.NewAccount(),
		platformCatalog(),
		channelRegistry(),
		accountQRService(),
		accountProbe(),
	)
})

var contentService = sync.OnceValue(func() *service.Content {
	return service.NewContent(dbs.NewContent())
})

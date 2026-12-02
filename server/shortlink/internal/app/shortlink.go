package app

import (
	"context"

	"github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/limes-cloud/kratosx/model/page"

	"github.com/limes-cloud/shortlink/api/shortlink"
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/domain/service"
	"github.com/limes-cloud/shortlink/internal/infra/cache"
	"github.com/limes-cloud/shortlink/internal/infra/dbs"
	"github.com/limes-cloud/shortlink/internal/types"
)

// Shortlink 后台短链接口。
type Shortlink struct {
	shortlink.UnimplementedShortlinkServer
	srv       *service.Link
	analytics *service.Analytics
}

// NewShortlink 初始化后台短链接口。
func NewShortlink() *Shortlink {
	ctx := core.MustContext(context.Background())
	analytics := service.NewAnalytics(dbs.NewAnalytics())
	ctx.BeforeStart("start shortlink analytics writer", func() {
		analytics.Start(ctx)
	})
	ctx.BeforeStop("stop shortlink analytics writer", analytics.Stop)
	return &Shortlink{
		srv: service.NewLink(
			dbs.NewLink(),
			cache.NewLink(),
			ctx.Config().PublicBaseURL,
		),
		analytics: analytics,
	}
}

func init() {
	register(func(hs *khttp.Server, gs *grpc.Server) {
		srv := NewShortlink()
		shortlink.RegisterShortlinkHTTPServer(hs, srv)
		shortlink.RegisterShortlinkServer(gs, srv)

		route := hs.Route("/shortlink")
		route.GET("/open/{code}", withMiddleware(srv.ServeLink))
		route.HEAD("/open/{code}", withMiddleware(srv.ServeLink))
		hs.HandleFunc(healthPath, serveHealth)
	})
}

// GetShortlink 获取短链详情。
func (s *Shortlink) GetShortlink(
	c context.Context, req *shortlink.GetShortlinkRequest,
) (*shortlink.GetShortlinkReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	item, err := s.srv.GetLink(ctx, app, req.GetId())
	if err != nil {
		return nil, err
	}
	return &shortlink.GetShortlinkReply{Link: s.toProtoItem(item)}, nil
}

// ListShortlink 获取短链列表。
func (s *Shortlink) ListShortlink(
	c context.Context, req *shortlink.ListShortlinkRequest,
) (*shortlink.ListShortlinkReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	search := page.Search{Page: req.GetPage(), PageSize: req.GetPageSize()}
	orderBy := "updated_at"
	order := "desc"
	search.OrderBy = &orderBy
	search.Order = &order
	kind := req.Kind
	status := toUint8Ptr(req.Status)
	list, total, err := s.srv.ListLink(ctx, app, &types.ListLinkRequest{
		Search:  search,
		Kind:    kind,
		Status:  status,
		Keyword: req.GetKeyword(),
		App:     app,
	})
	if err != nil {
		return nil, err
	}
	reply := &shortlink.ListShortlinkReply{
		List:  make([]*shortlink.ShortlinkItem, 0, len(list)),
		Total: total,
	}
	for _, item := range list {
		reply.List = append(reply.List, s.toProtoItem(item))
	}
	return reply, nil
}

// CreateShortlink 创建短链。
func (s *Shortlink) CreateShortlink(
	c context.Context, req *shortlink.CreateShortlinkRequest,
) (*shortlink.CreateShortlinkReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	item, err := s.srv.CreateLink(ctx, app, &types.CreateLinkRequest{
		Code:    req.GetCode(),
		Kind:    req.GetKind(),
		Title:   req.GetTitle(),
		Remark:  req.GetRemark(),
		Content: req.GetContent(),
		Status:  toUint8Ptr(req.Status),
		App:     app,
	})
	if err != nil {
		return nil, err
	}
	return &shortlink.CreateShortlinkReply{
		Id:        item.Id,
		Code:      item.Code,
		PublicUrl: s.srv.PublicURL(item.Code),
	}, nil
}

// UpdateShortlink 更新短链。
func (s *Shortlink) UpdateShortlink(
	c context.Context, req *shortlink.UpdateShortlinkRequest,
) (*shortlink.UpdateShortlinkReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	_, err = s.srv.UpdateLink(ctx, app, &types.UpdateLinkRequest{
		ID:      req.GetId(),
		Title:   req.GetTitle(),
		Remark:  req.GetRemark(),
		Content: req.GetContent(),
		Status:  toUint8Ptr(req.Status),
		App:     app,
	})
	if err != nil {
		return nil, err
	}
	return &shortlink.UpdateShortlinkReply{}, nil
}

// DeleteShortlink 删除短链。
func (s *Shortlink) DeleteShortlink(
	c context.Context, req *shortlink.DeleteShortlinkRequest,
) (*shortlink.DeleteShortlinkReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	if err := s.srv.DeleteLink(ctx, app, req.GetId()); err != nil {
		return nil, err
	}
	return &shortlink.DeleteShortlinkReply{}, nil
}

// GetGlobalAnalytics 获取全局短链访问统计。
func (s *Shortlink) GetGlobalAnalytics(
	c context.Context, req *shortlink.GetGlobalAnalyticsRequest,
) (*shortlink.GetGlobalAnalyticsReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	data, err := s.analytics.Overview(ctx, app, req.GetDays())
	if err != nil {
		return nil, err
	}
	reply := &shortlink.GetGlobalAnalyticsReply{
		TotalVisits:  data.TotalVisits,
		TodayVisits:  data.TodayVisits,
		UniqueIps:    data.UniqueIPs,
		ActiveLinks:  data.ActiveLinks,
		Trend:        make([]*shortlink.AnalyticsDailyItem, 0, len(data.Trend)),
		TopLinks:     make([]*shortlink.AnalyticsLinkItem, 0, len(data.TopLinks)),
		DeviceStats:  analyticsDimensionItems(data.DeviceStats),
		BrowserStats: analyticsDimensionItems(data.BrowserStats),
		OsStats:      analyticsDimensionItems(data.OSStats),
	}
	for _, item := range data.Trend {
		reply.Trend = append(reply.Trend, &shortlink.AnalyticsDailyItem{Date: item.Date, Count: item.Count})
	}
	for _, item := range data.TopLinks {
		reply.TopLinks = append(reply.TopLinks, &shortlink.AnalyticsLinkItem{
			LinkId: item.LinkID,
			Code:   item.Code,
			Title:  item.Title,
			Count:  item.Count,
		})
	}
	return reply, nil
}

// GetLinkAnalytics 获取单条短链访问统计。
func (s *Shortlink) GetLinkAnalytics(
	c context.Context, req *shortlink.GetLinkAnalyticsRequest,
) (*shortlink.GetLinkAnalyticsReply, error) {
	ctx := core.MustContext(c)
	app, err := resolveApp(ctx, req.GetApp())
	if err != nil {
		return nil, err
	}
	link, err := s.srv.GetLink(ctx, app, req.GetId())
	if err != nil {
		return nil, err
	}
	data, err := s.analytics.LinkStats(ctx, app, link, req.GetDays())
	if err != nil {
		return nil, err
	}
	reply := &shortlink.GetLinkAnalyticsReply{
		LinkId:       data.LinkID,
		Code:         data.Code,
		Title:        data.Title,
		TotalVisits:  data.TotalVisits,
		UniqueIps:    data.UniqueIPs,
		FirstVisitAt: data.FirstVisitAt,
		LastVisitAt:  data.LastVisitAt,
		Trend:        make([]*shortlink.AnalyticsDailyItem, 0, len(data.Trend)),
		DeviceStats:  analyticsDimensionItems(data.DeviceStats),
		BrowserStats: analyticsDimensionItems(data.BrowserStats),
		OsStats:      analyticsDimensionItems(data.OSStats),
	}
	for _, item := range data.Trend {
		reply.Trend = append(reply.Trend, &shortlink.AnalyticsDailyItem{Date: item.Date, Count: item.Count})
	}
	return reply, nil
}

func analyticsDimensionItems(
	items []types.AnalyticsDimensionItem,
) []*shortlink.AnalyticsDimensionItem {
	result := make([]*shortlink.AnalyticsDimensionItem, 0, len(items))
	for _, item := range items {
		result = append(result, &shortlink.AnalyticsDimensionItem{Name: item.Name, Count: item.Count})
	}
	return result
}

func (s *Shortlink) toProtoItem(item *entity.Link) *shortlink.ShortlinkItem {
	if item == nil {
		return nil
	}
	return &shortlink.ShortlinkItem{
		Id:        item.Id,
		Code:      item.Code,
		Kind:      item.Kind,
		Title:     item.Title,
		Remark:    item.Remark,
		Content:   item.Content,
		Status:    uint32(item.Status),
		PublicUrl: s.srv.PublicURL(item.Code),
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		App:       item.App,
	}
}

func toUint8Ptr(value *uint32) *uint8 {
	if value == nil {
		return nil
	}
	result := uint8(*value)
	return &result
}

var _ shortlink.ShortlinkHTTPServer = (*Shortlink)(nil)
var _ shortlink.ShortlinkServer = (*Shortlink)(nil)

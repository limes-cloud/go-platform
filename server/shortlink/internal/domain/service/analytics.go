package service

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/limes-cloud/kratosx/pkg/ua"

	apierrors "github.com/limes-cloud/shortlink/api/errors"
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/domain/repository"
	"github.com/limes-cloud/shortlink/internal/types"
)

const (
	visitQueueSize = 4096
	visitBatchSize = 200
	visitFlushTick = time.Second
)

// Analytics 短链访问采集与统计服务。
type Analytics struct {
	repo repository.Analytics

	visits chan *entity.LinkVisit
	stopCh chan struct{}
	doneCh chan struct{}

	startOnce sync.Once
	stopOnce  sync.Once
	dropped   atomic.Uint64
}

// NewAnalytics 初始化短链访问采集与统计服务。
func NewAnalytics(repo repository.Analytics) *Analytics {
	return &Analytics{
		repo:   repo,
		visits: make(chan *entity.LinkVisit, visitQueueSize),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
}

// Start 启动批量写入协程。
func (s *Analytics) Start(ctx core.Context) {
	s.startOnce.Do(func() {
		go s.run(ctx)
	})
}

// Stop 停止接收访问记录并刷新剩余批次。
func (s *Analytics) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	<-s.doneCh
}

// Record 非阻塞投递一次访问记录。
func (s *Analytics) Record(link *entity.Link, ip string, userAgent ua.UserAgent, referer string) bool {
	if link == nil || link.Id == 0 {
		return false
	}
	visit := &entity.LinkVisit{
		LinkID:         link.Id,
		App:            link.App,
		Code:           link.Code,
		Kind:           link.Kind,
		IP:             truncateString(strings.TrimSpace(ip), 45),
		Browser:        truncateString(userAgent.Name, 64),
		BrowserVersion: truncateString(userAgent.Version, 64),
		OS:             truncateString(userAgent.OS, 64),
		OSVersion:      truncateString(userAgent.OSVersion, 64),
		DeviceType:     visitDeviceType(userAgent),
		DeviceModel:    truncateString(userAgent.Device, 64),
		Referer:        truncateString(strings.TrimSpace(referer), 1024),
		VisitedAt:      time.Now().Unix(),
	}
	select {
	case s.visits <- visit:
		return true
	default:
		s.dropped.Add(1)
		return false
	}
}

func visitDeviceType(value ua.UserAgent) string {
	switch {
	case value.Bot:
		return "bot"
	case value.Tablet:
		return "tablet"
	case value.Mobile:
		return "mobile"
	case value.Desktop:
		return "desktop"
	default:
		return "unknown"
	}
}

// Overview 查询指定应用的全局统计。
func (s *Analytics) Overview(
	ctx core.Context, app string, days uint32,
) (*types.AnalyticsOverview, error) {
	if app == "" {
		return nil, apierrors.ParamsError("缺少应用标识")
	}
	days = normalizeStatsDays(days)
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	result, err := s.repo.Overview(
		ctx,
		app,
		statsSince(now, days),
		today.Unix(),
	)
	if err != nil {
		ctx.Logger().Warnw(
			"msg", "query shortlink analytics overview error",
			"app", app,
			"days", days,
			"err", err.Error(),
		)
		return nil, apierrors.ListError("获取访问统计失败")
	}
	return result, nil
}

// LinkStats 查询单条短链统计。
func (s *Analytics) LinkStats(
	ctx core.Context, app string, link *entity.Link, days uint32,
) (*types.LinkAnalytics, error) {
	if app == "" || link == nil || link.Id == 0 || link.App != app {
		return nil, apierrors.ShortlinkNotFoundError()
	}
	days = normalizeStatsDays(days)
	result, err := s.repo.LinkStats(
		ctx,
		app,
		link.Id,
		statsSince(time.Now(), days),
	)
	if err != nil {
		ctx.Logger().Warnw(
			"msg", "query link analytics error",
			"app", app,
			"linkId", link.Id,
			"days", days,
			"err", err.Error(),
		)
		return nil, apierrors.GetError("获取短链统计失败")
	}
	result.Code = link.Code
	result.Title = link.Title
	return result, nil
}

func (s *Analytics) run(ctx core.Context) {
	defer close(s.doneCh)

	ticker := time.NewTicker(visitFlushTick)
	defer ticker.Stop()

	batch := make([]*entity.LinkVisit, 0, visitBatchSize)
	flush := func() {
		if len(batch) > 0 {
			s.flush(ctx, batch)
			batch = batch[:0]
		}
		if dropped := s.dropped.Swap(0); dropped > 0 {
			ctx.Logger().Warnw("msg", "shortlink visit queue full", "dropped", dropped)
		}
	}

	for {
		select {
		case visit := <-s.visits:
			batch = append(batch, visit)
			if len(batch) >= visitBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		case <-s.stopCh:
			for {
				select {
				case visit := <-s.visits:
					batch = append(batch, visit)
					if len(batch) >= visitBatchSize {
						s.flush(ctx, batch)
						batch = batch[:0]
					}
				default:
					flush()
					return
				}
			}
		}
	}
}

func (s *Analytics) flush(ctx core.Context, items []*entity.LinkVisit) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		txCtx := core.MustContext(context.Background())
		lastErr = s.repo.CreateVisits(txCtx, items)
		if lastErr == nil {
			return
		}
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}
	ctx.Logger().Errorw("msg", "write shortlink visits error", "count", len(items), "err", lastErr.Error())
}

func normalizeStatsDays(days uint32) uint32 {
	if days == 0 {
		return 30
	}
	if days > 365 {
		return 365
	}
	return days
}

func statsSince(now time.Time, days uint32) int64 {
	if days == 1 {
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	}
	return now.Add(-time.Duration(days) * 24 * time.Hour).Unix()
}

func truncateString(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	value = value[:maxBytes]
	for !utf8.ValidString(value) {
		value = value[:len(value)-1]
	}
	return value
}

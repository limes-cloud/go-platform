package service

import (
	"sync"
	"testing"
	"time"

	"github.com/limes-cloud/kratosx/pkg/ua"

	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/types"
)

type fakeAnalyticsRepo struct {
	mu            sync.Mutex
	visits        []*entity.LinkVisit
	overview      *types.AnalyticsOverview
	stats         *types.LinkAnalytics
	overviewApp   string
	linkStatsApp  string
	linkStatsLink uint32
}

func (r *fakeAnalyticsRepo) CreateVisits(_ core.Context, list []*entity.LinkVisit) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.visits = append(r.visits, list...)
	return nil
}

func (r *fakeAnalyticsRepo) Overview(
	_ core.Context, app string, _, _ int64,
) (*types.AnalyticsOverview, error) {
	r.overviewApp = app
	return r.overview, nil
}

func (r *fakeAnalyticsRepo) LinkStats(
	_ core.Context, app string, linkID uint32, _ int64,
) (*types.LinkAnalytics, error) {
	r.linkStatsApp = app
	r.linkStatsLink = linkID
	return r.stats, nil
}

func TestAnalyticsWritesVisitsAsynchronously(t *testing.T) {
	repo := &fakeAnalyticsRepo{}
	analytics := NewAnalytics(repo)
	ctx := testContext()
	analytics.Start(ctx)

	link := &entity.Link{
		App:  "shortlink",
		Code: "visit001",
		Kind: entity.LinkKindRedirect,
	}
	link.Id = 42
	if !analytics.Record(link, "127.0.0.1", ua.UserAgent{
		Name:    "Chrome",
		Version: "120",
		OS:      "macOS",
		Desktop: true,
	}, "https://referer.example") {
		t.Fatal("visit was not queued")
	}
	analytics.Stop()

	repo.mu.Lock()
	defer repo.mu.Unlock()
	if len(repo.visits) != 1 {
		t.Fatalf("visits = %d, want 1", len(repo.visits))
	}
	visit := repo.visits[0]
	if visit.LinkID != 42 || visit.App != "shortlink" || visit.Code != "visit001" {
		t.Fatalf("unexpected visit: %#v", visit)
	}
	if visit.Browser != "Chrome" || visit.OS != "macOS" || visit.DeviceType != "desktop" {
		t.Fatalf("unexpected device dimensions: %#v", visit)
	}
	if visit.VisitedAt <= time.Now().Add(-time.Minute).Unix() {
		t.Fatalf("visited_at = %d", visit.VisitedAt)
	}
}

func TestNormalizeStatsDays(t *testing.T) {
	tests := []struct {
		input uint32
		want  uint32
	}{
		{input: 0, want: 30},
		{input: 7, want: 7},
		{input: 366, want: 365},
	}
	for _, test := range tests {
		if got := normalizeStatsDays(test.input); got != test.want {
			t.Errorf("normalizeStatsDays(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestStatsSinceTodayUsesCalendarDay(t *testing.T) {
	now := time.Date(2026, 11, 29, 15, 30, 0, 0, time.Local)
	want := time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local).Unix()
	if got := statsSince(now, 1); got != want {
		t.Fatalf("statsSince(today) = %d, want %d", got, want)
	}
}

func TestAnalyticsUsesResolvedApp(t *testing.T) {
	repo := &fakeAnalyticsRepo{
		overview: &types.AnalyticsOverview{},
		stats:    &types.LinkAnalytics{},
	}
	analytics := NewAnalytics(repo)
	ctx := testContext()

	if _, err := analytics.Overview(ctx, "psou", 7); err != nil {
		t.Fatal(err)
	}
	link := &entity.Link{App: "psou", Code: "scope001"}
	link.Id = 81
	if _, err := analytics.LinkStats(ctx, "psou", link, 7); err != nil {
		t.Fatal(err)
	}

	if repo.overviewApp != "psou" {
		t.Fatalf("overview app = %q, want psou", repo.overviewApp)
	}
	if repo.linkStatsApp != "psou" || repo.linkStatsLink != 81 {
		t.Fatalf(
			"link stats app=%q link=%d, want psou/81",
			repo.linkStatsApp,
			repo.linkStatsLink,
		)
	}
}

package controller

import (
	"backend/internal/config"
	"backend/internal/domain"
	"backend/internal/infrastructure/api/mapper"
	"backend/internal/infrastructure/api/model"
	"context"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"go.uber.org/zap"
)

// eventsPerMinute is how many events one address may send.
const eventsPerMinute = 60

// maxTracking is how many events are recorded at the same time. More are dropped, so
// that a flood cannot use up the database connections.
const maxTracking = 8

// limitKey is what the limit counts: an IPv4 address, or the /64 of an IPv6 one, which
// is what a single subscriber usually has.
func limitKey(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	addr = addr.Unmap()
	if addr.Is6() {
		if prefix, err := addr.Prefix(64); err == nil {
			return prefix.String()
		}
	}
	return addr.String()
}

// trackInput is the event plus what the request itself says about the visitor.
type trackInput struct {
	model.AnalyticsEventRequest
	visit domain.Visit
}

func (i *trackInput) Resolve(ctx huma.Context) []error {
	i.visit = domain.Visit{
		UserAgent: ctx.Header("User-Agent"),
		OptedOut:  ctx.Header("DNT") == "1" || ctx.Header("Sec-GPC") == "1",
	}
	// ClientIP honours server.trustedProxies.
	c := humagin.Unwrap(ctx)
	i.visit.Ip = c.ClientIP()
	if header := strings.TrimSpace(config.String("analytics.geoip.countryHeader")); header != "" {
		i.visit.Country = ctx.Header(header)
	}
	return nil
}

// windowLimiter counts per key in the current minute.
type windowLimiter struct {
	mu     sync.Mutex
	window int64
	counts map[string]int
}

func (l *windowLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if window := now.Unix() / 60; window != l.window {
		l.window, l.counts = window, map[string]int{}
	}
	l.counts[key]++
	return l.counts[key] <= eventsPerMinute
}

// TrackVisit answers the same whether the event counted or not.
func TrackVisit(svc *domain.Service) func(c context.Context, input *trackInput) (*struct{}, error) {
	limiter := &windowLimiter{}
	slots := make(chan struct{}, maxTracking)
	return func(c context.Context, input *trackInput) (*struct{}, error) {
		if !config.Bool("analytics.enabled") || !limiter.allow(limitKey(input.visit.Ip), time.Now()) {
			return nil, nil
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			return nil, nil
		}
		visit := input.visit
		visit.ShelfId, visit.LinkId, visit.Referrer = input.Body.ShelfId, input.Body.LinkId, input.Body.Referrer
		if err := svc.AnalyticsService.Track(visit); err != nil {
			// Never the visitor's problem.
			zap.L().Warn("could not record a visit", zap.Error(err))
		}
		return nil, nil
	}
}

func GetAnalyticsReport(svc *domain.Service) func(c context.Context, input *model.AnalyticsReportRequest) (*model.AnalyticsReportResponse, error) {
	return func(c context.Context, input *model.AnalyticsReportRequest) (*model.AnalyticsReportResponse, error) {
		report, err := svc.AnalyticsService.Report(c, UserIdFromContext(c), IsAdminFromContext(c), input.ShelfId, input.Days)
		if err != nil {
			return nil, mapper.MapOwnershipError("failed to load the analytics", err)
		}
		return &model.AnalyticsReportResponse{Body: *report}, nil
	}
}

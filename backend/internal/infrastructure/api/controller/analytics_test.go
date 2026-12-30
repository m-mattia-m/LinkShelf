package controller

import (
	"backend/internal/config"
	"backend/internal/domain"
	"backend/internal/domain/mocks"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func analyticsRouter(t *testing.T) (http.Handler, *mocks.MockAnalyticsService) {
	t.Helper()
	config.Reset()
	t.Cleanup(config.Reset)
	require.NoError(t, config.LoadConfig())
	svc := NewMockDomainService(t)
	analytics := mocks.NewMockAnalyticsService(svc.Ctrl)
	svc.Service.AnalyticsService = analytics
	router, err := Router(svc.Service)
	require.NoError(t, err)
	return router, analytics
}

func postEvent(router http.Handler, header map[string]string) int {
	req := httptest.NewRequest(http.MethodPost, "/v1/analytics/events", strings.NewReader(`{"shelfId":"s1","linkId":"l1","referrer":"https://example.org/"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Firefox")
	for name, value := range header {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}

func Test_API_TrackVisit(t *testing.T) {
	router, analytics := analyticsRouter(t)

	// Nothing is recorded while analytics are off.
	require.Equal(t, http.StatusNoContent, postEvent(router, nil))

	config.Set("analytics.enabled", true)
	config.Set("analytics.geoip.countryHeader", "CF-IPCountry")
	var got domain.Visit
	analytics.EXPECT().Track(gomock.Any()).DoAndReturn(func(v domain.Visit) error {
		got = v
		return nil
	})
	require.Equal(t, http.StatusNoContent, postEvent(router, map[string]string{
		"CF-IPCountry": "CH", "Sec-GPC": "1", "X-Forwarded-For": "203.0.113.9",
	}))
	require.Equal(t, domain.Visit{
		ShelfId: "s1", LinkId: "l1", Referrer: "https://example.org/", UserAgent: "Firefox",
		// Not from a trusted proxy, so the forwarded address does not count.
		Ip: "192.0.2.1", Country: "CH", OptedOut: true,
	}, got)
}

func Test_API_TrackVisit_IsLimitedPerAddress(t *testing.T) {
	router, analytics := analyticsRouter(t)
	config.Set("analytics.enabled", true)
	// At most one window passes during the test.
	calls := 0
	analytics.EXPECT().Track(gomock.Any()).DoAndReturn(func(domain.Visit) error { calls++; return nil }).MaxTimes(2 * eventsPerMinute)

	for range 3 * eventsPerMinute {
		require.Equal(t, http.StatusNoContent, postEvent(router, nil))
	}
	require.LessOrEqual(t, calls, 2*eventsPerMinute)
}

func Test_API_GetAnalyticsReport_NeedsASignIn(t *testing.T) {
	router, _ := analyticsRouter(t)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/analytics", nil))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

package domain

import (
	"backend/internal/config"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	repomocks "backend/internal/infrastructure/repository/mocks"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

const browser = "Mozilla/5.0 (Macintosh) Firefox/140.0"

func analyticsFixture(t *testing.T) (*analyticsServiceImpl, *repomocks.MockAnalyticsRepository, *repomocks.MockShelfRepository) {
	t.Helper()
	config.Reset()
	t.Cleanup(config.Reset)
	require.NoError(t, config.LoadConfig())
	config.Set("analytics.enabled", true)

	ctrl := gomock.NewController(t)
	analytics, shelves := repomocks.NewMockAnalyticsRepository(ctrl), repomocks.NewMockShelfRepository(ctrl)
	service := NewAnalyticsService(&repository.Repository{AnalyticsRepository: analytics, ShelfRepository: shelves}, &Service{}).(*analyticsServiceImpl)
	service.now = func() time.Time { return time.Date(2030, 1, 3, 12, 0, 0, 0, time.UTC) }
	return service, analytics, shelves
}

func ownShelf(id, owner string) *model.Shelf {
	return &model.Shelf{PublicShelf: model.PublicShelf{Id: id, Title: "Mine"}, UserId: owner}
}

func Test_Analytics_Track_StoresAnAnonymousVisit(t *testing.T) {
	service, analytics, shelves := analyticsFixture(t)
	shelves.EXPECT().Get("s1").Return(ownShelf("s1", "u1"), nil).Times(3)
	analytics.EXPECT().DailySalt("2030-01-03", gomock.Any()).Return("salt", nil)
	var stored []model.AnalyticsEvent
	analytics.EXPECT().Insert(gomock.Any()).DoAndReturn(func(e model.AnalyticsEvent) error {
		stored = append(stored, e)
		return nil
	}).Times(3)

	for _, ip := range []string{"198.51.100.1", "198.51.100.1", "198.51.100.2"} {
		require.NoError(t, service.Track(Visit{ShelfId: "s1", Ip: ip, UserAgent: browser, Country: "ch",
			Referrer: "https://www.Example.org/private?mail=a@b.ch"}))
	}

	require.Equal(t, "view", stored[0].Kind)
	require.Equal(t, "example.org", stored[0].Referrer, "only the host is kept")
	require.Equal(t, "CH", stored[0].Country)
	require.Equal(t, stored[0].SessionId, stored[1].SessionId)
	require.NotEqual(t, stored[0].SessionId, stored[2].SessionId)
	require.NotContains(t, stored[0].SessionId, "198.51")
}

func Test_Analytics_Track_Ignores(t *testing.T) {
	// No repository call is expected for any of these.
	service, _, _ := analyticsFixture(t)
	require.NoError(t, service.Track(Visit{ShelfId: "s1", UserAgent: "Googlebot/2.1"}))
	require.NoError(t, service.Track(Visit{ShelfId: "s1", UserAgent: ""}))
	require.NoError(t, service.Track(Visit{ShelfId: "s1", UserAgent: browser, OptedOut: true}))
	config.Set("analytics.enabled", false)
	require.NoError(t, service.Track(Visit{ShelfId: "s1", UserAgent: browser}))
}

func Test_Analytics_Track_IgnoresALinkOfAnotherShelf(t *testing.T) {
	service, analytics, shelves := analyticsFixture(t)
	shelves.EXPECT().Get("s1").Return(ownShelf("s1", "u1"), nil)
	analytics.EXPECT().LinkTitles([]string{"s1"}).Return(map[string]string{"l1": "Blog"}, nil)

	require.NoError(t, service.Track(Visit{ShelfId: "s1", LinkId: "other", UserAgent: browser}))
}

func Test_Analytics_Track_StoresNothingWithoutInternal(t *testing.T) {
	service, _, shelves := analyticsFixture(t)
	config.Set("analytics.internal", false)
	shelves.EXPECT().Get("s1").Return(ownShelf("s1", "u1"), nil)

	require.NoError(t, service.Track(Visit{ShelfId: "s1", UserAgent: browser}))
}

func Test_Analytics_Report(t *testing.T) {
	service, analytics, shelves := analyticsFixture(t)
	shelves.EXPECT().Get("s1").Return(ownShelf("s1", "u1"), nil)
	analytics.EXPECT().Rows([]string{"s1"}, "2030-01-02").Return([]model.AnalyticsRow{
		{ShelfId: "s1", Day: "2030-01-02", Kind: "view", Total: 3},
		{ShelfId: "s1", Day: "2030-01-03", Kind: "view", Total: 2},
		{ShelfId: "s1", Day: "2030-01-03", Kind: "visitor", Total: 1},
		{ShelfId: "s1", Day: "2030-01-03", Kind: "link", Item: "l1", Total: 4},
		{ShelfId: "s1", Day: "2030-01-02", Kind: "referrer", Item: "", Total: 1},
		{ShelfId: "s1", Day: "2030-01-03", Kind: "referrer", Item: "example.org", Total: 5},
	}, nil)
	analytics.EXPECT().LinkTitles([]string{"s1"}).Return(map[string]string{"l1": "Blog"}, nil)
	// Newest first, as the repository returns them.
	analytics.EXPECT().Events("s1", "2030-01-02", sessionEvents).Return([]model.AnalyticsEvent{
		{ShelfId: "s1", SessionId: "aaaaaaaaaaaa", Kind: "click", LinkId: "l1", CreatedAt: 30},
		{ShelfId: "s1", SessionId: "aaaaaaaaaaaa", Kind: "view", Referrer: "example.org", Country: "CH", CreatedAt: 10},
	}, nil)

	report, err := service.Report(context.Background(), "u1", false, "s1", 2)

	require.NoError(t, err)
	require.Equal(t, int64(5), report.Views)
	require.Equal(t, int64(1), report.Visitors)
	require.Equal(t, int64(4), report.Clicks)
	require.Equal(t, []model.AnalyticsDay{{Day: "2030-01-02", Views: 3}, {Day: "2030-01-03", Views: 2, Visitors: 1, Clicks: 4}}, report.Days)
	require.Equal(t, []model.AnalyticsLinkTotal{{LinkId: "l1", Title: "Blog", Clicks: 4}}, report.Links)
	require.Equal(t, []model.AnalyticsCount{{Name: "example.org", Count: 5}, {Name: "", Count: 1}}, report.Referrers)
	require.Equal(t, []model.AnalyticsSession{{
		Id: "aaaaaaaa", ShelfId: "s1", StartedAt: 10, Referrer: "example.org", Country: "CH",
		Clicks: []model.AnalyticsSessionClick{{LinkId: "l1", Title: "Blog", At: 30}},
	}}, report.Sessions)
}

func Test_Analytics_Report_OnlyForTheOwner(t *testing.T) {
	service, _, shelves := analyticsFixture(t)
	shelves.EXPECT().Get("s1").Return(ownShelf("s1", "u1"), nil)

	_, err := service.Report(context.Background(), "u2", false, "s1", 7)
	require.ErrorIs(t, err, ErrForbidden)

	config.Set("analytics.enabled", false)
	_, err = service.Report(context.Background(), "u1", false, "s1", 7)
	require.ErrorIs(t, err, ErrNotFound)
}

package analytics

import (
	"backend/internal/infrastructure/api/model"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Plausible_SendsEventsWithTheVisitorsHeaders(t *testing.T) {
	var mu sync.Mutex
	var bodies []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/event", r.URL.Path)
		require.Equal(t, "Firefox", r.UserAgent())
		require.Equal(t, "198.51.100.1", r.Header.Get("X-Forwarded-For"))
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		mu.Lock()
		defer mu.Unlock()
		bodies = append(bodies, body)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	p := NewPlausible(server.URL+"/", "shelves.example.org", "", "https://links.example.org")
	p.Send(Event{ShelfId: "s1", UserAgent: "Firefox", Ip: "198.51.100.1", Referrer: "example.org"})
	p.Send(Event{ShelfId: "s1", LinkId: "l1", LinkTitle: "Blog", UserAgent: "Firefox", Ip: "198.51.100.1"})
	p.Close()

	require.False(t, p.CanQuery())
	require.ElementsMatch(t, []map[string]any{
		{"name": "pageview", "domain": "shelves.example.org", "url": "https://links.example.org/shelves/s1/view", "referrer": "https://example.org"},
		{"name": ClickGoal, "domain": "shelves.example.org", "url": "https://links.example.org/shelves/s1/links/l1", "props": map[string]any{"link": "Blog"}},
	}, bodies)
}

func Test_Plausible_Rows(t *testing.T) {
	requests := 0
	goalMissing := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		require.Equal(t, "Bearer key", r.Header.Get("Authorization"))
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		body := string(raw)
		switch {
		case strings.Contains(body, "event:goal"):
			if goalMissing {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"results":[{"metrics":[2],"dimensions":["2030-01-02","/shelves/s1/links/l1"]}]}`))
		case strings.Contains(body, "visit:source"):
			_, _ = w.Write([]byte(`{"results":[{"metrics":[3],"dimensions":["Direct / None","/shelves/s1/view"]}]}`))
		case strings.Contains(body, "visit:country"):
			_, _ = w.Write([]byte(`{"results":[{"metrics":[3],"dimensions":["CH","/shelves/s1/view"]}]}`))
		default:
			_, _ = w.Write([]byte(`{"results":[{"metrics":[3,1],"dimensions":["2030-01-02","/shelves/s1/view"]}]}`))
		}
	}))
	defer server.Close()

	p := NewPlausible(server.URL, "site", "key", "https://links.example.org")
	defer p.Close()
	rows, noClicks, err := p.Rows(context.Background(), []string{"s1"}, "2030-01-01", "2030-01-02")
	require.NoError(t, err)
	require.False(t, noClicks)
	require.Equal(t, []model.AnalyticsRow{
		{ShelfId: "s1", Day: "2030-01-02", Kind: "view", Total: 3},
		{ShelfId: "s1", Day: "2030-01-02", Kind: "visitor", Total: 1},
		{ShelfId: "s1", Day: "2030-01-02", Kind: "referrer", Total: 3},
		{ShelfId: "s1", Day: "2030-01-02", Kind: "country", Item: "CH", Total: 3},
		{ShelfId: "s1", Day: "2030-01-02", Kind: "link", Item: "l1", Total: 2},
	}, rows)

	// Cached, to stay within Plausible's rate limit.
	_, _, err = p.Rows(context.Background(), []string{"s1"}, "2030-01-01", "2030-01-02")
	require.NoError(t, err)
	require.Equal(t, 4, requests)

	goalMissing = true
	rows, noClicks, err = p.Rows(context.Background(), []string{"s1"}, "2030-01-02", "2030-01-02")
	require.NoError(t, err)
	require.True(t, noClicks)
	require.Len(t, rows, 4)
}

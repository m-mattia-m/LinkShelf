package analytics

import (
	"backend/internal/infrastructure/api/model"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// ClickGoal is the custom event of a link click. Plausible only reports it once a
// goal of this name exists on the site.
const ClickGoal = "Link click"

const (
	queueSize = 1000
	workers   = 2
	// Plausible limits the Stats API to 600 requests an hour.
	cacheFor = time.Minute
	// The Stats API cuts answers off at pageSize rows, maxPages bounds one query.
	pageSize = 10000
	maxPages = 10
)

// Event is one visit or click, as Plausible needs it.
type Event struct {
	ShelfId   string
	LinkId    string
	LinkTitle string
	Referrer  string
	UserAgent string
	Ip        string
}

type Plausible struct {
	host, siteId, apiKey string
	// pageOrigin makes up the URLs of the events, their paths identify shelf and link.
	pageOrigin string
	client     *http.Client

	queue chan Event
	done  sync.WaitGroup

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	at      time.Time
	rows    []model.AnalyticsRow
	noClick bool
}

func NewPlausible(host, siteId, apiKey, pageOrigin string) *Plausible {
	p := &Plausible{
		host:       strings.TrimRight(host, "/"),
		siteId:     siteId,
		apiKey:     apiKey,
		pageOrigin: strings.TrimRight(pageOrigin, "/"),
		client:     &http.Client{Timeout: 10 * time.Second},
		queue:      make(chan Event, queueSize),
		cache:      map[string]cached{},
	}
	for range workers {
		p.done.Add(1)
		go func() {
			defer p.done.Done()
			for event := range p.queue {
				if err := p.send(event); err != nil {
					zap.L().Warn("could not send an event to Plausible", zap.Error(err))
				}
			}
		}()
	}
	return p
}

// Close sends what is queued.
func (p *Plausible) Close() {
	close(p.queue)
	p.done.Wait()
}

// Send queues the event and drops it when Plausible is too slow to keep up.
func (p *Plausible) Send(event Event) {
	select {
	case p.queue <- event:
	default:
		zap.L().Warn("dropped a Plausible event, the queue is full")
	}
}

func viewPage(shelfId string) string  { return "/shelves/" + shelfId + "/view" }
func linksPage(shelfId string) string { return "/shelves/" + shelfId + "/links/" }
func (p *Plausible) CanQuery() bool   { return p.apiKey != "" }
func (p *Plausible) post(ctx context.Context, path string, body any, header http.Header) (*http.Response, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.host+path, bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	req.Header = header
	req.Header.Set("Content-Type", "application/json")
	return p.client.Do(req)
}

func (p *Plausible) send(e Event) error {
	body := map[string]any{"name": "pageview", "url": p.pageOrigin + viewPage(e.ShelfId), "domain": p.siteId}
	if e.LinkId != "" {
		body["name"] = ClickGoal
		body["url"] = p.pageOrigin + linksPage(e.ShelfId) + e.LinkId
		body["props"] = map[string]string{"link": e.LinkTitle}
	}
	if e.Referrer != "" {
		body["referrer"] = "https://" + e.Referrer
	}
	header := http.Header{}
	// Plausible tells visitors apart by these two.
	header.Set("User-Agent", e.UserAgent)
	header.Set("X-Forwarded-For", e.Ip)
	res, err := p.post(context.Background(), "/api/event", body, header)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	if res.StatusCode >= 300 {
		return fmt.Errorf("plausible answered %d", res.StatusCode)
	}
	return nil
}

type statsResult struct {
	Metrics    []float64 `json:"metrics"`
	Dimensions []string  `json:"dimensions"`
}

type statusError int

func (s statusError) Error() string { return fmt.Sprintf("plausible answered %d", int(s)) }

func (p *Plausible) query(ctx context.Context, body map[string]any) ([]statsResult, error) {
	header := http.Header{}
	header.Set("Authorization", "Bearer "+p.apiKey)
	res, err := p.post(ctx, "/api/v2/query", body, header)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, statusError(res.StatusCode)
	}
	var decoded struct {
		Results []statsResult `json:"results"`
	}
	if err := json.NewDecoder(res.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("unreadable answer from plausible: %w", err)
	}
	return decoded.Results, nil
}

// Rows asks the Stats API for the same daily totals the database would have.
// noClicks is true when Plausible refused the click query.
func (p *Plausible) Rows(ctx context.Context, shelfIds []string, from, to string) (rows []model.AnalyticsRow, noClicks bool, err error) {
	if len(shelfIds) == 0 {
		return []model.AnalyticsRow{}, false, nil
	}
	key := from + " " + to + " " + strings.Join(shelfIds, ",")
	p.mu.Lock()
	hit, ok := p.cache[key]
	p.mu.Unlock()
	if ok && time.Since(hit.at) < cacheFor {
		return hit.rows, hit.noClick, nil
	}

	views := make([]string, len(shelfIds))
	clicks := make([]string, len(shelfIds))
	for i, id := range shelfIds {
		views[i], clicks[i] = viewPage(id), linksPage(id)
	}
	viewFilter := []any{[]any{"is", "event:page", views}}
	clickFilter := []any{[]any{"is", "event:goal", []string{ClickGoal}}, []any{"contains", "event:page", clicks}}

	ask := func(metrics, dimensions []string, filters []any, add func(shelfId, rest string, r statsResult)) error {
		var results []statsResult
		for page := range maxPages {
			answer, err := p.query(ctx, map[string]any{
				"site_id":    p.siteId,
				"metrics":    metrics,
				"dimensions": dimensions,
				"filters":    filters,
				"date_range": []string{from, to},
				"pagination": map[string]int{"limit": pageSize, "offset": page * pageSize},
			})
			if err != nil {
				return err
			}
			results = append(results, answer...)
			if len(answer) < pageSize {
				break
			}
		}
		for _, r := range results {
			if len(r.Dimensions) != len(dimensions) || len(r.Metrics) != len(metrics) {
				continue
			}
			// event:page is the last dimension of every query.
			parts := strings.Split(r.Dimensions[len(r.Dimensions)-1], "/")
			if len(parts) >= 4 {
				rest := ""
				if len(parts) > 4 {
					rest = parts[4]
				}
				add(parts[2], rest, r)
			}
		}
		return nil
	}
	add := func(shelfId, day, kind, item string, total float64) {
		rows = append(rows, model.AnalyticsRow{ShelfId: shelfId, Day: day, Kind: kind, Item: item, Total: int64(total)})
	}
	rows = []model.AnalyticsRow{}

	if err := ask([]string{"pageviews", "visitors"}, []string{"time:day", "event:page"}, viewFilter, func(id, _ string, r statsResult) {
		add(id, r.Dimensions[0], model.AnalyticsView, "", r.Metrics[0])
		add(id, r.Dimensions[0], model.AnalyticsVisitor, "", r.Metrics[1])
	}); err != nil {
		return nil, false, err
	}
	// Referrers and countries are totals of the range, they are filed under its last day.
	if err := ask([]string{"pageviews"}, []string{"visit:source", "event:page"}, viewFilter, func(id, _ string, r statsResult) {
		source := r.Dimensions[0]
		if source == "Direct / None" {
			source = ""
		}
		add(id, to, model.AnalyticsReferer, source, r.Metrics[0])
	}); err != nil {
		return nil, false, err
	}
	if err := ask([]string{"pageviews"}, []string{"visit:country", "event:page"}, viewFilter, func(id, _ string, r statsResult) {
		if len(r.Dimensions[0]) == 2 {
			add(id, to, model.AnalyticsCountry, r.Dimensions[0], r.Metrics[0])
		}
	}); err != nil {
		return nil, false, err
	}
	err = ask([]string{"events"}, []string{"time:day", "event:page"}, clickFilter, func(id, link string, r statsResult) {
		add(id, r.Dimensions[0], model.AnalyticsLink, link, r.Metrics[0])
	})
	if status, ok := err.(statusError); ok && status == http.StatusBadRequest {
		noClicks, err = true, nil
	}
	if err != nil {
		return nil, false, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	for k, v := range p.cache {
		if time.Since(v.at) >= cacheFor {
			delete(p.cache, k)
		}
	}
	p.cache[key] = cached{at: time.Now(), rows: rows, noClick: noClicks}
	return rows, noClicks, nil
}

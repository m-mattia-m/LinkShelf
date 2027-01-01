//go:generate mockgen -source=analytics.go -destination=mocks/analytics_service.go -package=mocks

package domain

import (
	"backend/internal/config"
	"backend/internal/infrastructure/analytics"
	"backend/internal/infrastructure/api/model"
	"backend/internal/infrastructure/repository"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"golang.org/x/net/idna"
)

const (
	dayFormat = "2006-01-02"
	// maxRanked bounds the links, referrers and countries of a report.
	maxRanked = 100
	// sessionEvents and maxSessions bound the session list of a report.
	sessionEvents = 1000
	maxSessions   = 50
)

// Visit is one request of a public shelf page.
type Visit struct {
	ShelfId   string
	LinkId    string
	Referrer  string
	UserAgent string
	Ip        string
	// Country is what a trusted proxy said, "" to look the address up.
	Country string
	// OptedOut is true when the browser asks not to be tracked.
	OptedOut bool
}

type AnalyticsService interface {
	// Track records the visit. Bots, opted out visitors and unknown shelves or links
	// are ignored without an error.
	Track(visit Visit) error
	// Report covers the last days, of one shelf or of all the caller's own.
	Report(ctx context.Context, callerUserId string, isAdmin bool, shelfId string, days int) (*model.AnalyticsReport, error)
	// Maintain adds up finished days and deletes what is older than the retention.
	Maintain() error
}

type analyticsServiceImpl struct {
	Repository *repository.Repository
	Domain     *Service
	now        func() time.Time

	mu      sync.Mutex
	saltDay string
	salt    string

	budget dailyBudget
}

// dailyBudget bounds how many events are recorded per day, so that nobody can fill
// the disk. It counts in memory: every replica has its own, and a restart resets it.
type dailyBudget struct {
	mu      sync.Mutex
	day     string
	total   int
	shelves map[string]int
}

// take counts one event of the shelf, false once a limit is reached. 0 means no limit.
func (b *dailyBudget) take(day, shelfId string, perDay, perShelf int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.day != day {
		b.day, b.total, b.shelves = day, 0, map[string]int{}
	}
	if (perDay > 0 && b.total >= perDay) || (perShelf > 0 && b.shelves[shelfId] >= perShelf) {
		return false
	}
	b.total++
	b.shelves[shelfId]++
	if b.total == perDay {
		zap.L().Warn("analytics.limits.eventsPerDay is reached, further events of today are dropped")
	}
	if b.shelves[shelfId] == perShelf {
		zap.L().Warn("analytics.limits.eventsPerShelfPerDay is reached", zap.String("shelfId", shelfId))
	}
	return true
}

func NewAnalyticsService(repository *repository.Repository, domain *Service) AnalyticsService {
	return &analyticsServiceImpl{Repository: repository, Domain: domain, now: time.Now}
}

var (
	hostPattern = regexp.MustCompile(`^[a-z0-9._:-]+$`)
	// Two letters, which also leaves out Cloudflare's T1 (Tor).
	countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)
)

// botMarks are parts of the user agents of crawlers, previews and scripts.
var botMarks = []string{"bot", "crawl", "spider", "slurp", "preview", "facebookexternalhit", "headless", "curl/", "wget/", "python-", "go-http-client"}

func isBot(userAgent string) bool {
	lower := strings.ToLower(userAgent)
	return lower == "" || slices.ContainsFunc(botMarks, func(mark string) bool { return strings.Contains(lower, mark) })
}

// referrerHost keeps only the host of a referrer, the rest may hold personal data.
func referrerHost(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	// Punycode, so that look-alike names stay apart in every database collation.
	host, err = idna.ToASCII(host)
	if err != nil || len(host) > 253 || !hostPattern.MatchString(host) {
		return ""
	}
	return host
}

func countryCode(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	// XX and T1 are Cloudflare's "unknown" and "Tor".
	if !countryPattern.MatchString(code) || code == "XX" {
		return ""
	}
	return code
}

func (s *analyticsServiceImpl) Track(v Visit) error {
	if !config.Bool("analytics.enabled") || v.OptedOut || isBot(v.UserAgent) {
		return nil
	}
	shelf, err := s.Repository.ShelfRepository.Get(v.ShelfId)
	if err != nil || shelf == nil {
		return err
	}
	title := ""
	if v.LinkId != "" {
		titles, err := s.Repository.AnalyticsRepository.LinkTitles([]string{shelf.Id})
		if err != nil {
			return err
		}
		var known bool
		if title, known = titles[v.LinkId]; !known {
			return nil
		}
	}
	now := s.now().UTC()
	day := now.Format(dayFormat)
	if !s.budget.take(day, shelf.Id, config.Int("analytics.limits.eventsPerDay"), config.Int("analytics.limits.eventsPerShelfPerDay")) {
		return nil
	}
	referrer := referrerHost(v.Referrer)

	if p := s.Domain.Plausible; p != nil {
		p.Send(analytics.Event{ShelfId: shelf.Id, LinkId: v.LinkId, LinkTitle: title, Referrer: referrer, UserAgent: v.UserAgent, Ip: v.Ip})
	}
	if !config.Bool("analytics.internal") {
		return nil
	}

	session, err := s.sessionId(day, shelf.Id, v.Ip, v.UserAgent)
	if err != nil {
		return err
	}
	country := countryCode(v.Country)
	if country == "" && s.Domain.GeoIP != nil {
		country = countryCode(s.Domain.GeoIP.Country(v.Ip))
	}
	kind := model.AnalyticsView
	if v.LinkId != "" {
		kind = model.AnalyticsClick
	}
	return s.Repository.AnalyticsRepository.Insert(model.AnalyticsEvent{
		ShelfId: shelf.Id, LinkId: v.LinkId, Kind: kind, SessionId: session,
		Referrer: referrer, Country: country, Day: day, CreatedAt: now.Unix(),
	})
}

// sessionId is the same for one browser on one shelf for one day. Its salt is thrown
// away afterwards, so the id cannot be traced back to an address.
func (s *analyticsServiceImpl) sessionId(day, shelfId, ip, userAgent string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saltDay != day {
		random := make([]byte, 32)
		if _, err := rand.Read(random); err != nil {
			return "", err
		}
		salt, err := s.Repository.AnalyticsRepository.DailySalt(day, hex.EncodeToString(random))
		if err != nil {
			return "", err
		}
		s.saltDay, s.salt = day, salt
	}
	mac := hmac.New(sha256.New, []byte(s.salt))
	mac.Write([]byte(shelfId + "\x00" + ip + "\x00" + userAgent))
	return hex.EncodeToString(mac.Sum(nil))[:32], nil
}

// Maintain also runs while analytics are off, so that what was recorded before still expires.
func (s *analyticsServiceImpl) Maintain() error {
	rawDays, totalsDays := config.Int("analytics.retention.rawDays"), config.Int("analytics.retention.totalsDays")
	if rawDays < 1 || totalsDays < rawDays {
		return nil
	}
	now := s.now().UTC()
	// Some slack, so that no event of yesterday is still on its way.
	if err := s.Repository.AnalyticsRepository.Rollup(now.Add(-10 * time.Minute).Format(dayFormat)); err != nil {
		return fmt.Errorf("could not add up the analytics: %w", err)
	}
	return s.Repository.AnalyticsRepository.Purge(
		now.AddDate(0, 0, -rawDays).Format(dayFormat),
		now.AddDate(0, 0, -totalsDays).Format(dayFormat),
		now.Format(dayFormat),
	)
}

// RunAnalyticsMaintenance calls Maintain now and every hour until ctx is done.
func RunAnalyticsMaintenance(ctx context.Context, service AnalyticsService) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := service.Maintain(); err != nil {
			zap.L().Warn("analytics maintenance failed", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// AnalyticsDashboardSource is where reports come from, "" when there are none.
func AnalyticsDashboardSource() string {
	switch {
	case !config.Bool("analytics.enabled"):
		return ""
	case config.Bool("analytics.internal"):
		return model.AnalyticsSourceInternal
	case config.Bool("analytics.plausible.enabled") && config.String("analytics.plausible.apiKey") != "":
		return model.AnalyticsSourcePlausible
	}
	return ""
}

func (s *analyticsServiceImpl) Report(ctx context.Context, callerUserId string, isAdmin bool, shelfId string, days int) (*model.AnalyticsReport, error) {
	source := AnalyticsDashboardSource()
	if source == "" || (source == model.AnalyticsSourcePlausible && s.Domain.Plausible == nil) {
		return nil, ErrNotFound
	}

	var shelves []model.Shelf
	if shelfId == "" {
		own, err := s.Repository.ShelfRepository.ListByUserId(callerUserId)
		if err != nil {
			return nil, err
		}
		shelves = own
	} else {
		shelf, err := s.Repository.ShelfRepository.Get(shelfId)
		if err != nil {
			return nil, err
		}
		if shelf == nil {
			return nil, ErrNotFound
		}
		if !isAdmin && shelf.UserId != callerUserId {
			return nil, ErrForbidden
		}
		shelves = []model.Shelf{*shelf}
	}

	now := s.now().UTC()
	if source == model.AnalyticsSourceInternal {
		days = min(days, config.Int("analytics.retention.totalsDays"))
	}
	from, to := now.AddDate(0, 0, 1-days).Format(dayFormat), now.Format(dayFormat)

	ids := make([]string, len(shelves))
	for i, shelf := range shelves {
		ids[i] = shelf.Id
	}
	slices.Sort(ids)

	report := &model.AnalyticsReport{Source: source, From: from, To: to, Sessions: []model.AnalyticsSession{}}
	var rows []model.AnalyticsRow
	var err error
	if source == model.AnalyticsSourceInternal {
		rows, err = s.Repository.AnalyticsRepository.Rows(ids, from)
	} else {
		rows, report.ClicksUnavailable, err = s.Domain.Plausible.Rows(ctx, ids, from, to)
	}
	if err != nil {
		return nil, err
	}
	titles, err := s.Repository.AnalyticsRepository.LinkTitles(ids)
	if err != nil {
		return nil, err
	}
	addUp(report, shelves, titles, rows, now, days)

	if source == model.AnalyticsSourceInternal && shelfId != "" {
		events, err := s.Repository.AnalyticsRepository.Events(shelfId, from, sessionEvents)
		if err != nil {
			return nil, err
		}
		report.Sessions = sessions(events, titles)
	}
	return report, nil
}

// addUp fills the totals and lists of the report from the daily rows.
func addUp(report *model.AnalyticsReport, shelves []model.Shelf, titles map[string]string, rows []model.AnalyticsRow, now time.Time, days int) {
	byDay := map[string]*model.AnalyticsDay{}
	report.Days = make([]model.AnalyticsDay, days)
	for i := range report.Days {
		report.Days[i].Day = now.AddDate(0, 0, i+1-days).Format(dayFormat)
		byDay[report.Days[i].Day] = &report.Days[i]
	}
	byShelf := map[string]*model.AnalyticsShelf{}
	report.Shelves = make([]model.AnalyticsShelf, len(shelves))
	for i, shelf := range shelves {
		report.Shelves[i] = model.AnalyticsShelf{ShelfId: shelf.Id, Title: shelf.Title}
		byShelf[shelf.Id] = &report.Shelves[i]
	}
	links, referrers, countries := map[string]int64{}, map[string]int64{}, map[string]int64{}

	for _, row := range rows {
		shelf, day := byShelf[row.ShelfId], byDay[row.Day]
		// Plausible reports in the time zone of its site, which may be a day off.
		if day == nil {
			day = &model.AnalyticsDay{}
		}
		if shelf == nil {
			continue
		}
		switch row.Kind {
		case model.AnalyticsView:
			report.Views += row.Total
			day.Views += row.Total
			shelf.Views += row.Total
		case model.AnalyticsVisitor:
			report.Visitors += row.Total
			day.Visitors += row.Total
			shelf.Visitors += row.Total
		case model.AnalyticsLink:
			report.Clicks += row.Total
			day.Clicks += row.Total
			shelf.Clicks += row.Total
			links[row.Item] += row.Total
		case model.AnalyticsReferer:
			referrers[row.Item] += row.Total
		case model.AnalyticsCountry:
			countries[row.Item] += row.Total
		}
	}

	slices.SortStableFunc(report.Shelves, func(a, b model.AnalyticsShelf) int { return int(b.Views - a.Views) })
	report.Links = []model.AnalyticsLinkTotal{}
	for _, c := range top(counts(links)) {
		report.Links = append(report.Links, model.AnalyticsLinkTotal{LinkId: c.Name, Title: titles[c.Name], Clicks: c.Count})
	}
	report.Referrers, report.Countries = top(counts(referrers)), top(counts(countries))
}

func top(sorted []model.AnalyticsCount) []model.AnalyticsCount {
	return sorted[:min(len(sorted), maxRanked)]
}

// counts sorts by count, then name.
func counts(totals map[string]int64) []model.AnalyticsCount {
	result := []model.AnalyticsCount{}
	for name, count := range totals {
		result = append(result, model.AnalyticsCount{Name: name, Count: count})
	}
	slices.SortFunc(result, func(a, b model.AnalyticsCount) int {
		if a.Count != b.Count {
			return int(b.Count - a.Count)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return result
}

// sessions groups events, given newest first, into the latest sessions.
func sessions(events []model.AnalyticsEvent, titles map[string]string) []model.AnalyticsSession {
	result := []model.AnalyticsSession{}
	index := map[string]int{}
	for _, e := range events {
		i, ok := index[e.SessionId]
		if !ok {
			if len(result) == maxSessions {
				continue
			}
			i = len(result)
			index[e.SessionId] = i
			result = append(result, model.AnalyticsSession{
				Id: e.SessionId[:min(8, len(e.SessionId))], ShelfId: e.ShelfId, Clicks: []model.AnalyticsSessionClick{},
			})
		}
		// Older events come later, the oldest one says how the session began.
		result[i].StartedAt, result[i].Referrer, result[i].Country = e.CreatedAt, e.Referrer, e.Country
		if e.Kind == model.AnalyticsClick {
			result[i].Clicks = slices.Insert(result[i].Clicks, 0, model.AnalyticsSessionClick{LinkId: e.LinkId, Title: titles[e.LinkId], At: e.CreatedAt})
		}
	}
	return result
}

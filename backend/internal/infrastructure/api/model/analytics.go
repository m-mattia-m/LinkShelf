package model

// Kinds of analytics events and rows.
const (
	AnalyticsView    = "view"
	AnalyticsClick   = "click"
	AnalyticsVisitor = "visitor"
	AnalyticsLink    = "link"
	AnalyticsReferer = "referrer"
	AnalyticsCountry = "country"
)

// AnalyticsOtherReferrers is the name under which rare referrers are added up.
const AnalyticsOtherReferrers = "(other)"

// Where the dashboard reads its numbers from.
const (
	AnalyticsSourceInternal  = "internal"
	AnalyticsSourcePlausible = "plausible"
)

// AnalyticsEvent is one stored visit or click.
type AnalyticsEvent struct {
	ShelfId   string
	LinkId    string
	Kind      string // view or click
	SessionId string
	Referrer  string
	Country   string
	Day       string // UTC, 2006-01-02
	CreatedAt int64
}

// AnalyticsRow is a total of one shelf on one day.
type AnalyticsRow struct {
	ShelfId string
	Day     string
	Kind    string // view, visitor, link, referrer or country
	Item    string // link id, referrer host or country code
	Total   int64
}

type AnalyticsEventBody struct {
	ShelfId  string `json:"shelfId" required:"true" maxLength:"36"`
	LinkId   string `json:"linkId,omitempty" maxLength:"36" doc:"The clicked link. Without one the event is a visit of the shelf."`
	Referrer string `json:"referrer,omitempty" maxLength:"2048" doc:"document.referrer of the visitor."`
}

type AnalyticsEventRequest struct {
	Body AnalyticsEventBody
}

type AnalyticsCount struct {
	Name  string `json:"name" doc:"Empty for visits without a referrer."`
	Count int64  `json:"count"`
}

type AnalyticsDay struct {
	Day      string `json:"day"`
	Views    int64  `json:"views"`
	Visitors int64  `json:"visitors"`
	Clicks   int64  `json:"clicks"`
}

type AnalyticsShelf struct {
	ShelfId  string `json:"shelfId"`
	Title    string `json:"title"`
	Views    int64  `json:"views"`
	Visitors int64  `json:"visitors"`
	Clicks   int64  `json:"clicks"`
}

type AnalyticsLinkTotal struct {
	LinkId string `json:"linkId"`
	Title  string `json:"title" doc:"Empty once the link was deleted."`
	Clicks int64  `json:"clicks"`
}

type AnalyticsSessionClick struct {
	LinkId string `json:"linkId"`
	Title  string `json:"title"`
	At     int64  `json:"at" doc:"Unix seconds."`
}

// AnalyticsSession is what one anonymous visitor did on a shelf on one day.
type AnalyticsSession struct {
	Id        string                  `json:"id"`
	ShelfId   string                  `json:"shelfId"`
	StartedAt int64                   `json:"startedAt" doc:"Unix seconds."`
	Referrer  string                  `json:"referrer"`
	Country   string                  `json:"country"`
	Clicks    []AnalyticsSessionClick `json:"clicks"`
}

type AnalyticsReport struct {
	Source   string               `json:"source" enum:"internal,plausible"`
	From     string               `json:"from"`
	To       string               `json:"to"`
	Views    int64                `json:"views"`
	Visitors int64                `json:"visitors" doc:"Unique visitors per day, added up."`
	Clicks   int64                `json:"clicks"`
	Days     []AnalyticsDay       `json:"days"`
	Shelves  []AnalyticsShelf     `json:"shelves"`
	Links    []AnalyticsLinkTotal `json:"links"`
	// Referrers and countries are sorted by count.
	Referrers []AnalyticsCount `json:"referrers"`
	Countries []AnalyticsCount `json:"countries"`
	// Sessions are the latest ones, only for a single shelf with the internal source.
	Sessions          []AnalyticsSession `json:"sessions"`
	ClicksUnavailable bool               `json:"clicksUnavailable" doc:"Plausible refused the click query, usually because its goal is missing."`
}

type AnalyticsReportRequest struct {
	Days    int    `query:"days" default:"30" minimum:"1" maximum:"730"`
	ShelfId string `query:"shelfId" doc:"Only this shelf. Without it, all of your own shelves."`
}

type AnalyticsReportResponse struct {
	Body AnalyticsReport
}

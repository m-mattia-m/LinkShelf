package model

// PublicShelf is the subset of a shelf visible to anonymous visitors.
type PublicShelf struct {
	Id          string            `json:"id" bson:"id"`
	Title       string            `json:"title" bson:"title"`
	Description string            `json:"description" bson:"description"`
	Icon        string            `json:"icon" bson:"icon"`
	Path        string            `json:"path" bson:"path"`
	Theme       map[string]string `json:"theme" bson:"theme"`
	// NoIndex renders a "noindex" robots meta tag on the public page.
	NoIndex          bool   `json:"noIndex" bson:"noIndex"`
	FooterEnabled    bool   `json:"footerEnabled" bson:"footerEnabled"`
	FooterCustomText string `json:"footerCustomText" bson:"footerCustomText"`
	// SocialLinks maps a platform to its URL; platforms without one are absent.
	SocialLinks    map[string]string `json:"socialLinks" bson:"socialLinks"`
	SocialInHeader bool              `json:"socialInHeader" bson:"socialInHeader"`
	SocialInFooter bool              `json:"socialInFooter" bson:"socialInFooter"`
	// FaviconUrl and LogoUrl are paths on the API, "" when nothing is uploaded.
	FaviconUrl string `json:"faviconUrl" bson:"faviconUrl"`
	LogoUrl    string `json:"logoUrl" bson:"logoUrl"`
	// AnalyticsEnabled tells the public page to report visits and clicks.
	AnalyticsEnabled bool `json:"analyticsEnabled" bson:"analyticsEnabled"`
}

// Domain states reported by an external controller.
const (
	DomainStatePending = "pending"
	DomainStateReady   = "ready"
	DomainStateError   = "error"
)

// DomainRecord is a DNS record the user has to set for a domain.
type DomainRecord struct {
	Type  string `json:"type" bson:"type" required:"true" maxLength:"16" example:"TXT"`
	Name  string `json:"name" bson:"name" required:"true" maxLength:"255" example:"_linkshelf-challenge.profile.example.com"`
	Value string `json:"value" bson:"value" required:"true" maxLength:"1024"`
}

// DomainStatus is what an external controller reported about a shelf's domain.
// LinkShelf attaches no meaning to Reason, Message and Records, it only shows them.
type DomainStatus struct {
	State   string         `json:"state" bson:"state" enum:"pending,ready,error"`
	Reason  string         `json:"reason" bson:"reason" doc:"A machine readable code, for example txt_missing. Translated by the frontend, unknown values fall back to message."`
	Message string         `json:"message" bson:"message" doc:"Optional free text fallback for reason."`
	Records []DomainRecord `json:"records" bson:"records" doc:"The DNS records to set, shown as they are."`
}

type Shelf struct {
	PublicShelf
	// DomainId is the owner's domain the shelf is served on, "" for the instance itself.
	DomainId string `json:"domainId" bson:"domainId"`
	// Domain is that domain's name.
	Domain string `json:"domain" bson:"domain"`
	UserId string `json:"userId" bson:"userId"`
	// Username is used to build /<username>/<path> URLs.
	Username string `json:"username" bson:"username"`
	// CreatedWithUserBasedPaths records app.userBasedPaths at creation, to detect URL changes.
	CreatedWithUserBasedPaths bool `json:"createdWithUserBasedPaths" bson:"createdWithUserBasedPaths"`
	// ThemeId is the selected theme's id ("" if none selected).
	ThemeId string `json:"themeId" bson:"themeId"`
	// DomainStatus is nil until an external controller reported one for the domain.
	DomainStatus *DomainStatus `json:"domainStatus,omitempty" bson:"domainStatus" doc:"What an external controller reported about the domain, if one is set up."`
	// ThemeMissing is true when ThemeId is set but the theme no longer exists.
	ThemeMissing bool `json:"themeMissing" bson:"themeMissing"`
	// FaviconFile and LogoFile are the storage keys of the uploaded images.
	FaviconFile string `json:"-" bson:"-"`
	LogoFile    string `json:"-" bson:"-"`
}

type ShelfBase struct {
	Title string `json:"title" bson:"title" required:"true" minLength:"1"`
	// At least one of Path and DomainId must be set; ShelfService enforces it.
	Path             string            `json:"path" bson:"path" required:"false" pattern:"^[a-zA-Z0-9-]*$" patternDescription:"letters, numbers, and hyphens only"`
	DomainId         string            `json:"domainId" bson:"domainId" required:"false" doc:"One of the owner's domains to serve the shelf on. Without a path the shelf is the root of that domain, which only one shelf can be."`
	Description      string            `json:"description" bson:"description" required:"false"`
	ThemeId          string            `json:"themeId" bson:"themeId" required:"false"`
	Icon             string            `json:"icon" bson:"icon" required:"false"`
	NoIndex          bool              `json:"noIndex" bson:"noIndex" required:"false" doc:"When true, the shelf's public page asks search engines not to index it. The instance itself, and every other shelf, is unaffected."`
	FooterEnabled    bool              `json:"footerEnabled" bson:"footerEnabled" required:"false" doc:"Whether the shelf's public page shows a footer at all. Defaults to true - the shelf's public page shows the default \"Powered by LinkShelf\" footer, or FooterCustomText when set."`
	SocialLinks      map[string]string `json:"socialLinks,omitempty" bson:"socialLinks" required:"false" doc:"Social profiles by platform: instagram, facebook, linkedin, x, youtube, tiktok, github, threads, bluesky, mastodon, twitch, telegram, email or website. A value is a URL or a username. Empty values are dropped."`
	SocialInHeader   bool              `json:"socialInHeader" bson:"socialInHeader" required:"false" doc:"Show the social icons under the shelf's title."`
	SocialInFooter   bool              `json:"socialInFooter" bson:"socialInFooter" required:"false" doc:"Show the social icons in the footer."`
	FooterCustomText string            `json:"footerCustomText" bson:"footerCustomText" required:"false" maxLength:"500" doc:"Optional custom text shown in the footer instead of \"Powered by LinkShelf\", when FooterEnabled is true. Rendered as a restricted subset of Markdown: bold, italic, and links only."`
}

type ShelfRequestBody struct {
	Body ShelfBase `json:"body" bson:"body"`
}

type ShelfRequestFilter struct {
	ShelfId string `path:"shelfId"`
}

type ShelfPathFilter struct {
	Path string `path:"path"`
}

type ShelfDomainFilter struct {
	Domain string `path:"domain"`
}

type ShelfDomainPathFilter struct {
	Domain string `path:"domain"`
	Path   string `path:"path"`
}

type ShelfUsernamePathFilter struct {
	Username string `path:"username"`
	Path     string `path:"path"`
}

type ShelfFilterFilterAndBody struct {
	ShelfRequestFilter
	Body ShelfBase `json:"body" bson:"body"`
}

type ShelfResponse struct {
	Body Shelf `json:"body" bson:"body"`
}

type ShelfListResponse struct {
	Body []Shelf `json:"body" bson:"body"`
}

type PublicShelfResponse struct {
	Body PublicShelf `json:"body" bson:"body"`
}

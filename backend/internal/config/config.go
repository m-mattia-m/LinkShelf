package config

import (
	"flag"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// configFileEnvVar names an optional config file that overrides the default.
const configFileEnvVar = "CONFIGURATION_FILE_PATH"

var searchPaths = []string{".", "..", "../..", "../../..", "../../../..", "backend", "./backend"}

var k = koanf.New(".")

// SidebarLink is an external link shown in the dashboard sidebar.
type SidebarLink struct {
	Name string `yaml:"name"`
	Url  string `yaml:"url"`
	Icon string `yaml:"icon"`
}

// WebhookEndpoint is one receiver of outbound webhooks.
type WebhookEndpoint struct {
	Url string `yaml:"url"`
	// Secret signs every delivery. A value of the form ${NAME} is read from the environment.
	Secret string `yaml:"secret" json:"-"`
	// Events lists the event types to send, "*" for all.
	Events []string `yaml:"events"`
}

// Configuration mirrors config.default.yaml.
type Configuration struct {
	App struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
		Environment string `yaml:"environment"`
		Logo        string `yaml:"logo"`
		// FrontendUrl is the canonical address that email links point to.
		FrontendUrl string `yaml:"frontendUrl"`
		// AdditionalOrigins are other origins the frontend is served on.
		AdditionalOrigins []string `yaml:"additionalOrigins"`
		// UserBasedPaths switches shelf URLs from /<path> to /<username>/<path>.
		UserBasedPaths bool `yaml:"userBasedPaths"`
		// StrictOrigins restricts CORS to known origins and requests to Server.Host.
		StrictOrigins bool `yaml:"strictOrigins"`
		// SidebarLinks are external links in the dashboard sidebar.
		SidebarLinks []SidebarLink `yaml:"sidebarLinks"`
	} `yaml:"app"`
	Server struct {
		Scheme         string   `yaml:"scheme"`
		Host           string   `yaml:"host"`
		Port           int      `yaml:"port"`
		TrustedProxies []string `yaml:"trustedProxies"`
	} `yaml:"server"`
	Database struct {
		Engine   string `yaml:"engine"`
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Username string `yaml:"username"`
		// Password is excluded from JSON so it never ends up in a log line.
		Password string `yaml:"password" json:"-"`
		Name     string `yaml:"name"`
		Params   string `yaml:"params"`
	} `yaml:"database"`
	Logging struct {
		Level string `yaml:"level"`
	} `yaml:"logging"`
	Domain struct {
		Openapi struct {
			UsePort bool `yaml:"usePort"`
		} `yaml:"openapi"`
	} `yaml:"domain"`
	Themes struct {
		// Directory of instance-theme YAML files, read at startup. Empty to skip.
		Directory string `yaml:"directory"`
	} `yaml:"themes"`
	Assets struct {
		// Directory of static files served at BasePath. Empty to skip.
		Directory string `yaml:"directory"`
		BasePath  string `yaml:"basePath"`
	} `yaml:"assets"`
	Storage struct {
		// Type is "local" (default) or "s3".
		Type string `yaml:"type"`
		// MaxUploadBytes limits one uploaded image, 1 MiB by default.
		MaxUploadBytes int `yaml:"maxUploadBytes"`
		Local          struct {
			Directory string `yaml:"directory"`
		} `yaml:"local"`
		S3 struct {
			Endpoint        string `yaml:"endpoint"`
			Region          string `yaml:"region"`
			Bucket          string `yaml:"bucket"`
			Prefix          string `yaml:"prefix"`
			AccessKeyId     string `yaml:"accessKeyId" json:"-"`
			SecretAccessKey string `yaml:"secretAccessKey" json:"-"`
			UsePathStyle    bool   `yaml:"usePathStyle"`
		} `yaml:"s3"`
	} `yaml:"storage"`
	Authentication struct {
		Type                      string `yaml:"type"`
		JwtSecret                 string `yaml:"jwtSecret" json:"-"`
		AccessTokenExpiryMinutes  int    `yaml:"accessTokenExpiryMinutes"`
		RefreshTokenExpiryMinutes int    `yaml:"refreshTokenExpiryMinutes"`
		BootstrapAdmin            struct {
			Email    string `yaml:"email"`
			Password string `yaml:"password" json:"-"`
			Username string `yaml:"username"`
		} `yaml:"bootstrapAdmin"`
		Oidc struct {
			Issuer       string `yaml:"issuer"`
			ClientId     string `yaml:"clientId"`
			ClientSecret string `yaml:"clientSecret" json:"-"`
			RedirectUrl  string `yaml:"redirectUrl"`
			// ExtraScopes are requested on top of openid, profile and email.
			ExtraScopes []string `yaml:"extraScopes"`
			// AdditionalRedirectUrls are further redirect URLs a client may ask for with
			// ?redirect_url=, e.g. a separate site which signs in through the same OIDC
			// client. Exact match only.
			AdditionalRedirectUrls []string `yaml:"additionalRedirectUrls"`
		} `yaml:"oidc"`
		// LocalAuthEnabled gates password login, registration and reset. Only false with OIDC.
		LocalAuthEnabled bool `yaml:"localAuthEnabled"`
		// RegistrationEnabled gates self-registration only.
		RegistrationEnabled bool `yaml:"registrationEnabled"`
		EmailVerification   struct {
			Enabled bool `yaml:"enabled"`
			// TokenExpiryHours is how long a verification/invite link stays valid.
			TokenExpiryHours int `yaml:"tokenExpiryHours"`
		} `yaml:"emailVerification"`
		PasswordReset struct {
			Enabled bool `yaml:"enabled"`
			// TokenExpiryMinutes is how long an emailed reset link stays valid.
			TokenExpiryMinutes int `yaml:"tokenExpiryMinutes"`
		} `yaml:"passwordReset"`
		// ServiceToken is a static credential for an external service. Scopes decide
		// which service endpoints it may call.
		ServiceToken struct {
			Enabled bool   `yaml:"enabled"`
			Token   string `yaml:"token" json:"-"`
			// Scopes defaults to ["limits"].
			Scopes []string `yaml:"scopes"`
		} `yaml:"serviceToken"`
	} `yaml:"authentication"`
	Limits struct {
		// DefaultMaxShelves is copied onto new users. Empty means unlimited.
		DefaultMaxShelves any `yaml:"defaultMaxShelves"`
		// UpgradeUrl is shown when a user hits a limit. Optional.
		UpgradeUrl string `yaml:"upgradeUrl"`
	} `yaml:"limits"`
	CustomDomains struct {
		// RequireReady serves a domain only while its status is "ready", and applies
		// "one domain, one shelf" only among ready domains.
		RequireReady bool `yaml:"requireReady"`
		// Dns is where owners have to point their domains, shown in the DNS guide.
		Dns struct {
			// Cname is the host name for subdomains. Empty: the frontend's own host.
			Cname string `yaml:"cname"`
			Ipv4  string `yaml:"ipv4"`
			Ipv6  string `yaml:"ipv6"`
		} `yaml:"dns"`
	} `yaml:"customDomains"`
	Analytics struct {
		// Enabled records visits and link clicks of public shelves.
		Enabled bool `yaml:"enabled"`
		// Internal keeps them in the database. Off, only Plausible gets them.
		Internal  bool `yaml:"internal"`
		Retention struct {
			RawDays    int `yaml:"rawDays"`
			TotalsDays int `yaml:"totalsDays"`
		} `yaml:"retention"`
		Limits struct {
			EventsPerDay         int `yaml:"eventsPerDay"`
			EventsPerShelfPerDay int `yaml:"eventsPerShelfPerDay"`
		} `yaml:"limits"`
		Geoip struct {
			Database      string `yaml:"database"`
			CountryHeader string `yaml:"countryHeader"`
		} `yaml:"geoip"`
		Plausible struct {
			Enabled bool   `yaml:"enabled"`
			Host    string `yaml:"host"`
			SiteId  string `yaml:"siteId"`
			// ApiKey is only needed to show Plausible's numbers in the dashboard.
			ApiKey string `yaml:"apiKey" json:"-"`
		} `yaml:"plausible"`
	} `yaml:"analytics"`
	Webhooks struct {
		Enabled   bool              `yaml:"enabled"`
		Endpoints []WebhookEndpoint `yaml:"endpoints"`
	} `yaml:"webhooks"`
	Smtp struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Username string `yaml:"username"`
		Password string `yaml:"password" json:"-"`
		From     string `yaml:"from"`
		// FromName is the optional display name in the From header.
		FromName string `yaml:"fromName"`
		// TlsMode is "none", "starttls" or "tls" (default).
		TlsMode string `yaml:"tlsMode"`
	} `yaml:"smtp"`
}

// LoadConfig loads config.default.yaml (config.test.yaml under go test), then
// CONFIGURATION_FILE_PATH, then env vars (database.host -> DATABASE_HOST).
func LoadConfig() error {
	baseName := "config.default.yaml"
	if isRunningTests() {
		baseName = "config.test.yaml"
	}

	basePath, err := findConfigFile(baseName)
	if err != nil {
		return err
	}
	if err := k.Load(file.Provider(basePath), yaml.Parser()); err != nil {
		return err
	}

	// An explicitly set path must exist.
	if path := strings.TrimSpace(os.Getenv(configFileEnvVar)); path != "" {
		if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
			return fmt.Errorf("load %s=%q: %w", configFileEnvVar, path, err)
		}
	}

	if err := k.Load(env.ProviderWithValue("", ".", envValueMapper(k)), nil); err != nil {
		return err
	}

	return validate()
}

// envKeyMapper maps an env var name to a config key, restoring the casing of known keys.
func envKeyMapper(existing []string) func(string) string {
	byLower := make(map[string]string, len(existing))
	for _, key := range existing {
		byLower[strings.ToLower(key)] = key
	}
	return func(s string) string {
		key := strings.ReplaceAll(strings.ToLower(s), "_", ".")
		if original, ok := byLower[key]; ok {
			return original
		}
		return key
	}
}

// envValueMapper splits list values on commas.
func envValueMapper(k *koanf.Koanf) func(key, value string) (string, interface{}) {
	toKey := envKeyMapper(k.Keys())
	return func(rawKey, rawValue string) (string, interface{}) {
		key := toKey(rawKey)
		switch k.Get(key).(type) {
		case []any, []string:
			parts := strings.Split(rawValue, ",")
			out := make([]string, 0, len(parts))
			for _, part := range parts {
				if part = strings.TrimSpace(part); part != "" {
					out = append(out, part)
				}
			}
			return key, out
		default:
			return key, rawValue
		}
	}
}

func validate() error {
	var cfg Configuration
	if err := k.Unmarshal("", &cfg); err != nil {
		return fmt.Errorf("config does not match the expected structure: %w", err)
	}

	if err := validateJwtSecret(String("authentication.jwtSecret")); err != nil {
		return err
	}
	if err := validateServiceToken(); err != nil {
		return err
	}
	if _, err := DefaultMaxShelves(); err != nil {
		return err
	}
	if err := validateAnalytics(); err != nil {
		return err
	}
	if err := validateWebhooks(); err != nil {
		return err
	}
	if err := validateUpgradeUrl(String("limits.upgradeUrl")); err != nil {
		return err
	}
	if _, err := SidebarLinks(); err != nil {
		return err
	}

	switch strings.ToUpper(String("authentication.type")) {
	case "LOCAL":
		if !LocalAuthEnabled() {
			return fmt.Errorf("authentication.localAuthEnabled can only be false when authentication.type is OIDC, otherwise nobody could sign in")
		}
	case "OIDC":
		// clientSecret is not required: the login flow always uses PKCE.
		if strings.TrimSpace(String("authentication.oidc.issuer")) == "" ||
			strings.TrimSpace(String("authentication.oidc.clientId")) == "" {
			return fmt.Errorf("authentication.oidc.issuer and clientId must be set when authentication.type is OIDC")
		}
		for _, raw := range Strings("authentication.oidc.additionalRedirectUrls") {
			u, err := url.Parse(strings.TrimSpace(raw))
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.Fragment != "" || strings.Contains(raw, "#") {
				return fmt.Errorf("authentication.oidc.additionalRedirectUrls must be full http(s) URLs without a fragment, got %q", raw)
			}
		}
	default:
		return fmt.Errorf("unsupported authentication.type %q, must be LOCAL or OIDC", String("authentication.type"))
	}

	if Bool("app.strictOrigins") {
		frontend, err := url.Parse(strings.TrimSpace(String("app.frontendUrl")))
		if err != nil || (frontend.Scheme != "http" && frontend.Scheme != "https") || frontend.Hostname() == "" {
			return fmt.Errorf("app.frontendUrl must be a full http(s) URL when app.strictOrigins is true, got %q", String("app.frontendUrl"))
		}
		for _, origin := range Strings("app.additionalOrigins") {
			origin = strings.TrimSpace(origin)
			parsed, err := url.Parse(origin)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
				return fmt.Errorf("app.additionalOrigins must be full http(s) URLs, got %q", origin)
			}
		}
		if strings.TrimSpace(String("server.host")) == "" {
			return fmt.Errorf("server.host must be set when app.strictOrigins is true")
		}
	}

	if Bool("authentication.emailVerification.enabled") {
		if strings.TrimSpace(String("smtp.host")) == "" || strings.TrimSpace(String("smtp.from")) == "" {
			return fmt.Errorf("smtp.host and smtp.from must be set when authentication.emailVerification.enabled is true")
		}
	}

	if Bool("authentication.passwordReset.enabled") {
		if strings.TrimSpace(String("smtp.host")) == "" || strings.TrimSpace(String("smtp.from")) == "" {
			return fmt.Errorf("smtp.host and smtp.from must be set when authentication.passwordReset.enabled is true")
		}
	}

	return nil
}

// minJwtSecretBytes matches the 256-bit HS256 key size.
const minJwtSecretBytes = 32

// knownPlaceholderJwtSecrets were shipped in configs or docs and are refused.
var knownPlaceholderJwtSecrets = []string{
	"change-me-to-a-long-random-value-in-production",
	"change-me-to-a-long-random-value",
}

func validateJwtSecret(secret string) error {
	return validateSecret("authentication.jwtSecret", secret)
}

func validateSecret(name, secret string) error {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return fmt.Errorf("%s must be set, e.g. to the output of `openssl rand -base64 48`", name)
	}
	for _, placeholder := range knownPlaceholderJwtSecrets {
		if strings.EqualFold(secret, placeholder) {
			return fmt.Errorf("%s is a publicly known placeholder, set it to a random value, e.g. the output of `openssl rand -base64 48`", name)
		}
	}
	if len(secret) < minJwtSecretBytes {
		return fmt.Errorf("%s must be at least %d bytes long, e.g. the output of `openssl rand -base64 48`", name, minJwtSecretBytes)
	}
	return nil
}

func validateServiceToken() error {
	if !ServiceTokenEnabled() {
		return nil
	}
	token := ServiceToken()
	if err := validateSecret("authentication.serviceToken.token", token); err != nil {
		return err
	}
	if token == strings.TrimSpace(String("authentication.jwtSecret")) {
		return fmt.Errorf("authentication.serviceToken.token must differ from authentication.jwtSecret")
	}
	for _, scope := range Strings("authentication.serviceToken.scopes") {
		if !slices.Contains(ServiceScopes, strings.TrimSpace(scope)) {
			return fmt.Errorf("authentication.serviceToken.scopes contains the unknown scope %q, known scopes: %s", scope, strings.Join(ServiceScopes, ", "))
		}
	}
	return nil
}

// Scopes a service token can hold.
const (
	ScopeLimits             = "limits"
	ScopeDomainsRead        = "domains:read"
	ScopeDomainsWriteStatus = "domains:write-status"
)

// ServiceScopes lists every known scope.
var ServiceScopes = []string{ScopeLimits, ScopeDomainsRead, ScopeDomainsWriteStatus}

// ServiceTokenScopes returns the scopes of the service token, ["limits"] when none are configured.
func ServiceTokenScopes() []string {
	scopes := make([]string, 0)
	for _, scope := range Strings("authentication.serviceToken.scopes") {
		if scope = strings.TrimSpace(scope); scope != "" {
			scopes = append(scopes, scope)
		}
	}
	if len(scopes) == 0 {
		return []string{ScopeLimits}
	}
	return scopes
}

// ServiceTokenHasScope reports whether the service token may use scope.
func ServiceTokenHasScope(scope string) bool {
	return slices.Contains(ServiceTokenScopes(), scope)
}

// CustomDomainsRequireReady reports whether a shelf domain is only served once it is "ready".
func CustomDomainsRequireReady() bool { return Bool("customDomains.requireReady") }

var envSecretPattern = regexp.MustCompile(`^\$\{([A-Za-z_][A-Za-z0-9_]*)\}$`)

// WebhookEndpoints returns the configured endpoints with secrets resolved, nil when webhooks are off.
func WebhookEndpoints() []WebhookEndpoint {
	if !Bool("webhooks.enabled") {
		return nil
	}
	var endpoints []WebhookEndpoint
	_ = k.Unmarshal("webhooks.endpoints", &endpoints)
	for i := range endpoints {
		e := &endpoints[i]
		e.Url, e.Secret = strings.TrimSpace(e.Url), strings.TrimSpace(e.Secret)
		if m := envSecretPattern.FindStringSubmatch(e.Secret); m != nil {
			e.Secret = strings.TrimSpace(os.Getenv(m[1]))
		}
		if len(e.Events) == 0 {
			e.Events = []string{"*"}
		}
	}
	return endpoints
}

func validateWebhooks() error {
	if !Bool("webhooks.enabled") {
		return nil
	}
	for i, e := range WebhookEndpoints() {
		u, err := url.Parse(e.Url)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return fmt.Errorf("webhooks.endpoints[%d].url must be a full http(s) URL, got %q", i, e.Url)
		}
		// Renamed when domains moved to accounts. Failing is better than never calling the hook again.
		if slices.Contains(e.Events, "shelf.domain.changed") {
			return fmt.Errorf("webhooks.endpoints[%d].events: \"shelf.domain.changed\" is now \"domain.changed\" and its payload has domain_id instead of shelf_id", i)
		}
		if err := validateSecret(fmt.Sprintf("webhooks.endpoints[%d].secret", i), e.Secret); err != nil {
			return err
		}
	}
	return nil
}

func validateUpgradeUrl(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return fmt.Errorf("limits.upgradeUrl must be a full http(s) URL, got %q", raw)
	}
	return nil
}

// ServiceTokenEnabled reports whether the service token is switched on (default: false).
// OidcRedirectUrlAllowed reports whether a client may start an OIDC login with
// this redirect URL: the configured one or one of the additional ones, compared
// as a whole so that no prefix or look-alike host passes.
func OidcRedirectUrlAllowed(redirectUrl string) bool {
	if redirectUrl == "" {
		return false
	}
	if redirectUrl == strings.TrimSpace(String("authentication.oidc.redirectUrl")) {
		return true
	}
	for _, allowed := range Strings("authentication.oidc.additionalRedirectUrls") {
		if redirectUrl == strings.TrimSpace(allowed) {
			return true
		}
	}
	return false
}

func ServiceTokenEnabled() bool { return Bool("authentication.serviceToken.enabled") }

// ServiceToken returns the configured token, trimmed.
func ServiceToken() string { return strings.TrimSpace(String("authentication.serviceToken.token")) }

// DefaultMaxShelves returns the shelf limit for new users, nil for unlimited.
func DefaultMaxShelves() (*int, error) {
	const key = "limits.defaultMaxShelves"
	var n int
	switch v := k.Get(key).(type) {
	case nil:
		return nil, nil
	case int:
		n = v
	case int64:
		n = int(v)
	case float64:
		if v != math.Trunc(v) {
			return nil, fmt.Errorf("%s must be a whole number or empty, got %v", key, v)
		}
		n = int(v)
	case string:
		v = strings.TrimSpace(v)
		if v == "" || strings.EqualFold(v, "null") {
			return nil, nil
		}
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("%s must be a whole number or empty, got %q", key, v)
		}
		n = parsed
	default:
		return nil, fmt.Errorf("%s must be a whole number or empty, got %v", key, v)
	}
	if n < 0 {
		return nil, fmt.Errorf("%s must be zero or a positive number, got %d", key, n)
	}
	return &n, nil
}

// SidebarLinks returns the validated app.sidebarLinks, never nil.
func SidebarLinks() ([]SidebarLink, error) {
	links := []SidebarLink{}
	if err := k.Unmarshal("app.sidebarLinks", &links); err != nil {
		return nil, fmt.Errorf("app.sidebarLinks does not match the expected structure: %w", err)
	}
	for i := range links {
		l := &links[i]
		l.Name, l.Url, l.Icon = strings.TrimSpace(l.Name), strings.TrimSpace(l.Url), strings.TrimSpace(l.Icon)
		if l.Name == "" {
			return nil, fmt.Errorf("app.sidebarLinks[%d].name must be set", i)
		}
		u, err := url.Parse(l.Url)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return nil, fmt.Errorf("app.sidebarLinks[%d].url must be a full http(s) URL, got %q", i, l.Url)
		}
	}
	return links, nil
}

// LocalAuthEnabled reports whether local auth is available (default: true).
func LocalAuthEnabled() bool {
	const key = "authentication.localAuthEnabled"
	return !k.Exists(key) || k.Bool(key)
}

func findConfigFile(name string) (string, error) {
	for _, dir := range searchPaths {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("config file %q not found", name)
}

func isRunningTests() bool {
	return flag.Lookup("test.v") != nil
}

// String, Bool, Int and Strings read a value at a dotted path.
func String(path string) string    { return k.String(path) }
func Bool(path string) bool        { return k.Bool(path) }
func Int(path string) int          { return k.Int(path) }
func Strings(path string) []string { return k.Strings(path) }

// Get returns the whole configuration; LoadConfig already validated it.
func Get() Configuration {
	var cfg Configuration
	_ = k.Unmarshal("", &cfg)
	return cfg
}

// Set overrides a single config value, mainly used by tests.
func Set(path string, val any) {
	_ = k.Set(path, val)
}

// Reset clears all loaded configuration, mainly used by tests.
func Reset() {
	k = koanf.New(".")
}

func validateAnalytics() error {
	if !Bool("analytics.enabled") {
		return nil
	}
	plausible := Bool("analytics.plausible.enabled")
	if !Bool("analytics.internal") && !plausible {
		return fmt.Errorf("analytics.enabled needs analytics.internal or analytics.plausible.enabled, otherwise nothing is recorded")
	}
	if Bool("analytics.internal") && (Int("analytics.retention.rawDays") < 1 || Int("analytics.retention.totalsDays") < Int("analytics.retention.rawDays")) {
		return fmt.Errorf("analytics.retention.rawDays must be at least 1 and totalsDays at least as long")
	}
	if Int("analytics.limits.eventsPerDay") < 0 || Int("analytics.limits.eventsPerShelfPerDay") < 0 {
		return fmt.Errorf("analytics.limits must not be negative, 0 means no limit")
	}
	if plausible {
		u, err := url.Parse(strings.TrimSpace(String("analytics.plausible.host")))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return fmt.Errorf("analytics.plausible.host must be a full http(s) URL, got %q", String("analytics.plausible.host"))
		}
		if strings.TrimSpace(String("analytics.plausible.siteId")) == "" {
			return fmt.Errorf("analytics.plausible.siteId must be set when analytics.plausible.enabled is true")
		}
	}
	return nil
}

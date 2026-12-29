package domain

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
)

// socialPlatform turns a username into a profile URL. An empty prefix takes URLs only.
type socialPlatform struct {
	prefix string
}

var socialPlatforms = map[string]socialPlatform{
	"instagram": {prefix: "https://www.instagram.com/"},
	"facebook":  {prefix: "https://www.facebook.com/"},
	"linkedin":  {prefix: "https://www.linkedin.com/in/"},
	"x":         {prefix: "https://x.com/"},
	"youtube":   {prefix: "https://www.youtube.com/@"},
	"tiktok":    {prefix: "https://www.tiktok.com/@"},
	"github":    {prefix: "https://github.com/"},
	"threads":   {prefix: "https://www.threads.com/@"},
	"bluesky":   {prefix: "https://bsky.app/profile/"},
	"twitch":    {prefix: "https://www.twitch.tv/"},
	"telegram":  {prefix: "https://t.me/"},
	"mastodon":  {},
	"website":   {},
	"email":     {},
}

var socialUsernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

const maxSocialValueLength = 200

// normalizeSocialLinks validates the values and turns usernames into URLs. Empty ones are dropped.
func normalizeSocialLinks(links map[string]string) (map[string]string, error) {
	normalized := map[string]string{}
	for name, value := range links {
		platform, known := socialPlatforms[name]
		if !known {
			return nil, fmt.Errorf("%w: unknown social platform %q", ErrInvalidInput, name)
		}
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if len(value) > maxSocialValueLength {
			return nil, fmt.Errorf("%w: the value for %s is too long", ErrInvalidInput, name)
		}

		result, err := normalizeSocialValue(name, platform, value)
		if err != nil {
			return nil, err
		}
		normalized[name] = result
	}
	if len(normalized) == 0 {
		return nil, nil
	}
	return normalized, nil
}

func normalizeSocialValue(name string, platform socialPlatform, value string) (string, error) {
	if name == "email" {
		address := strings.TrimPrefix(value, "mailto:")
		parsed, err := mail.ParseAddress(address)
		if err != nil || parsed.Address != address || strings.ContainsAny(address, "?&#") {
			return "", fmt.Errorf("%w: %q is not a valid email address", ErrInvalidInput, value)
		}
		return "mailto:" + address, nil
	}

	// A username has no slash; dots are allowed, so only a slash or a scheme marks a URL.
	username := strings.TrimPrefix(value, "@")
	if platform.prefix != "" && !strings.Contains(value, "/") && socialUsernamePattern.MatchString(username) {
		// Bluesky handles are domains, and so is "instagram.com" typed without a path.
		if name == "bluesky" || !isPlatformHost(username, platform.prefix) {
			return platform.prefix + username, nil
		}
	}
	return normalizeLinkURL(value)
}

// isPlatformHost reports whether value is the platform's own domain.
func isPlatformHost(value, prefix string) bool {
	parsed, err := url.Parse(prefix)
	if err != nil {
		return false
	}
	host := strings.TrimPrefix(parsed.Hostname(), "www.")
	return strings.EqualFold(strings.TrimPrefix(value, "www."), host)
}

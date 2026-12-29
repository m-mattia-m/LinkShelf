package domain

import (
	"backend/internal/config"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Unit_NormalizeDomain(t *testing.T) {
	cases := map[string]string{
		"profile.example.com":             "profile.example.com",
		"  Profile.Example.COM  ":         "profile.example.com",
		"profile.example.com.":            "profile.example.com",
		"profile.example.com/":            "profile.example.com",
		"profile.example.com./":           "profile.example.com",
		"profile.example.com:443":         "profile.example.com",
		"profile.example.com:80":          "profile.example.com",
		"profile.example.com.:443/":       "profile.example.com",
		"profile.example.com:9443":        "profile.example.com:9443",
		"PROFILE.example.com:9443/":       "profile.example.com:9443",
		"profile.example.com:0443":        "profile.example.com:0443",
		"profile.example.com:":            "profile.example.com:",
		"https://profile.example.com":     "https://profile.example.com",
		"https://profile.example.com/a/b": "https://profile.example.com/a/b",
		"":                                "",
		"   ":                             "",
	}

	for input, want := range cases {
		require.Equal(t, want, NormalizeDomain(input), "input %q", input)
	}
}

func Test_Unit_NormalizeDomain_IsIdempotent(t *testing.T) {
	for _, input := range []string{"A.b.COM.:443/", "x.y.io:9443", "junk", "profile.example.com:0443"} {
		once := NormalizeDomain(input)
		require.Equal(t, once, NormalizeDomain(once), "input %q", input)
	}
}

func Test_Unit_ValidateDomain_Accepts(t *testing.T) {
	valid := []string{
		"example.com",
		"profile.example.com",
		"a.b.c.d.example.co.uk",
		"profile.example.com:9443",
		"profile.example.com:1",
		"profile.example.com:65535",
		"my-profile.example.com",
		"123.example.com",
		"x1.example.io",
		"profile.example.xn--p1ai",
		"xn--bcher-kva.example.com",
		strings.Repeat("a", 63) + ".example.com",
	}

	for _, domain := range valid {
		require.NoError(t, ValidateDomain(domain), domain)
	}
}

func Test_Unit_ValidateDomain_Rejects(t *testing.T) {
	invalid := map[string]string{
		"localhost":                              "single label",
		"example":                                "single label",
		"1.2.3.4":                                "IPv4 address",
		"192.168.0.1:8080":                       "IPv4 address with port",
		"*.example.com":                          "wildcard",
		"profile.*.com":                          "wildcard",
		"https://profile.example.com":            "scheme",
		"profile.example.com/path":               "path",
		"profile.example.com:0":                  "port zero",
		"profile.example.com:65536":              "port too big",
		"profile.example.com:0443":               "port with a leading zero",
		"profile.example.com:abc":                "port not a number",
		"profile.example.com:":                   "empty port",
		"profile.example.com:1:2":                "two ports",
		"profile_x.example.com":                  "underscore",
		"-profile.example.com":                   "leading hyphen",
		"profile-.example.com":                   "trailing hyphen",
		"profile..example.com":                   "empty label",
		".example.com":                           "leading dot",
		"profile.example.c":                      "one-letter TLD",
		"profile.example.c0m":                    "TLD with a digit",
		"profile.example.123":                    "numeric TLD",
		"profile.exämple.com":                    "unicode label",
		"profile example.com":                    "whitespace",
		strings.Repeat("a", 64) + ".example.com": "label over 63 characters",
		strings.Repeat("a.", 130) + "com":        "name over 253 characters",
		"":                                       "empty",
	}

	for domain, why := range invalid {
		err := ValidateDomain(domain)
		require.ErrorIs(t, err, ErrInvalidInput, "%q should be rejected: %s", domain, why)
	}
}

func Test_Unit_CheckShelfDomain_ReservesTheInstanceHosts(t *testing.T) {
	config.Reset()
	t.Cleanup(config.Reset)
	config.Set("app.frontendUrl", "https://linkshelf.example.com")
	config.Set("server.host", "api.example.com")
	config.Set("server.port", 8085)

	for _, reserved := range []string{
		"linkshelf.example.com",
		"LinkShelf.Example.com.",
		"linkshelf.example.com:443",
		"api.example.com",
		"api.example.com:8085",
	} {
		_, err := checkShelfDomain(reserved)
		require.ErrorIs(t, err, ErrInvalidInput, reserved)
		require.ErrorContains(t, err, "belongs to this instance", reserved)
	}

	for _, free := range []string{"profile.example.com", "linkshelf.example.com:9443", "example.com"} {
		got, err := checkShelfDomain(free)
		require.NoError(t, err, free)
		require.Equal(t, NormalizeDomain(free), got)
	}
}

func Test_Unit_CheckShelfDomain_ReservesTheFrontendPortToo(t *testing.T) {
	config.Reset()
	t.Cleanup(config.Reset)
	config.Set("app.frontendUrl", "https://linkshelf.example.com:9443")

	_, err := checkShelfDomain("linkshelf.example.com:9443")
	require.ErrorIs(t, err, ErrInvalidInput)
	_, err = checkShelfDomain("linkshelf.example.com")
	require.ErrorIs(t, err, ErrInvalidInput)
}

// Regression: additionalOrigins hosts can't be claimed.
func Test_Unit_CheckShelfDomain_ReservesTheAdditionalOrigins(t *testing.T) {
	config.Reset()
	t.Cleanup(config.Reset)
	config.Set("app.frontendUrl", "https://linkshelf.example.com")
	config.Set("app.additionalOrigins", []string{"https://links.example.org", "http://second.example.net:8080", " not a url "})

	for _, reserved := range []string{
		"links.example.org",
		"Links.Example.org.",
		"links.example.org:443",
		"second.example.net",
		"second.example.net:8080",
	} {
		_, err := checkShelfDomain(reserved)
		require.ErrorIs(t, err, ErrInvalidInput, reserved)
		require.ErrorContains(t, err, "belongs to this instance", reserved)
	}

	got, err := checkShelfDomain("profile.example.org")
	require.NoError(t, err)
	require.Equal(t, "profile.example.org", got)
}

func Test_Unit_CheckShelfDomain_NothingReservedWhenNothingIsConfigured(t *testing.T) {
	config.Reset()
	t.Cleanup(config.Reset)

	got, err := checkShelfDomain("Profile.example.com")
	require.NoError(t, err)
	require.Equal(t, "profile.example.com", got)
}

func Test_Unit_CheckShelfDomain_EmptyStaysEmpty(t *testing.T) {
	got, err := checkShelfDomain("  ")
	require.NoError(t, err)
	require.Empty(t, got)
}

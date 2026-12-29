package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Unit_NormalizeSocialLinks(t *testing.T) {
	tests := []struct {
		platform, value, want string
	}{
		{"instagram", "@jane.doe", "https://www.instagram.com/jane.doe"},
		{"instagram", "https://instagram.com/jane", "https://instagram.com/jane"},
		{"instagram", "instagram.com/jane", "https://instagram.com/jane"},
		{"instagram", "instagram.com", "https://instagram.com"},
		{"linkedin", "jane-doe", "https://www.linkedin.com/in/jane-doe"},
		{"x", "jane", "https://x.com/jane"},
		{"bluesky", "jane.bsky.social", "https://bsky.app/profile/jane.bsky.social"},
		{"mastodon", "mastodon.social/@jane", "https://mastodon.social/@jane"},
		{"email", "jane@example.com", "mailto:jane@example.com"},
		{"email", "mailto:jane@example.com", "mailto:jane@example.com"},
		{"website", "example.com", "https://example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.platform+" "+tt.value, func(t *testing.T) {
			got, err := normalizeSocialLinks(map[string]string{tt.platform: tt.value})
			require.NoError(t, err)
			require.Equal(t, map[string]string{tt.platform: tt.want}, got)
		})
	}
}

func Test_Unit_NormalizeSocialLinks_Rejects(t *testing.T) {
	for platform, value := range map[string]string{
		"myspace":   "jane",
		"instagram": "javascript:alert(1)//x",
		"website":   "javascript:alert(1)",
		"mastodon":  "@jane",
		"email":     "jane@example.com?bcc=x@example.com",
		"facebook":  "ftp://example.com/jane",
	} {
		t.Run(platform, func(t *testing.T) {
			_, err := normalizeSocialLinks(map[string]string{platform: value})
			require.ErrorIs(t, err, ErrInvalidInput)
		})
	}
}

func Test_Unit_NormalizeSocialLinks_DropsEmptyValues(t *testing.T) {
	got, err := normalizeSocialLinks(map[string]string{"instagram": "  ", "x": ""})
	require.NoError(t, err)
	require.Nil(t, got)
}

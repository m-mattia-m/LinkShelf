package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_DailyBudget(t *testing.T) {
	b := &dailyBudget{}
	require.True(t, b.take("2030-01-01", "a", 3, 2))
	require.True(t, b.take("2030-01-01", "a", 3, 2))
	require.False(t, b.take("2030-01-01", "a", 3, 2), "the shelf is full")
	require.True(t, b.take("2030-01-01", "b", 3, 2))
	require.False(t, b.take("2030-01-01", "c", 3, 2), "the instance is full")
	require.True(t, b.take("2030-01-02", "a", 3, 2), "a new day")
	for range 10 {
		require.True(t, b.take("2030-01-02", "d", 0, 0), "0 is no limit")
	}
}

func Test_ReferrerAndCountry_AreNormalized(t *testing.T) {
	require.Equal(t, "example.com", referrerHost("https://www.Example.com/path?q=1"))
	require.Equal(t, "xn--exmple-cua.com", referrerHost("https://exämple.com/"))
	require.Empty(t, referrerHost("https://(other)/"))
	require.Equal(t, "CH", countryCode(" ch "))
	require.Empty(t, countryCode("T1"))
	require.Empty(t, countryCode("é"))
}

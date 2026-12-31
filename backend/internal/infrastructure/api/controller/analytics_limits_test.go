package controller

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_LimitKey(t *testing.T) {
	require.Equal(t, limitKey("2001:db8::1"), limitKey("2001:db8::ffff:1"))
	require.NotEqual(t, limitKey("2001:db8::1"), limitKey("2001:db8:0:1::1"))
	require.Equal(t, "192.0.2.1", limitKey("::ffff:192.0.2.1"))
}

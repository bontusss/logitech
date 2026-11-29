package emailoutbox

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetryDelay(t *testing.T) {
	want := []time.Duration{
		30 * time.Second,
		time.Minute,
		5 * time.Minute,
		15 * time.Minute,
		time.Hour,
	}
	for index, delay := range want {
		require.Equal(t, delay, RetryDelay(index+1))
	}
	require.Equal(t, time.Hour, RetryDelay(12))
	require.Equal(t, 30*time.Second, RetryDelay(0))
}

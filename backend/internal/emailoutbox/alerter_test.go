package emailoutbox

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestShouldAlert(t *testing.T) {
	now := time.Now()
	cooldown := time.Hour

	require.False(t, shouldAlert(4, 5, time.Time{}, now, cooldown))
	require.True(t, shouldAlert(5, 5, time.Time{}, now, cooldown))
	require.True(t, shouldAlert(9, 5, now.Add(-61*time.Minute), now, cooldown))
	require.False(t, shouldAlert(9, 5, now.Add(-30*time.Minute), now, cooldown))
	require.False(t, shouldAlert(9, 0, time.Time{}, now, cooldown))
}

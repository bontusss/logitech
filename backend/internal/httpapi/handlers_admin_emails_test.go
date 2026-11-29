package httpapi

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/emailoutbox"
)

func TestEmailJobRetryable(t *testing.T) {
	now := time.Now()
	future := now.Add(time.Minute)
	past := now.Add(-time.Minute)

	require.True(t, emailJobRetryable(emailoutbox.StatusFailed, nil, now))
	require.True(t, emailJobRetryable(emailoutbox.StatusSent, nil, now))
	require.True(t, emailJobRetryable(emailoutbox.StatusDelivered, nil, now))

	require.False(t, emailJobRetryable(emailoutbox.StatusProcessing, &future, now))
	require.True(t, emailJobRetryable(emailoutbox.StatusProcessing, &past, now))
	require.True(t, emailJobRetryable(emailoutbox.StatusProcessing, nil, now))

	require.False(t, emailJobRetryable(emailoutbox.StatusPending, nil, now))
}

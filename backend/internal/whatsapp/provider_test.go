package whatsapp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRecipient(t *testing.T) {
	phone, err := NormalizeRecipient("+234 801-234-5678")
	require.NoError(t, err)
	require.Equal(t, "+2348012345678", phone)

	phone, err = NormalizeRecipient("2348012345678")
	require.NoError(t, err)
	require.Equal(t, "+2348012345678", phone)

	phone, err = NormalizeRecipient("002348012345678")
	require.NoError(t, err)
	require.Equal(t, "+2348012345678", phone)

	for _, invalid := range []string{"", "08012345678", "+123", "not-a-number"} {
		_, err := NormalizeRecipient(invalid)
		require.ErrorIs(t, err, ErrInvalidRecipient, "input %q", invalid)
	}
}

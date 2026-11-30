package whatsapp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMetaDeliveryStatus(t *testing.T) {
	cases := map[string]string{
		"sent":      StatusSent,
		"delivered": StatusDelivered,
		"read":      StatusRead,
		"failed":    StatusFailed,
	}
	for raw, want := range cases {
		got, ok := MetaDeliveryStatus(raw)
		require.True(t, ok, raw)
		require.Equal(t, want, got, raw)
	}
	_, ok := MetaDeliveryStatus("inbound")
	require.False(t, ok)
}

func TestWAHADeliveryStatus(t *testing.T) {
	byName := map[string]string{
		"ERROR":   StatusFailed,
		"PENDING": StatusPending,
		"SERVER":  StatusSent,
		"DEVICE":  StatusDelivered,
		"READ":    StatusRead,
		"PLAYED":  StatusRead,
	}
	for name, want := range byName {
		got, ok := WAHADeliveryStatus(name, 99)
		require.True(t, ok, name)
		require.Equal(t, want, got, name)
	}

	byAck := map[int]string{
		-1: StatusFailed,
		0:  StatusPending,
		1:  StatusSent,
		2:  StatusDelivered,
		3:  StatusRead,
		4:  StatusRead,
	}
	for ack, want := range byAck {
		got, ok := WAHADeliveryStatus("", ack)
		require.True(t, ok, ack)
		require.Equal(t, want, got, ack)
	}

	_, ok := WAHADeliveryStatus("UNKNOWN", 7)
	require.False(t, ok)
}

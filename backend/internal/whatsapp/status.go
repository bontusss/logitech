package whatsapp

import "strings"

// Canonical delivery states stored for every provider.
const (
	StatusPending   = "pending"
	StatusSent      = "sent"
	StatusDelivered = "delivered"
	StatusRead      = "read"
	StatusFailed    = "failed"
)

// MetaDeliveryStatus maps a Cloud API status string onto a canonical state.
func MetaDeliveryStatus(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pending":
		return StatusPending, true
	case "sent":
		return StatusSent, true
	case "delivered":
		return StatusDelivered, true
	case "read":
		return StatusRead, true
	case "failed", "deleted", "undelivered":
		return StatusFailed, true
	default:
		return "", false
	}
}

// WAHADeliveryStatus maps a WAHA message.ack event onto a canonical state.
// ackName is preferred because the numeric ack is engine specific; the numeric
// value is the fallback.
func WAHADeliveryStatus(ackName string, ack int) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(ackName)) {
	case "ERROR":
		return StatusFailed, true
	case "PENDING":
		return StatusPending, true
	case "SERVER":
		return StatusSent, true
	case "DEVICE":
		return StatusDelivered, true
	case "READ", "PLAYED":
		return StatusRead, true
	}
	switch ack {
	case -1:
		return StatusFailed, true
	case 0:
		return StatusPending, true
	case 1:
		return StatusSent, true
	case 2:
		return StatusDelivered, true
	case 3, 4:
		return StatusRead, true
	}
	return "", false
}

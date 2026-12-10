package auth

import (
	"testing"
	"time"
)

func TestValidateTOTPAcceptsRFCVector(t *testing.T) {
	// RFC 6238 Appendix B, SHA-1, 20-byte key "12345678901234567890".
	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	at := time.Unix(59, 0)

	if !ValidateTOTP(secret, "287082", at) {
		t.Fatal("expected the RFC 6238 code to validate")
	}
	if ValidateTOTP(secret, "000000", at) {
		t.Fatal("expected an incorrect code to be rejected")
	}
	if ValidateTOTP(secret, "28708", at) {
		t.Fatal("expected a short code to be rejected")
	}
}

func TestTOTPURLCarriesIssuerAndSecret(t *testing.T) {
	got := TOTPURL("ABCDEF", "owner@example.com", "BOL")
	want := "otpauth://totp/BOL:owner@example.com?secret=ABCDEF&issuer=BOL&algorithm=SHA1&digits=6&period=30"
	if got != want {
		t.Fatalf("unexpected otpauth URL:\n got %q\nwant %q", got, want)
	}
}

package geocoder

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/geo"
)

// Signer creates and verifies HMAC-signed, opaque tokens for suggestions and
// resolved locations. The browser never sees or changes provider place IDs,
// zone IDs, expiry or candidate state in a trusted way.
type Signer struct {
	secret []byte
}

func NewSigner(secret string) *Signer {
	return &Signer{secret: []byte(secret)}
}

func (s *Signer) sign(value any) (string, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(encoded))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encoded + "." + signature, nil
}

func (s *Signer) verify(token string, destination any) error {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return ErrInvalidToken
	}
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(parts[0]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[1]), []byte(expected)) {
		return ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return ErrInvalidToken
	}
	if err := json.Unmarshal(payload, destination); err != nil {
		return ErrInvalidToken
	}
	return nil
}

type suggestionClaims struct {
	Provider  string    `json:"provider"`
	PlaceID   string    `json:"place_id"`
	SessionID string    `json:"session_id"`
	Rank      int       `json:"rank,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

type locationClaims struct {
	Provider  string     `json:"provider"`
	Side      string     `json:"side"`
	SessionID string     `json:"session_id"`
	Latitude  float64    `json:"latitude"`
	Longitude float64    `json:"longitude"`
	Label     string     `json:"label,omitempty"`
	LabelName string     `json:"label_name,omitempty"`
	LabelSrc  string     `json:"label_source,omitempty"`
	Hints     geo.Hints  `json:"hints,omitempty"`
	Result    geo.Result `json:"result"`
	ExpiresAt time.Time  `json:"expires_at"`
}

func (s *Signer) signSuggestion(provider, placeID, sessionID string, expiresAt time.Time) (string, error) {
	return s.signSuggestionRank(provider, placeID, sessionID, 0, expiresAt)
}

func (s *Signer) signSuggestionRank(provider, placeID, sessionID string, rank int, expiresAt time.Time) (string, error) {
	return s.sign(suggestionClaims{Provider: provider, PlaceID: placeID, SessionID: sessionID, Rank: rank, ExpiresAt: expiresAt})
}

func (s *Signer) verifySuggestion(token string) (suggestionClaims, error) {
	var claims suggestionClaims
	if err := s.verify(token, &claims); err != nil {
		return suggestionClaims{}, err
	}
	if claims.Provider == "" || claims.PlaceID == "" || claims.SessionID == "" {
		return suggestionClaims{}, ErrInvalidToken
	}
	if !claims.ExpiresAt.After(time.Now()) {
		return suggestionClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func (s *Signer) signLocation(claims locationClaims) (string, error) {
	if claims.SessionID == "" {
		claims.SessionID = uuid.NewString()
	}
	return s.sign(claims)
}

func (s *Signer) verifyLocation(token string) (locationClaims, error) {
	var claims locationClaims
	if err := s.verify(token, &claims); err != nil {
		return locationClaims{}, err
	}
	if claims.Provider == "" || claims.Side == "" || !claims.ExpiresAt.After(time.Now()) {
		return locationClaims{}, ErrInvalidToken
	}
	if claims.Result.Status == "" {
		return locationClaims{}, fmt.Errorf("%w: missing status", ErrInvalidToken)
	}
	return claims, nil
}

// Package geocoder holds provider adapters, signed tokens, sessions, cost
// guards and the address-search service. BOL zones always come from the geo
// package; this package only normalizes provider lookups around it.
package geocoder

import (
	"context"
	"errors"
	"time"
)

const (
	ProviderGeoapify = "geoapify"
	ProviderGoogle   = "google"

	defaultTimeout      = 1500 * time.Millisecond
	locationTokenTTL    = 30 * time.Minute
	guestLocationTTL    = 90 * 24 * time.Hour
	providerCacheTTL    = 30 * 24 * time.Hour
	autocompleteMinLen  = 3
	autocompleteMaxLen  = 120
	geoapifyAttribution = "Powered by Geoapify · Data © OpenStreetMap contributors"
)

var (
	ErrInvalidInput        = errors.New("geocoder: invalid input")
	ErrProviderMismatch    = errors.New("geocoder: provider does not match session")
	ErrProviderDisabled    = errors.New("geocoder: provider is disabled")
	ErrProviderUnavailable = errors.New("geocoder: provider is unavailable")
	ErrProviderTimeout     = errors.New("geocoder: provider timed out")
	ErrRateLimited         = errors.New("geocoder: rate limit reached")
	ErrCapReached          = errors.New("geocoder: daily provider cap reached")
	ErrNoSuggestions       = errors.New("geocoder: no suggestions found")
	ErrInvalidSession      = errors.New("geocoder: invalid or expired session")
	ErrInvalidToken        = errors.New("geocoder: invalid or expired token")
	ErrInvalidCandidate    = errors.New("geocoder: candidate is not part of this location")
	ErrLocationNotReady    = errors.New("geocoder: location is not resolved or confirmed")
	ErrLocationSide        = errors.New("geocoder: location token is for the other side")
	ErrReverseDisabled     = errors.New("geocoder: reverse geocoding is disabled for this provider")
	ErrNotFound            = errors.New("geocoder: not found")
)

// Session binds one address-search flow to one provider.
type Session struct {
	ID                   string
	Provider             string
	ProviderSessionToken string
	CustomerID           *string
	ExpiresAt            time.Time
}

// Bias is the rectangle of supported states. Provider search uses it as a
// preference, never as a hard filter.
type Bias struct {
	Valid  bool
	MinLat float64
	MinLng float64
	MaxLat float64
	MaxLng float64
}

// AddressComponents are normalized hints from a place. They never override
// coordinates; the geo resolver uses them only to flag a disagreement.
type AddressComponents struct {
	CountryCode   string `json:"country_code,omitempty"`
	State         string `json:"state,omitempty"`
	LGA           string `json:"lga,omitempty"`
	Locality      string `json:"locality,omitempty"`
	Neighbourhood string `json:"neighbourhood,omitempty"`
	PostalCode    string `json:"postal_code,omitempty"`
}

// Place is the normalized provider payload used for resolution and display.
type Place struct {
	Provider         string            `json:"provider"`
	ProviderPlaceID  string            `json:"provider_place_id"`
	FormattedAddress string            `json:"formatted_address"`
	Latitude         float64           `json:"latitude"`
	Longitude        float64           `json:"longitude"`
	Name             string            `json:"name"`
	Components       AddressComponents `json:"components"`
}

// Suggestion is one autocomplete item. Place is kept internal (never sent to
// the browser) so Geoapify details can use the cached payload without a second
// paid request.
type Suggestion struct {
	SuggestionID  string `json:"suggestion_id"`
	PrimaryText   string `json:"primary_text"`
	SecondaryText string `json:"secondary_text"`
	Place         *Place `json:"-"`
}

// Health is a provider health snapshot.
type Health struct {
	Status    string    `json:"status"`
	Reason    string    `json:"reason"`
	CheckedAt time.Time `json:"checked_at"`
	LatencyMS int       `json:"latency_ms"`
}

// Provider is implemented by every map/address provider adapter.
type Provider interface {
	Name() string
	Autocomplete(ctx context.Context, query string, session Session, bias Bias) ([]Suggestion, error)
	Details(ctx context.Context, suggestionID string, session Session) (Place, error)
	Reverse(ctx context.Context, lat, lng float64) (Place, error)
	Health(ctx context.Context) Health
}

// Event is one analytics row. It never holds raw guest address text.
type Event struct {
	RequestID       *string
	SessionHash     string
	CustomerID      *string
	Provider        string
	Event           string
	RankSelected    *int
	SuggestionCount int
	Status          string
	Method          string
	LatencyMS       int
	ErrorCode       string
	FallbackStep    string
	ResultCount     int
}

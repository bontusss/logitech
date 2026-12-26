// Package geo resolves BOL zones from coordinates. It never calls a geocoder.
//
// The resolver is pure: it takes coordinates and optional geocoder hints, and
// returns BOL zone IDs and a status. Provider coverage classification is a
// separate step so a provider route change does not invalidate geometry cache.
package geo

import (
	"time"

	"github.com/google/uuid"
)

// Status is the outcome of resolving a location against BOL data.
type Status string

const (
	StatusResolved    Status = "resolved"
	StatusAmbiguous   Status = "ambiguous"
	StatusUnsupported Status = "unsupported"
	StatusUnresolved  Status = "unresolved"
)

// EdgeToleranceMeters is the distance from an LGA or neighbourhood edge at
// which a point becomes ambiguous and needs customer confirmation.
const EdgeToleranceMeters = 300.0

// CacheTTL is the lifetime of a cached BOL resolution.
const CacheTTL = 30 * 24 * time.Hour

// Hints are optional normalized address components from a geocoder. They are
// hints only: they can order candidates or flag a mismatch, never override
// coordinates.
type Hints struct {
	CountryCode   string `json:"country_code,omitempty"`
	State         string `json:"state,omitempty"`
	LGA           string `json:"lga,omitempty"`
	Locality      string `json:"locality,omitempty"`
	Neighbourhood string `json:"neighbourhood,omitempty"`
}

// ResolveInput is the resolver request for one location. ServiceMode and Side
// are used only by coverage classification, not by geometry.
type ResolveInput struct {
	Latitude    float64 `json:"lat"`
	Longitude   float64 `json:"lng"`
	Hints       Hints   `json:"hints,omitempty"`
	ServiceMode string  `json:"service_mode,omitempty"` // pickup | dropoff
	Side        string  `json:"side,omitempty"`         // origin | destination
}

// Candidate is one zone the customer can confirm when a result is ambiguous.
type Candidate struct {
	ZoneID uuid.UUID `json:"zone_id"`
	Kind   string    `json:"kind"` // lga | neighbourhood
	Label  string    `json:"label"`
	Reason string    `json:"reason,omitempty"`
}

// Result is the normalized internal location. resolved_zone_ids is ordered
// most specific first and holds geo_zones IDs only: [neighbourhood, lga] or
// [lga]. State is carried by state_id.
type Result struct {
	StateID             *uuid.UUID  `json:"state_id"`
	LgaID               *uuid.UUID  `json:"lga_id"`
	NeighbourhoodZoneID *uuid.UUID  `json:"neighbourhood_zone_id"`
	ResolvedZoneIDs     []uuid.UUID `json:"resolved_zone_ids"`
	Status              Status      `json:"status"`
	Confidence          float64     `json:"confidence"`
	Method              string      `json:"method"`
	Confirmed           bool        `json:"confirmed"`
	Candidates          []Candidate `json:"candidates,omitempty"`
	Flags               []string    `json:"flags,omitempty"`
}

// PrimaryZoneID returns the most specific resolved zone, if any.
func (r Result) PrimaryZoneID() *uuid.UUID {
	if len(r.ResolvedZoneIDs) == 0 {
		return nil
	}
	id := r.ResolvedZoneIDs[0]
	return &id
}

// BoundaryData is the in-memory boundary set used by Resolver.
type BoundaryData struct {
	Country        *Area
	States         []StateArea
	LGAs           []LgaArea
	Neighbourhoods []NeighbourhoodShape
}

// Area is one polygon boundary with a bounding box for fast rejection.
type Area struct {
	Geometry MultiPolygon
	BBox     BBox
}

// StateArea is one supported state outline.
type StateArea struct {
	StateID   uuid.UUID
	StateCode string
	StateName string
	Area
}

// LgaArea is one LGA in a supported state.
type LgaArea struct {
	GeoZoneID uuid.UUID
	StateID   uuid.UUID
	State     string
	StateCode string
	LGA       string
	Name      string
	Area
}

// NeighbourhoodShape is one BOL neighbourhood shape under an LGA.
type NeighbourhoodShape struct {
	GeoZoneID uuid.UUID
	LgaID     uuid.UUID
	StateID   uuid.UUID
	Name      string
	LGA       string
	State     string
	ShapeKind string // polygon | circle
	Polygon   MultiPolygon
	CenterLat float64
	CenterLng float64
	RadiusM   float64
	Area
}

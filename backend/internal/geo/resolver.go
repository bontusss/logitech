package geo

import (
	"math"
	"sort"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// Resolver is an immutable in-memory index over BOL boundary data. It needs no
// database, network or geocoder, so resolution can be tested with fixtures.
type Resolver struct {
	data       BoundaryData
	states     []StateArea
	lgas       []LgaArea
	lgaByID    map[uuid.UUID]LgaArea
	hoodsByLga map[uuid.UUID][]NeighbourhoodShape
	hoodByID   map[uuid.UUID]NeighbourhoodShape
}

// NewResolver builds a resolver from boundary data.
func NewResolver(data BoundaryData) *Resolver {
	hoods := make(map[uuid.UUID][]NeighbourhoodShape)
	hoodByID := make(map[uuid.UUID]NeighbourhoodShape)
	for _, hood := range data.Neighbourhoods {
		hoods[hood.LgaID] = append(hoods[hood.LgaID], hood)
		hoodByID[hood.GeoZoneID] = hood
	}
	lgaByID := make(map[uuid.UUID]LgaArea, len(data.LGAs))
	for _, lga := range data.LGAs {
		lgaByID[lga.GeoZoneID] = lga
	}
	return &Resolver{
		data:       data,
		states:     data.States,
		lgas:       data.LGAs,
		lgaByID:    lgaByID,
		hoodsByLga: hoods,
		hoodByID:   hoodByID,
	}
}

// Resolve returns a BOL resolution for the input. Coordinates decide the zone;
// hints can order candidates or flag a mismatch, never override coordinates.
func (r *Resolver) Resolve(in ResolveInput) Result {
	base := r.ResolveGeometry(in.Latitude, in.Longitude)
	return r.ApplyHints(base, in.Hints)
}

// ResolveGeometry returns the hint-free BOL resolution. This is the value that
// is safe to cache by rounded coordinates: it depends only on boundary data.
// Provider route coverage is added later by ClassifyCoverage.
func (r *Resolver) ResolveGeometry(lat, lng float64) Result {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) ||
		lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return Result{Status: StatusUnresolved, Method: "invalid_coordinates", Confidence: 0.1, ResolvedZoneIDs: []uuid.UUID{}}
	}
	if r.data.Country == nil {
		return Result{Status: StatusUnresolved, Method: "boundary_unavailable", Confidence: 0.1, ResolvedZoneIDs: []uuid.UUID{}}
	}
	if !r.data.Country.BBox.Contains(lat, lng) || !r.data.Country.Geometry.Contains(lat, lng) {
		return Result{Status: StatusUnresolved, Method: "outside_nigeria", Confidence: 0.1, ResolvedZoneIDs: []uuid.UUID{}}
	}

	supportedStates := make([]StateArea, 0, 1)
	for _, state := range r.states {
		if state.BBox.Contains(lat, lng) && state.Geometry.Contains(lat, lng) {
			supportedStates = append(supportedStates, state)
		}
	}
	if len(supportedStates) == 0 {
		return Result{
			Status:          StatusUnsupported,
			Method:          "outside_supported_state",
			Confidence:      0.9,
			ResolvedZoneIDs: []uuid.UUID{},
		}
	}
	primaryState := supportedStates[0]
	stateIDs := make(map[uuid.UUID]bool, len(supportedStates))
	for _, state := range supportedStates {
		stateIDs[state.StateID] = true
	}

	lgaMatches := make([]LgaArea, 0, 1)
	for _, lga := range r.lgas {
		if !stateIDs[lga.StateID] {
			continue
		}
		if lga.BBox.Contains(lat, lng) && lga.Geometry.Contains(lat, lng) {
			lgaMatches = append(lgaMatches, lga)
		}
	}
	if len(lgaMatches) == 0 {
		flags := []string{"boundary_gap"}
		if len(supportedStates) > 1 {
			flags = append(flags, "overlapping_state_polygons")
		}
		return Result{
			StateID:         ptrUUID(primaryState.StateID),
			Status:          StatusUnresolved,
			Method:          "lga_boundary_gap",
			Confidence:      0.1,
			ResolvedZoneIDs: []uuid.UUID{},
			Flags:           flags,
		}
	}

	if len(lgaMatches) > 1 {
		sort.SliceStable(lgaMatches, func(i, j int) bool {
			if lgaMatches[i].State != lgaMatches[j].State {
				return lgaMatches[i].State < lgaMatches[j].State
			}
			if lgaMatches[i].LGA != lgaMatches[j].LGA {
				return lgaMatches[i].LGA < lgaMatches[j].LGA
			}
			return lgaMatches[i].GeoZoneID.String() < lgaMatches[j].GeoZoneID.String()
		})
		candidates := make([]Candidate, 0, len(lgaMatches))
		for _, lga := range lgaMatches {
			candidates = append(candidates, Candidate{
				ZoneID: lga.GeoZoneID, Kind: "lga", Label: lgaLabel(lga), Reason: "overlapping_lga_polygons",
			})
		}
		return Result{
			StateID:         ptrUUID(lgaMatches[0].StateID),
			Status:          StatusAmbiguous,
			Method:          "overlapping_lga_polygons",
			Confidence:      0.3,
			ResolvedZoneIDs: []uuid.UUID{},
			Candidates:      candidates,
			Flags:           []string{"overlapping_lga_polygons"},
		}
	}

	lga := lgaMatches[0]
	lgaEdge := lga.Geometry.DistanceToEdgeMeters(lat, lng) <= EdgeToleranceMeters
	flagSet := map[string]bool{}
	if lgaEdge {
		flagSet["lga_edge"] = true
	}

	hoods := make([]NeighbourhoodShape, 0, 1)
	for _, hood := range r.hoodsByLga[lga.GeoZoneID] {
		if hoodContains(hood, lat, lng) {
			hoods = append(hoods, hood)
		}
	}

	if len(hoods) > 1 {
		flagSet["overlapping_neighbourhoods"] = true
		sort.SliceStable(hoods, func(i, j int) bool {
			if hoods[i].Name != hoods[j].Name {
				return hoods[i].Name < hoods[j].Name
			}
			return hoods[i].GeoZoneID.String() < hoods[j].GeoZoneID.String()
		})
		candidates := make([]Candidate, 0, len(hoods))
		for _, hood := range hoods {
			candidates = append(candidates, Candidate{
				ZoneID: hood.GeoZoneID, Kind: "neighbourhood", Label: hoodLabel(hood), Reason: "overlapping_neighbourhoods",
			})
		}
		return Result{
			StateID:             ptrUUID(lga.StateID),
			LgaID:               ptrUUID(lga.GeoZoneID),
			NeighbourhoodZoneID: nil,
			ResolvedZoneIDs:     []uuid.UUID{lga.GeoZoneID},
			Status:              StatusAmbiguous,
			Method:              "overlapping_neighbourhoods",
			Confidence:          0.3,
			Candidates:          candidates,
			Flags:               sortedFlags(flagSet),
		}
	}

	method := "lga_polygon"
	confidence := 0.95
	var hoodID *uuid.UUID
	zoneIDs := []uuid.UUID{lga.GeoZoneID}
	ambiguous := lgaEdge
	reason := ""
	if lgaEdge {
		reason = "lga_edge"
	}

	if len(hoods) == 1 {
		hood := hoods[0]
		hoodID = ptrUUID(hood.GeoZoneID)
		zoneIDs = []uuid.UUID{hood.GeoZoneID, lga.GeoZoneID}
		hoodEdge := hood.DistanceToBoundaryMeters(lat, lng) <= EdgeToleranceMeters
		if hoodEdge {
			flagSet["neighbourhood_edge"] = true
		}
		ambiguous = lgaEdge || hoodEdge
		if lgaEdge {
			method = "lga_edge"
			reason = "lga_edge"
		} else if hoodEdge {
			method = "neighbourhood_edge"
			reason = "neighbourhood_edge"
		} else if hood.ShapeKind == "circle" {
			method = "neighbourhood_point_radius"
			confidence = 0.85
		} else {
			method = "neighbourhood_polygon"
			confidence = 0.92
		}
	}

	status := StatusResolved
	confidenceValue := confidence
	if ambiguous {
		status = StatusAmbiguous
		confidenceValue = 0.4
		if reason == "" {
			reason = "boundary_edge"
		}
	}

	result := Result{
		StateID:             ptrUUID(lga.StateID),
		LgaID:               ptrUUID(lga.GeoZoneID),
		NeighbourhoodZoneID: hoodID,
		ResolvedZoneIDs:     zoneIDs,
		Status:              status,
		Confidence:          confidenceValue,
		Method:              method,
		Flags:               sortedFlags(flagSet),
	}
	if ambiguous {
		candidate := Candidate{ZoneID: lga.GeoZoneID, Kind: "lga", Label: lgaLabel(lga), Reason: reason}
		if hoodID != nil {
			if hood, ok := r.hoodByID[*hoodID]; ok {
				candidate = Candidate{ZoneID: hood.GeoZoneID, Kind: "neighbourhood", Label: hoodLabel(hood), Reason: reason}
			}
		}
		result.Candidates = []Candidate{candidate}
	}
	return result
}

// ApplyHints adds geocoder hint effects to a hint-free result. Hints never
// change the chosen LGA or neighbourhood. A disagreement makes the result
// ambiguous and keeps the coordinate-based candidate.
func (r *Resolver) ApplyHints(base Result, hints Hints) Result {
	if base.LgaID == nil {
		return base
	}
	lga, ok := r.lgaByID[*base.LgaID]
	if !ok {
		return base
	}
	flagSet := make(map[string]bool, len(base.Flags))
	for _, flag := range base.Flags {
		flagSet[flag] = true
	}
	added := false
	add := func(flag string) {
		if !flagSet[flag] {
			flagSet[flag] = true
			added = true
		}
	}
	if hints.CountryCode != "" && !countryHintIsNigeria(hints.CountryCode) {
		add("hint_country_mismatch")
	}
	if hints.State != "" && !stateHintMatches(hints.State, lga.State, lga.StateCode) {
		add("hint_state_mismatch")
	}
	if hints.LGA != "" && !lgaHintMatches(hints, lga) {
		add("hint_lga_mismatch")
	}
	if hints.Neighbourhood != "" {
		if base.NeighbourhoodZoneID != nil {
			if hood, ok := r.hoodByID[*base.NeighbourhoodZoneID]; ok && !nameMatches(hints.Neighbourhood, hood.Name, "") {
				add("hint_neighbourhood_mismatch")
			}
		} else {
			// A hint that names a known neighbourhood under this LGA, while
			// the pin is outside that shape, must not assign the neighbourhood.
			for _, candidate := range r.hoodsByLga[lga.GeoZoneID] {
				if nameMatches(hints.Neighbourhood, candidate.Name, "") {
					add("hint_neighbourhood_mismatch")
					break
				}
			}
		}
	}
	if !added {
		return base
	}

	result := base
	result.Flags = sortedFlags(flagSet)
	if result.Status == StatusResolved {
		result.Status = StatusAmbiguous
		result.Confidence = 0.4
		result.Method = "geocoder_hint_disagrees"
		candidate := Candidate{ZoneID: lga.GeoZoneID, Kind: "lga", Label: lgaLabel(lga), Reason: "hint_mismatch"}
		if result.NeighbourhoodZoneID != nil {
			if hood, ok := r.hoodByID[*result.NeighbourhoodZoneID]; ok {
				candidate = Candidate{ZoneID: hood.GeoZoneID, Kind: "neighbourhood", Label: hoodLabel(hood), Reason: "hint_mismatch"}
			}
		}
		result.Candidates = []Candidate{candidate}
	} else if result.Status == StatusAmbiguous && len(result.Candidates) == 0 {
		candidate := Candidate{ZoneID: lga.GeoZoneID, Kind: "lga", Label: lgaLabel(lga), Reason: "hint_mismatch"}
		if result.NeighbourhoodZoneID != nil {
			if hood, ok := r.hoodByID[*result.NeighbourhoodZoneID]; ok {
				candidate = Candidate{ZoneID: hood.GeoZoneID, Kind: "neighbourhood", Label: hoodLabel(hood), Reason: "hint_mismatch"}
			}
		}
		result.Candidates = []Candidate{candidate}
	}
	return result
}

// ClassifyCoverage turns a resolved location into unsupported when no active
// listed provider route covers its primary zone for the requested side/mode.
// It never changes an ambiguous or unresolved result.
func ClassifyCoverage(result Result, covered bool) Result {
	if result.Status == StatusResolved && !covered {
		result.Status = StatusUnsupported
		result.Confidence = 0.9
		result.Candidates = nil
		result.Flags = appendUnique(result.Flags, "no_provider_coverage")
	}
	return result
}

func hoodContains(hood NeighbourhoodShape, lat, lng float64) bool {
	if hood.ShapeKind == "circle" {
		return HaversineMeters(lat, lng, hood.CenterLat, hood.CenterLng) <= hood.RadiusM
	}
	return hood.BBox.Contains(lat, lng) && hood.Polygon.Contains(lat, lng)
}

// DistanceToBoundaryMeters is the distance to the shape edge. For a circle it
// is the distance to the circle boundary, not to the centre.
func (hood NeighbourhoodShape) DistanceToBoundaryMeters(lat, lng float64) float64 {
	if hood.ShapeKind == "circle" {
		inside := HaversineMeters(lat, lng, hood.CenterLat, hood.CenterLng)
		return math.Abs(hood.RadiusM - inside)
	}
	return hood.Polygon.DistanceToEdgeMeters(lat, lng)
}

func lgaLabel(lga LgaArea) string {
	name := lga.Name
	if name == "" {
		name = lga.LGA
	}
	return label(name, lga.LGA, lga.State)
}

func hoodLabel(hood NeighbourhoodShape) string {
	return label(hood.Name, hood.LGA, hood.State)
}

func label(name, lga, state string) string {
	parts := make([]string, 0, 3)
	seen := map[string]bool{}
	for _, part := range []string{name, lga, state} {
		part = strings.TrimSpace(part)
		if part == "" || seen[strings.ToLower(part)] {
			continue
		}
		seen[strings.ToLower(part)] = true
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

func lgaHintMatches(hints Hints, lga LgaArea) bool {
	if hints.LGA == "" {
		return false
	}
	return nameMatches(hints.LGA, lga.LGA, lga.Name)
}

func stateHintMatches(hint, stateName, stateCode string) bool {
	normalized := normalizeName(hint)
	normalized = strings.TrimSuffix(normalized, " state")
	if normalized == "" {
		return true
	}
	if normalized == normalizeName(stateCode) || normalized == normalizeName(stateName) {
		return true
	}
	if stateCode == "FC" && (normalized == "fct" || normalized == "federal capital territory") {
		return true
	}
	return false
}

func countryHintIsNigeria(hint string) bool {
	switch normalizeName(hint) {
	case "ng", "nga", "nigeria":
		return true
	default:
		return false
	}
}

func nameMatches(hint, first, second string) bool {
	needle := normalizeName(strings.TrimSuffix(strings.ToLower(strings.TrimSpace(hint)), " lga"))
	if needle == "" {
		return false
	}
	for _, candidate := range []string{first, second} {
		if candidate != "" && normalizeName(candidate) == needle {
			return true
		}
	}
	return false
}

func normalizeName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "&", " and ")
	var b strings.Builder
	lastSpace := true
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func ptrUUID(id uuid.UUID) *uuid.UUID {
	return &id
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func sortedFlags(set map[string]bool) []string {
	if len(set) == 0 {
		return nil
	}
	flags := make([]string, 0, len(set))
	for flag := range set {
		flags = append(flags, flag)
	}
	sort.Strings(flags)
	return flags
}

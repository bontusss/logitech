package geo

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func rect(latMin, lngMin, latMax, lngMax float64) MultiPolygon {
	return MultiPolygon{Polygon{Ring{
		{Lat: latMin, Lng: lngMin},
		{Lat: latMin, Lng: lngMax},
		{Lat: latMax, Lng: lngMax},
		{Lat: latMax, Lng: lngMin},
		{Lat: latMin, Lng: lngMin},
	}}}
}

func area(mp MultiPolygon) Area {
	bbox, _ := mp.BBox()
	return Area{Geometry: mp, BBox: bbox}
}

func testIDs() map[string]uuid.UUID {
	return map[string]uuid.UUID{
		"abia":          uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		"aba_north":     uuid.MustParse("00000000-0000-0000-0000-000000000011"),
		"aba_south":     uuid.MustParse("00000000-0000-0000-0000-000000000012"),
		"osisioma":      uuid.MustParse("00000000-0000-0000-0000-000000000013"),
		"umuahia_north": uuid.MustParse("00000000-0000-0000-0000-000000000014"),
		"ariaria":       uuid.MustParse("00000000-0000-0000-0000-000000000021"),
		"ehi_road":      uuid.MustParse("00000000-0000-0000-0000-000000000022"),
		"overlap_a":     uuid.MustParse("00000000-0000-0000-0000-000000000023"),
		"overlap_b":     uuid.MustParse("00000000-0000-0000-0000-000000000024"),
	}
}

func testBoundaryData() BoundaryData {
	ids := testIDs()
	abia := ids["abia"]
	return BoundaryData{
		Country: &Area{Geometry: rect(4, 2, 14, 15), BBox: BBox{MinLat: 4, MinLng: 2, MaxLat: 14, MaxLng: 15}},
		States: []StateArea{{
			StateID: abia, StateCode: "AB", StateName: "Abia", Area: area(rect(4.5, 7.0, 6.0, 8.0)),
		}},
		LGAs: []LgaArea{
			{GeoZoneID: ids["aba_north"], StateID: abia, State: "Abia", StateCode: "AB", LGA: "Aba North", Name: "Aba North", Area: area(rect(5.0, 7.2, 5.2, 7.4))},
			{GeoZoneID: ids["aba_south"], StateID: abia, State: "Abia", StateCode: "AB", LGA: "Aba South", Name: "Aba South", Area: area(rect(4.8, 7.2, 5.0, 7.4))},
			{GeoZoneID: ids["osisioma"], StateID: abia, State: "Abia", StateCode: "AB", LGA: "Osisioma", Name: "Osisioma Ngwa", Area: area(rect(5.2, 7.2, 5.4, 7.4))},
			{GeoZoneID: ids["umuahia_north"], StateID: abia, State: "Abia", StateCode: "AB", LGA: "Umuahia North", Name: "Umuahia North", Area: area(rect(5.5, 7.4, 5.6, 7.6))},
		},
		Neighbourhoods: []NeighbourhoodShape{
			{
				GeoZoneID: ids["ariaria"], LgaID: ids["aba_north"], StateID: abia, Name: "Ariaria",
				LGA: "Aba North", State: "Abia", ShapeKind: "polygon",
				Polygon: rect(5.08, 7.25, 5.16, 7.33), Area: area(rect(5.08, 7.25, 5.16, 7.33)),
			},
			{
				GeoZoneID: ids["ehi_road"], LgaID: ids["umuahia_north"], StateID: abia, Name: "Ehi Road",
				LGA: "Umuahia North", State: "Abia", ShapeKind: "circle",
				CenterLat: 5.55, CenterLng: 7.5, RadiusM: 400,
			},
			{
				GeoZoneID: ids["overlap_a"], LgaID: ids["osisioma"], StateID: abia, Name: "Overlap A",
				LGA: "Osisioma", State: "Abia", ShapeKind: "circle",
				CenterLat: 5.300, CenterLng: 7.300, RadiusM: 400,
			},
			{
				GeoZoneID: ids["overlap_b"], LgaID: ids["osisioma"], StateID: abia, Name: "Overlap B",
				LGA: "Osisioma", State: "Abia", ShapeKind: "circle",
				CenterLat: 5.302, CenterLng: 7.300, RadiusM: 400,
			},
		},
	}
}

func TestResolveNeighbourhoodPolygon(t *testing.T) {
	ids := testIDs()
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.12, Longitude: 7.29, Hints: Hints{CountryCode: "NG", State: "Abia"}})
	require.Equal(t, StatusResolved, result.Status)
	require.Equal(t, "neighbourhood_polygon", result.Method)
	require.Equal(t, ids["abia"], *result.StateID)
	require.Equal(t, ids["aba_north"], *result.LgaID)
	require.Equal(t, ids["ariaria"], *result.NeighbourhoodZoneID)
	require.Equal(t, []uuid.UUID{ids["ariaria"], ids["aba_north"]}, result.ResolvedZoneIDs)
	require.Empty(t, result.Candidates)
}

func TestResolveLGAOnlyWhenOutsideNeighbourhood(t *testing.T) {
	ids := testIDs()
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.Equal(t, StatusResolved, result.Status)
	require.Equal(t, "lga_polygon", result.Method)
	require.Equal(t, ids["aba_north"], *result.LgaID)
	require.Nil(t, result.NeighbourhoodZoneID)
	require.Equal(t, []uuid.UUID{ids["aba_north"]}, result.ResolvedZoneIDs)
}

func TestHintWrongLGAStillUsesCoordinates(t *testing.T) {
	ids := testIDs()
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.04, Longitude: 7.38, Hints: Hints{LGA: "Aba South", State: "Abia"}})
	require.Equal(t, StatusAmbiguous, result.Status)
	require.Equal(t, ids["aba_north"], *result.LgaID, "coordinates must win")
	require.Equal(t, "geocoder_hint_disagrees", result.Method)
	require.Contains(t, result.Flags, "hint_lga_mismatch")
	require.NotEmpty(t, result.Candidates)
	require.Equal(t, "lga", result.Candidates[0].Kind)
	require.Equal(t, ids["aba_north"], result.Candidates[0].ZoneID)
}

func TestHintOmittedLGADoesNotBlockResolution(t *testing.T) {
	ids := testIDs()
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.12, Longitude: 7.29, Hints: Hints{State: "Abia State"}})
	require.Equal(t, StatusResolved, result.Status)
	require.Equal(t, ids["ariaria"], *result.NeighbourhoodZoneID)
	require.Empty(t, result.Flags)
}

func TestResolveLGABoundaryIsAmbiguous(t *testing.T) {
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.001, Longitude: 7.3})
	require.Equal(t, StatusAmbiguous, result.Status)
	require.Contains(t, result.Flags, "lga_edge")
	require.NotEmpty(t, result.Candidates)
}

func TestResolveNeighbourhoodEdgeIsAmbiguous(t *testing.T) {
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.12, Longitude: 7.2505})
	require.Equal(t, StatusAmbiguous, result.Status)
	require.Contains(t, result.Flags, "neighbourhood_edge")
	require.NotNil(t, result.NeighbourhoodZoneID)
}

func TestHintNamesKnownNeighbourhoodOutsideItsShape(t *testing.T) {
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.04, Longitude: 7.38, Hints: Hints{Neighbourhood: "Ariaria"}})
	require.Equal(t, StatusAmbiguous, result.Status)
	require.Nil(t, result.NeighbourhoodZoneID, "hint must not assign a neighbourhood")
	require.Contains(t, result.Flags, "hint_neighbourhood_mismatch")
}

func TestResolvePointRadiusNeighbourhood(t *testing.T) {
	ids := testIDs()
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.55, Longitude: 7.5})
	require.Equal(t, StatusResolved, result.Status)
	require.Equal(t, "neighbourhood_point_radius", result.Method)
	require.Equal(t, ids["ehi_road"], *result.NeighbourhoodZoneID)
	require.Equal(t, ids["umuahia_north"], *result.LgaID)
}

func TestOverlappingCirclesAreAmbiguous(t *testing.T) {
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.301, Longitude: 7.300})
	require.Equal(t, StatusAmbiguous, result.Status)
	require.Nil(t, result.NeighbourhoodZoneID)
	require.Contains(t, result.Flags, "overlapping_neighbourhoods")
	require.Len(t, result.Candidates, 2)
	require.Equal(t, "neighbourhood", result.Candidates[0].Kind)
}

func TestOverlappingLGAPolygonsAreAmbiguous(t *testing.T) {
	data := testBoundaryData()
	ids := testIDs()
	overlapID := uuid.MustParse("00000000-0000-0000-0000-000000000099")
	data.LGAs = append(data.LGAs, LgaArea{
		GeoZoneID: overlapID, StateID: ids["abia"], State: "Abia", StateCode: "AB",
		LGA: "Overlap", Name: "Overlap", Area: area(rect(5.03, 7.35, 5.07, 7.39)),
	})
	r := NewResolver(data)
	result := r.Resolve(ResolveInput{Latitude: 5.05, Longitude: 7.37})
	require.Equal(t, StatusAmbiguous, result.Status)
	require.Contains(t, result.Flags, "overlapping_lga_polygons")
	require.Nil(t, result.LgaID)
	require.Empty(t, result.ResolvedZoneIDs)
	require.Len(t, result.Candidates, 2)
}

func TestOutsideNigeriaIsUnresolved(t *testing.T) {
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 0, Longitude: 0})
	require.Equal(t, StatusUnresolved, result.Status)
	require.Equal(t, "outside_nigeria", result.Method)
	require.Nil(t, result.StateID)
}

func TestOutsideSupportedStateIsUnsupported(t *testing.T) {
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 9, Longitude: 8})
	require.Equal(t, StatusUnsupported, result.Status)
	require.Equal(t, "outside_supported_state", result.Method)
	require.Nil(t, result.LgaID)
	require.Empty(t, result.ResolvedZoneIDs)
}

func TestBoundaryGapInsideSupportedStateIsUnresolved(t *testing.T) {
	ids := testIDs()
	r := NewResolver(testBoundaryData())
	result := r.Resolve(ResolveInput{Latitude: 5.7, Longitude: 7.7})
	require.Equal(t, StatusUnresolved, result.Status)
	require.Equal(t, "lga_boundary_gap", result.Method)
	require.Equal(t, ids["abia"], *result.StateID)
	require.Nil(t, result.LgaID)
	require.Contains(t, result.Flags, "boundary_gap")
}

func TestClassifyCoverage(t *testing.T) {
	resolved := Result{Status: StatusResolved, ResolvedZoneIDs: []uuid.UUID{uuid.New()}}
	unsupported := ClassifyCoverage(resolved, false)
	require.Equal(t, StatusUnsupported, unsupported.Status)
	require.Contains(t, unsupported.Flags, "no_provider_coverage")
	require.Equal(t, StatusResolved, ClassifyCoverage(resolved, true).Status)

	ambiguous := Result{Status: StatusAmbiguous, ResolvedZoneIDs: []uuid.UUID{uuid.New()}}
	require.Equal(t, StatusAmbiguous, ClassifyCoverage(ambiguous, false).Status, "ambiguous is never silently turned into unsupported")
}

func TestParseGeometryNormalizesPolygonAndMultiPolygon(t *testing.T) {
	polygon := []byte(`{"type":"Polygon","coordinates":[[[7.2,5.0],[7.4,5.0],[7.4,5.2],[7.2,5.2],[7.2,5.0]]]}`)
	mp, bbox, err := ParseGeometry(polygon)
	require.NoError(t, err)
	require.Len(t, mp, 1)
	require.Equal(t, 5.0, bbox.MinLat)
	require.Equal(t, 7.4, bbox.MaxLng)
	require.True(t, mp.Contains(5.1, 7.3))
	require.False(t, mp.Contains(5.3, 7.3))

	multi := []byte(`{"type":"MultiPolygon","coordinates":[[[[7.2,5.0],[7.4,5.0],[7.4,5.2],[7.2,5.2],[7.2,5.0]]],[[[7.6,5.6],[7.7,5.6],[7.7,5.7],[7.6,5.7],[7.6,5.6]]]]}`)
	mp, _, err = ParseGeometry(multi)
	require.NoError(t, err)
	require.Len(t, mp, 2)
	require.True(t, mp.Contains(5.65, 7.65))
}

func TestGeometryHoleIsExcluded(t *testing.T) {
	raw := []byte(`{"type":"Polygon","coordinates":[[[7.0,5.0],[7.4,5.0],[7.4,5.4],[7.0,5.4],[7.0,5.0]],[[7.1,5.1],[7.3,5.1],[7.3,5.3],[7.1,5.3],[7.1,5.1]]]}`)
	mp, _, err := ParseGeometry(raw)
	require.NoError(t, err)
	require.True(t, mp.Contains(5.05, 7.05))
	require.False(t, mp.Contains(5.2, 7.2))
}

// ---- service and cache tests ----

type fakeSource struct {
	version int64
	data    BoundaryData
	loads   int
}

func (f *fakeSource) BoundaryVersion(context.Context) (int64, error) { return f.version, nil }
func (f *fakeSource) LoadBoundaries(context.Context) (BoundaryData, error) {
	f.loads++
	return f.data, nil
}

type cacheEntry struct {
	version   int64
	result    Result
	expiresAt time.Time
}

type fakeCache struct {
	entries map[string]cacheEntry
}

func (f *fakeCache) GetCachedResolution(_ context.Context, key string, version int64, now time.Time) (Result, bool, error) {
	entry, ok := f.entries[key]
	if !ok || entry.version != version || !entry.expiresAt.After(now) {
		return Result{}, false, nil
	}
	return entry.result, true, nil
}

func (f *fakeCache) PutCachedResolution(_ context.Context, key string, version int64, result Result, expiresAt time.Time) error {
	if f.entries == nil {
		f.entries = make(map[string]cacheEntry)
	}
	f.entries[key] = cacheEntry{version: version, result: result, expiresAt: expiresAt}
	return nil
}

type fakeCoverage struct {
	covered bool
	calls   int
	err     error
}

func (f *fakeCoverage) ZoneCovered(context.Context, uuid.UUID, string, string) (bool, error) {
	f.calls++
	return f.covered, f.err
}

func TestServiceCachesAndInvalidatesOnBoundaryVersion(t *testing.T) {
	ids := testIDs()
	source := &fakeSource{version: 1, data: testBoundaryData()}
	cache := &fakeCache{}
	service := NewService(source, cache, nil)
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	first, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.NoError(t, err)
	require.Equal(t, StatusResolved, first.Status)
	key := CoordCacheKey(5.04, 7.38)
	entry, ok := cache.entries[key]
	require.True(t, ok)
	require.Equal(t, int64(1), entry.version)
	require.Equal(t, now.Add(CacheTTL), entry.expiresAt)
	require.Equal(t, 1, source.loads)

	// Cache hit: result comes from cache and resolver data is not reloaded.
	second, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.NoError(t, err)
	require.Equal(t, first, second)
	require.Equal(t, 1, source.loads)

	// A boundary change bumps the version. The old row is a miss and the
	// resolver reloads the new data.
	source.version = 2
	source.data = testBoundaryData()
	for i := range source.data.LGAs {
		if source.data.LGAs[i].GeoZoneID == ids["aba_north"] {
			source.data.LGAs[i].Area = area(rect(5.0, 7.2, 5.02, 7.3))
		}
	}
	third, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.NoError(t, err)
	require.Equal(t, 2, source.loads)
	require.Equal(t, int64(2), cache.entries[key].version)
	require.NotEqual(t, first, third)
}

func TestServiceCacheExpires(t *testing.T) {
	source := &fakeSource{version: 1, data: testBoundaryData()}
	cache := &fakeCache{}
	service := NewService(source, cache, nil)
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }
	_, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.NoError(t, err)
	now = now.Add(CacheTTL + time.Second)
	_, err = service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.NoError(t, err)
	require.Equal(t, 1, source.loads)
	entry := cache.entries[CoordCacheKey(5.04, 7.38)]
	require.Equal(t, now.Add(CacheTTL), entry.expiresAt, "expired row is replaced with a new 30-day row")
}

func TestServiceCoverageIsFreshAndNotCached(t *testing.T) {
	source := &fakeSource{version: 1, data: testBoundaryData()}
	cache := &fakeCache{}
	coverage := &fakeCoverage{covered: false}
	service := NewService(source, cache, coverage)

	first, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38, ServiceMode: "pickup", Side: "origin"})
	require.NoError(t, err)
	require.Equal(t, StatusUnsupported, first.Status)
	entry := cache.entries[CoordCacheKey(5.04, 7.38)]
	require.Equal(t, StatusResolved, entry.result.Status, "cache holds geometry only, not coverage")

	coverage.covered = true
	second, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38, ServiceMode: "pickup", Side: "origin"})
	require.NoError(t, err)
	require.Equal(t, StatusResolved, second.Status)
	require.Equal(t, 2, coverage.calls)
}

func TestServiceHintsAreAppliedAfterCache(t *testing.T) {
	source := &fakeSource{version: 1, data: testBoundaryData()}
	cache := &fakeCache{}
	service := NewService(source, cache, nil)

	// A mismatching hint makes this response ambiguous.
	hinted, err := service.Resolve(context.Background(), ResolveInput{
		Latitude: 5.04, Longitude: 7.38, Hints: Hints{LGA: "Aba South", State: "Abia"},
	})
	require.NoError(t, err)
	require.Equal(t, StatusAmbiguous, hinted.Status)
	require.Contains(t, hinted.Flags, "hint_lga_mismatch")

	// The stored row is the hint-free result.
	entry := cache.entries[CoordCacheKey(5.04, 7.38)]
	require.Equal(t, StatusResolved, entry.result.Status)
	require.Empty(t, entry.result.Flags)

	// A later request without hints gets the clean result from the same cache row.
	plain, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.NoError(t, err)
	require.Equal(t, StatusResolved, plain.Status)
	require.Empty(t, plain.Flags)
	require.Equal(t, 1, source.loads)
}

func TestServiceCoverageErrorIsReturned(t *testing.T) {
	source := &fakeSource{version: 1, data: testBoundaryData()}
	service := NewService(source, nil, &fakeCoverage{err: errors.New("db down")})
	_, err := service.Resolve(context.Background(), ResolveInput{Latitude: 5.04, Longitude: 7.38})
	require.Error(t, err)
}

func TestCoordCacheKeyRounds(t *testing.T) {
	require.Equal(t, "coord:5.1235:7.4000", CoordCacheKey(5.12346, 7.4))
	require.Equal(t, "coord:0.0000:0.0000", CoordCacheKey(-0.00001, 0))
}

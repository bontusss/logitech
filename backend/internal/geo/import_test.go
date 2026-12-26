package geo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestParseBoundaryFileOCHA(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "adm2.geojson")
	raw := `{
		"type": "FeatureCollection",
		"features": [{
			"type": "Feature",
			"properties": {"adm1_name": "Abia", "adm2_name": "Isiukwuato", "adm2_pcode": "NG01005"},
			"geometry": {"type": "Polygon", "coordinates": [[[7.2,5.0],[7.4,5.0],[7.4,5.2],[7.2,5.2],[7.2,5.0]]]}
		}]
	}`
	require.NoError(t, os.WriteFile(path, []byte(raw), 0o600))
	features, err := ParseBoundaryFile(path, 2)
	require.NoError(t, err)
	require.Len(t, features, 1)
	require.Equal(t, "Abia", features[0].StateName)
	require.Equal(t, "Isiukwuato", features[0].LGAName)
	require.Equal(t, "NG01005", features[0].OfficialCode)
	require.True(t, features[0].Geometry.Contains(5.1, 7.3))
}

func TestParseBoundaryFileGeoBoundaries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "adm2.json")
	raw := `{
		"type": "FeatureCollection",
		"features": [{
			"type": "Feature",
			"properties": {"shapeName": "Aba North", "shapeID": "NGA-ADM2-123"},
			"geometry": {"type": "Polygon", "coordinates": [[[7.2,5.0],[7.4,5.0],[7.4,5.2],[7.2,5.2],[7.2,5.0]]]}
		}]
	}`
	require.NoError(t, os.WriteFile(path, []byte(raw), 0o600))
	features, err := ParseBoundaryFile(path, 2)
	require.NoError(t, err)
	require.Len(t, features, 1)
	require.Empty(t, features[0].StateName)
	require.Equal(t, "Aba North", features[0].LGAName)
	require.Equal(t, "NGA-ADM2-123", features[0].OfficialCode)
}

func TestMatchLGAsUsesExplicitAliases(t *testing.T) {
	ids := testIDs()
	targets := []MatchTarget{
		{StateID: ids["abia"], StateName: "Abia", StateCode: "AB", GeoZoneID: ids["aba_north"], LGA: "Aba North", Name: "Aba North"},
		{StateID: ids["abia"], StateName: "Abia", StateCode: "AB", GeoZoneID: uuid.New(), LGA: "Isuikwuato", Name: "Isuikwuato"},
		{StateID: ids["abia"], StateName: "Abia", StateCode: "AB", GeoZoneID: uuid.New(), LGA: "Osisioma", Name: "Osisioma Ngwa"},
	}
	features := []BoundaryFeature{
		{StateName: "Abia", LGAName: "Aba North", OfficialCode: "NG01001"},
		{StateName: "Abia", LGAName: "Isiukwuato", OfficialCode: "NG01005"},
		{StateName: "Abia", LGAName: "Osisioma Ngwa", OfficialCode: "NG01017"},
	}
	result := MatchLGAs(features, targets)
	require.Len(t, result.Matches, 3)
	require.Empty(t, result.Unmatched)
	require.Empty(t, result.Missing)
	matched := map[string]MatchTarget{}
	for _, match := range result.Matches {
		matched[match.Feature.LGAName] = match.Target
	}
	require.Equal(t, "Isuikwuato", matched["Isiukwuato"].LGA)
	require.Equal(t, "Osisioma", matched["Osisioma Ngwa"].LGA)
}

func TestMatchLGAsReportsMissingAndUnmatchedWithoutGuessing(t *testing.T) {
	ids := testIDs()
	targets := []MatchTarget{
		{StateID: ids["abia"], StateName: "Abia", StateCode: "AB", GeoZoneID: ids["aba_north"], LGA: "Aba North", Name: "Aba North"},
		{StateID: ids["abia"], StateName: "Abia", StateCode: "AB", GeoZoneID: ids["aba_south"], LGA: "Aba South", Name: "Aba South"},
	}
	features := []BoundaryFeature{
		{StateName: "Abia", LGAName: "Aba North"},
		{StateName: "Abia", LGAName: "Aba Nort"}, // near miss, no fuzzy match
		{StateName: "Lagos", LGAName: "Ikeja"},   // unsupported state, skipped
	}
	result := MatchLGAs(features, targets)
	require.Len(t, result.Matches, 1)
	require.Len(t, result.Unmatched, 1)
	require.Equal(t, "Aba Nort", result.Unmatched[0].LGAName)
	require.Len(t, result.Missing, 1)
	require.Equal(t, "Aba South", result.Missing[0].LGA)
}

func TestMatchLGAsFCTStateAlias(t *testing.T) {
	fctID := uuid.New()
	targets := []MatchTarget{
		{StateID: fctID, StateName: "FCT", StateCode: "FC", GeoZoneID: uuid.New(), LGA: "Municipal Area Council", Name: "Municipal Area Council"},
	}
	features := []BoundaryFeature{{StateName: "Federal Capital Territory", LGAName: "Abuja Municipal"}}
	result := MatchLGAs(features, targets)
	require.Len(t, result.Matches, 1)
	require.Equal(t, "Municipal Area Council", result.Matches[0].Target.LGA)
}

func TestMatchLGAsWithoutStateNeedsUniqueName(t *testing.T) {
	lagosID, oyoID := uuid.New(), uuid.New()
	targets := []MatchTarget{
		{StateID: lagosID, StateName: "Lagos", StateCode: "LA", GeoZoneID: uuid.New(), LGA: "Surulere Lagos State", Name: "Surulere"},
		{StateID: oyoID, StateName: "Oyo", StateCode: "OY", GeoZoneID: uuid.New(), LGA: "Surulere Oyo State", Name: "Surulere"},
	}
	// geoBoundaries has no state name. "Surulere" is ambiguous and is not guessed.
	result := MatchLGAs([]BoundaryFeature{{LGAName: "Surulere"}}, targets)
	require.Empty(t, result.Matches)
	require.Len(t, result.Unmatched, 1)
	require.Len(t, result.Missing, 2)
}

func TestAssignStatesFromOutlines(t *testing.T) {
	states := []BoundaryFeature{
		{StateName: "Abia", Geometry: rect(5.0, 7.0, 6.0, 8.0), BBox: BBox{MinLat: 5, MinLng: 7, MaxLat: 6, MaxLng: 8}},
	}
	features := []BoundaryFeature{
		{LGAName: "Aba North", Geometry: rect(5.1, 7.2, 5.2, 7.3), BBox: BBox{MinLat: 5.1, MinLng: 7.2, MaxLat: 5.2, MaxLng: 7.3}},
	}
	AssignStatesFromOutlines(features, states)
	require.Equal(t, "Abia", features[0].StateName)
}

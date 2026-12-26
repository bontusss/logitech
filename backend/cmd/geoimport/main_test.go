package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/bol-platform/backend/internal/geo"
)

func TestFileChecksum(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample.geojson")
	require.NoError(t, os.WriteFile(path, []byte("abc"), 0o600))
	first, err := fileChecksum(path)
	require.NoError(t, err)
	require.Equal(t, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", first)
	second, err := fileChecksum(path)
	require.NoError(t, err)
	require.Equal(t, first, second)
}

func TestWriteReportIncludesGapsAndLicences(t *testing.T) {
	zoneID := uuid.New()
	summary := importSummary{
		GeneratedAt:     time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC),
		BoundaryVersion: 7,
		SupportedStates: []stateInfo{{ID: uuid.New(), Code: "AB", Name: "Abia"}},
		OCHALGACount:    18,
		MatchedPrimary:  16,
		MatchedFallback: 1,
		AdminRows: []adminRow{
			{StateName: "Abia", GeoZoneID: uuid.New(), LGA: "Aba North", Name: "Aba North", HasShape: true, Official: "Aba North"},
			{StateName: "Abia", GeoZoneID: zoneID, LGA: "Aba South", Name: "Aba South", HasShape: false},
		},
		Missing:   []geo.MatchTarget{{StateName: "Abia", LGA: "Aba South", GeoZoneID: zoneID}},
		Unmatched: []geo.BoundaryFeature{{StateName: "Abia", LGAName: "Aba Soth", OfficialCode: "NG01002"}},
		Neighbourhoods: []neighbourhoodRow{
			{StateName: "Abia", LGA: "Aba North", Name: "Ariaria", ProviderUses: 2, ShapeKind: ""},
		},
		Datasets: []datasetRecord{{
			Kind: "lga", Source: "ocha_hdx", Version: "COD-AB NGA v01", Licence: "CC BY-IGO",
			Attribution: "OCHA Nigeria / HDX", Checksum: "9a847cae5e294d6c000000",
		}},
	}
	path := filepath.Join(t.TempDir(), "report.md")
	require.NoError(t, writeReport(path, summary))
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	report := string(raw)
	require.Contains(t, report, "CC BY-IGO")
	require.Contains(t, report, "OCHA Nigeria / HDX")
	require.Contains(t, report, "| Aba South |")
	require.Contains(t, report, "Aba Soth")
	require.Contains(t, report, "Ariaria (Aba North, Abia)")
	require.Contains(t, report, "Boundary version after import: `7`")
}

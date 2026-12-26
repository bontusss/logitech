// Command geoimport loads Nigeria boundary data into BOL.
//
// Primary source: OCHA/HDX COD-AB (GeoJSON unzipped files).
// Fallback source: geoBoundaries gbOpen (CC BY 4.0), used only for LGAs the
// primary source misses. Only states with an active, listed provider route are
// imported; re-run when a new state gets its first route.
//
// Example:
//
//	go run ./cmd/geoimport \
//	  -adm0 /path/nga_admin0.geojson \
//	  -adm1 /path/nga_admin1.geojson \
//	  -adm2 /path/nga_admin2.geojson \
//	  -version "COD-AB NGA v01 (2025-10-30)" \
//	  -licence "CC BY-IGO" \
//	  -attribution "OCHA Nigeria / HDX" \
//	  -report ../docs/geo-boundary-report.md
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/bol-platform/backend/internal/database"
	"github.com/bol-platform/backend/internal/geo"
)

type datasetRecord struct {
	ID          uuid.UUID
	Kind        string
	Source      string
	Version     string
	Licence     string
	Attribution string
	Checksum    string
	Notes       string
}

type options struct {
	databaseURL      string
	adm0Path         string
	adm1Path         string
	adm2Path         string
	source           string
	version          string
	licence          string
	attribution      string
	fallbackAdm1Path string
	fallbackAdm2Path string
	fallbackVersion  string
	fallbackLicence  string
	fallbackCompute  string
	reportPath       string
}

type stateInfo struct {
	ID   uuid.UUID
	Code string
	Name string
}

type adminRow struct {
	StateName string
	GeoZoneID uuid.UUID
	LGA       string
	Name      string
	HasShape  bool
	Official  string
}

type neighbourhoodRow struct {
	StateName    string
	LGA          string
	Name         string
	ShapeKind    string
	Source       string
	RadiusM      *int
	ProviderUses int
}

type importSummary struct {
	GeneratedAt        time.Time
	Source             string
	Version            string
	Licence            string
	Attribution        string
	BoundaryVersion    int64
	SupportedStates    []stateInfo
	OCHALGACount       int
	MatchedPrimary     int
	MatchedFallback    int
	Unmatched          []geo.BoundaryFeature
	Missing            []geo.MatchTarget
	MissingStateOutlin []string
	AdminRows          []adminRow
	Neighbourhoods     []neighbourhoodRow
	Datasets           []datasetRecord
	Checksum           string
}

func main() {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load()

	opts := parseFlags()
	if opts.databaseURL == "" {
		fatal("DATABASE_URL or -database is required")
	}
	if opts.adm0Path == "" || opts.adm1Path == "" || opts.adm2Path == "" {
		fatal("-adm0, -adm1 and -adm2 are required")
	}
	if opts.source != "ocha_hdx" && opts.source != "geoboundaries" {
		fatal("-source must be ocha_hdx or geoboundaries")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := database.Connect(ctx, opts.databaseURL)
	if err != nil {
		fatal("database: %v", err)
	}
	defer pool.Close()

	summary, err := runImport(ctx, pool, opts)
	if err != nil {
		fatal("import: %v", err)
	}
	if opts.reportPath != "" {
		if err := writeReport(opts.reportPath, summary); err != nil {
			fatal("write report: %v", err)
		}
		fmt.Printf("report written: %s\n", opts.reportPath)
	}
	fmt.Printf("supported states: %d, LGAs matched: %d (primary %d, fallback %d), missing: %d, unmatched: %d\n",
		len(summary.SupportedStates), summary.MatchedPrimary+summary.MatchedFallback,
		summary.MatchedPrimary, summary.MatchedFallback, len(summary.Missing), len(summary.Unmatched))
}

func parseFlags() options {
	var o options
	flag.StringVar(&o.databaseURL, "database", os.Getenv("DATABASE_URL"), "Postgres URL (default DATABASE_URL)")
	flag.StringVar(&o.adm0Path, "adm0", "", "ADM0 GeoJSON file")
	flag.StringVar(&o.adm1Path, "adm1", "", "ADM1 GeoJSON file")
	flag.StringVar(&o.adm2Path, "adm2", "", "ADM2 GeoJSON file")
	flag.StringVar(&o.source, "source", "ocha_hdx", "primary source: ocha_hdx or geoboundaries")
	flag.StringVar(&o.version, "version", "COD-AB NGA v01 (2025-10-30)", "dataset version")
	flag.StringVar(&o.licence, "licence", "CC BY-IGO", "dataset licence")
	flag.StringVar(&o.attribution, "attribution", "OCHA Nigeria / HDX", "attribution text")
	flag.StringVar(&o.fallbackAdm2Path, "fallback-adm2", "", "optional geoBoundaries ADM2 GeoJSON fallback")
	flag.StringVar(&o.fallbackAdm1Path, "fallback-adm1", "", "optional geoBoundaries ADM1 GeoJSON for fallback state naming")
	flag.StringVar(&o.fallbackVersion, "fallback-version", "geoBoundaries gbOpen NGA ADM2 (GRID3 2022)", "fallback dataset version")
	flag.StringVar(&o.fallbackLicence, "fallback-licence", "CC BY 4.0", "fallback dataset licence")
	flag.StringVar(&o.fallbackCompute, "fallback-attribution", "geoBoundaries gbOpen, GRID3", "fallback attribution")
	flag.StringVar(&o.reportPath, "report", "", "write boundary quality report to this path")
	flag.Parse()
	return o
}

func runImport(ctx context.Context, pool *pgxpool.Pool, opts options) (importSummary, error) {
	primaryADM0, err := geo.ParseBoundaryFile(opts.adm0Path, 0)
	if err != nil {
		return importSummary{}, err
	}
	primaryADM1, err := geo.ParseBoundaryFile(opts.adm1Path, 1)
	if err != nil {
		return importSummary{}, err
	}
	primaryADM2, err := geo.ParseBoundaryFile(opts.adm2Path, 2)
	if err != nil {
		return importSummary{}, err
	}
	countryChecksum, err := fileChecksum(opts.adm0Path)
	if err != nil {
		return importSummary{}, err
	}
	stateChecksum, err := fileChecksum(opts.adm1Path)
	if err != nil {
		return importSummary{}, err
	}
	lgaChecksum, err := fileChecksum(opts.adm2Path)
	if err != nil {
		return importSummary{}, err
	}

	// If geoBoundaries is the primary source, its ADM2 has no state name.
	if opts.source == "geoboundaries" {
		geo.AssignStatesFromOutlines(primaryADM2, primaryADM1)
	}

	supported, err := loadSupportedStates(ctx, pool)
	if err != nil {
		return importSummary{}, err
	}
	supportedByID := make(map[uuid.UUID]stateInfo, len(supported))
	supportedByName := make(map[string]stateInfo, len(supported))
	for _, state := range supported {
		supportedByID[state.ID] = state
		supportedByName[geo.NormalizeBoundaryName(state.Name)] = state
	}

	// Match state outlines for supported states only.
	stateFeatures := make(map[uuid.UUID]geo.BoundaryFeature)
	for _, feature := range primaryADM1 {
		key := normalizeState(feature.StateName)
		if state, ok := supportedByName[key]; ok {
			stateFeatures[state.ID] = feature
		}
	}
	missingStateOutlines := make([]string, 0)
	targets := make([]geo.MatchTarget, 0)
	for _, state := range supported {
		if _, ok := stateFeatures[state.ID]; !ok {
			missingStateOutlines = append(missingStateOutlines, state.Name)
		}
	}
	allTargets, err := loadLGATargets(ctx, pool, supportedByID)
	if err != nil {
		return importSummary{}, err
	}
	matchableTargets := make([]geo.MatchTarget, 0, len(allTargets))
	unreachableTargets := make([]geo.MatchTarget, 0)
	for _, target := range allTargets {
		if _, ok := stateFeatures[target.StateID]; ok {
			matchableTargets = append(matchableTargets, target)
		} else {
			unreachableTargets = append(unreachableTargets, target)
		}
	}
	targets = matchableTargets

	for i := range primaryADM2 {
		primaryADM2[i].Source = opts.source
	}
	primaryResult := geo.MatchLGAs(primaryADM2, targets)
	matches := append([]geo.LGAMatch{}, primaryResult.Matches...)
	unmatched := append([]geo.BoundaryFeature{}, primaryResult.Unmatched...)
	missing := append([]geo.MatchTarget{}, primaryResult.Missing...)

	var fallbackDataset *datasetRecord
	if opts.fallbackAdm2Path != "" && len(primaryResult.Missing) > 0 {
		fallbackADM2, parseErr := geo.ParseBoundaryFile(opts.fallbackAdm2Path, 2)
		if parseErr != nil {
			return importSummary{}, parseErr
		}
		if opts.fallbackAdm1Path != "" {
			fallbackADM1, stateErr := geo.ParseBoundaryFile(opts.fallbackAdm1Path, 1)
			if stateErr != nil {
				return importSummary{}, stateErr
			}
			geo.AssignStatesFromOutlines(fallbackADM2, fallbackADM1)
		}
		for i := range fallbackADM2 {
			fallbackADM2[i].Source = "geoboundaries"
		}
		fallbackResult := geo.MatchLGAs(fallbackADM2, primaryResult.Missing)
		matches = append(matches, fallbackResult.Matches...)
		unmatched = append(unmatched, fallbackResult.Unmatched...)
		missing = fallbackResult.Missing
		if len(fallbackResult.Matches) > 0 {
			sum, sumErr := fileChecksum(opts.fallbackAdm2Path)
			if sumErr != nil {
				return importSummary{}, sumErr
			}
			fallbackDataset = &datasetRecord{
				Kind: "lga", Source: "geoboundaries", Version: opts.fallbackVersion,
				Licence: opts.fallbackLicence, Attribution: opts.fallbackCompute,
				Checksum: sum, Notes: "fallback for LGAs missed by primary source",
			}
		}
	}
	missing = append(missing, unreachableTargets...)
	sort.SliceStable(missing, func(i, j int) bool {
		if missing[i].StateName != missing[j].StateName {
			return missing[i].StateName < missing[j].StateName
		}
		return missing[i].LGA < missing[j].LGA
	})

	// ---- write everything in one transaction ----
	tx, err := pool.Begin(ctx)
	if err != nil {
		return importSummary{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	countryDS, err := insertDataset(ctx, tx, datasetRecord{
		Kind: "country", Source: opts.source, Version: opts.version, Licence: opts.licence,
		Attribution: opts.attribution, Checksum: countryChecksum,
	})
	if err != nil {
		return importSummary{}, err
	}
	stateDS, err := insertDataset(ctx, tx, datasetRecord{
		Kind: "state", Source: opts.source, Version: opts.version, Licence: opts.licence,
		Attribution: opts.attribution, Checksum: stateChecksum,
	})
	if err != nil {
		return importSummary{}, err
	}
	lgaDS, err := insertDataset(ctx, tx, datasetRecord{
		Kind: "lga", Source: opts.source, Version: opts.version, Licence: opts.licence,
		Attribution: opts.attribution, Checksum: lgaChecksum,
	})
	if err != nil {
		return importSummary{}, err
	}
	datasets := []datasetRecord{countryDS, stateDS, lgaDS}
	var fallbackDS *datasetRecord
	if fallbackDataset != nil {
		record, dsErr := insertDataset(ctx, tx, *fallbackDataset)
		if dsErr != nil {
			return importSummary{}, dsErr
		}
		fallbackDS = &record
		datasets = append(datasets, record)
	}

	// Replace the imported set so a state that is no longer supported is
	// dropped, and a re-run is safe.
	if _, err := tx.Exec(ctx, `DELETE FROM geo_lga_boundaries; DELETE FROM geo_state_boundaries; DELETE FROM geo_country_boundaries`); err != nil {
		return importSummary{}, fmt.Errorf("clear old boundaries: %w", err)
	}

	if len(primaryADM0) == 0 {
		return importSummary{}, fmt.Errorf("ADM0 file has no features")
	}
	country := primaryADM0[0]
	if _, err := tx.Exec(ctx, `
		INSERT INTO geo_country_boundaries (country_code, dataset_id, geometry, min_lat, min_lng, max_lat, max_lng)
		VALUES ('NG', $1, $2::jsonb, $3, $4, $5, $6)`,
		countryDS.ID, country.GeometryJSON, country.BBox.MinLat, country.BBox.MinLng, country.BBox.MaxLat, country.BBox.MaxLng); err != nil {
		return importSummary{}, fmt.Errorf("insert country boundary: %w", err)
	}

	for stateID, feature := range stateFeatures {
		if _, err := tx.Exec(ctx, `
			INSERT INTO geo_state_boundaries (state_id, dataset_id, geometry, min_lat, min_lng, max_lat, max_lng)
			VALUES ($1, $2, $3::jsonb, $4, $5, $6, $7)`,
			stateID, stateDS.ID, feature.GeometryJSON, feature.BBox.MinLat, feature.BBox.MinLng, feature.BBox.MaxLat, feature.BBox.MaxLng); err != nil {
			return importSummary{}, fmt.Errorf("insert state boundary %s: %w", stateID, err)
		}
	}

	for _, match := range matches {
		datasetID := lgaDS.ID
		if fallbackDS != nil && match.Feature.Source == "geoboundaries" {
			datasetID = fallbackDS.ID
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO geo_lga_boundaries
				(geo_zone_id, dataset_id, official_state, official_lga, official_code, geometry, min_lat, min_lng, max_lat, max_lng)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8, $9, $10)`,
			match.Target.GeoZoneID, datasetID, match.Feature.StateName, match.Feature.LGAName, match.Feature.OfficialCode,
			match.Feature.GeometryJSON, match.Feature.BBox.MinLat, match.Feature.BBox.MinLng, match.Feature.BBox.MaxLat, match.Feature.BBox.MaxLng); err != nil {
			return importSummary{}, fmt.Errorf("insert LGA boundary %s: %w", match.Target.GeoZoneID, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return importSummary{}, err
	}

	version, err := geo.NewPostgresStore(pool).BoundaryVersion(ctx)
	if err != nil {
		return importSummary{}, err
	}
	summary := importSummary{
		GeneratedAt:        time.Now().UTC(),
		Source:             opts.source,
		Version:            opts.version,
		Licence:            opts.licence,
		Attribution:        opts.attribution,
		BoundaryVersion:    version,
		SupportedStates:    supported,
		OCHALGACount:       len(primaryADM2),
		MatchedPrimary:     len(primaryResult.Matches),
		MatchedFallback:    len(matches) - len(primaryResult.Matches),
		Unmatched:          unmatched,
		Missing:            missing,
		MissingStateOutlin: missingStateOutlines,
		Datasets:           datasets,
		Checksum:           lgaChecksum,
	}
	summary.AdminRows, err = loadAdminRows(ctx, pool, supportedByID)
	if err != nil {
		return importSummary{}, err
	}
	summary.Neighbourhoods, err = loadNeighbourhoods(ctx, pool)
	if err != nil {
		return importSummary{}, err
	}
	return summary, nil
}

func insertDataset(ctx context.Context, tx pgx.Tx, record datasetRecord) (datasetRecord, error) {
	err := tx.QueryRow(ctx, `
		INSERT INTO geo_boundary_datasets
			(kind, source, dataset_version, licence, attribution, checksum, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		record.Kind, record.Source, record.Version, record.Licence, record.Attribution, record.Checksum, record.Notes,
	).Scan(&record.ID)
	return record, err
}

func loadSupportedStates(ctx context.Context, pool *pgxpool.Pool) ([]stateInfo, error) {
	rows, err := pool.Query(ctx, `
		SELECT gs.id, gs.code, gs.name
		FROM geo_states gs
		WHERE EXISTS (
			SELECT 1
			FROM geo_zones gz
			JOIN service_zones sz ON sz.geo_zone_id = gz.id
			JOIN pricing_zone_rates r ON (r.from_zone_id = sz.id OR r.to_zone_id = sz.id)
			JOIN companies c ON c.id = r.company_id AND c.deleted_at IS NULL AND c.status = 'verified'
			LEFT JOIN marketplace_settings ms ON ms.company_id = c.id
			WHERE gz.state_id = gs.id
				AND r.status = 'active'
				AND (r.pickup_available OR r.dropoff_available)
				AND (ms.company_id IS NULL OR (ms.is_listed AND ms.visibility_status = 'listed'))
		)
		ORDER BY gs.name`)
	if err != nil {
		return nil, fmt.Errorf("load supported states: %w", err)
	}
	defer rows.Close()
	states := make([]stateInfo, 0)
	for rows.Next() {
		var state stateInfo
		if err := rows.Scan(&state.ID, &state.Code, &state.Name); err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	return states, rows.Err()
}

func loadLGATargets(ctx context.Context, pool *pgxpool.Pool, supported map[uuid.UUID]stateInfo) ([]geo.MatchTarget, error) {
	rows, err := pool.Query(ctx, `
		SELECT gz.id, gz.state_id, gs.code, gs.name, gz.lga, gz.name
		FROM geo_zones gz
		JOIN geo_states gs ON gs.id = gz.state_id
		WHERE gz.parent_id IS NULL AND gz.status = 'active'
		ORDER BY gs.name, gz.lga, gz.id`)
	if err != nil {
		return nil, fmt.Errorf("load LGA targets: %w", err)
	}
	defer rows.Close()
	targets := make([]geo.MatchTarget, 0)
	for rows.Next() {
		var target geo.MatchTarget
		if err := rows.Scan(&target.GeoZoneID, &target.StateID, &target.StateCode, &target.StateName, &target.LGA, &target.Name); err != nil {
			return nil, err
		}
		if _, ok := supported[target.StateID]; !ok {
			continue
		}
		targets = append(targets, target)
	}
	return targets, rows.Err()
}

func loadAdminRows(ctx context.Context, pool *pgxpool.Pool, supported map[uuid.UUID]stateInfo) ([]adminRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT gz.state, gz.id, gz.lga, gz.name,
		       (lb.geo_zone_id IS NOT NULL), COALESCE(lb.official_lga, '')
		FROM geo_zones gz
		LEFT JOIN geo_lga_boundaries lb ON lb.geo_zone_id = gz.id
		WHERE gz.parent_id IS NULL AND gz.status = 'active'
		ORDER BY gz.state, gz.lga, gz.id`)
	if err != nil {
		return nil, fmt.Errorf("load LGA report rows: %w", err)
	}
	defer rows.Close()
	rowsOut := make([]adminRow, 0)
	for rows.Next() {
		var row adminRow
		if err := rows.Scan(&row.StateName, &row.GeoZoneID, &row.LGA, &row.Name, &row.HasShape, &row.Official); err != nil {
			return nil, err
		}
		keep := false
		for _, state := range supported {
			if strings.EqualFold(state.Name, row.StateName) {
				keep = true
				break
			}
		}
		if keep {
			rowsOut = append(rowsOut, row)
		}
	}
	return rowsOut, rows.Err()
}

func loadNeighbourhoods(ctx context.Context, pool *pgxpool.Pool) ([]neighbourhoodRow, error) {
	rows, err := pool.Query(ctx, `
		SELECT gs.name, lga.lga, hood.name,
		       COALESCE(ns.shape_kind, ''), COALESCE(ns.source, ''), ns.radius_m,
		       (SELECT count(*) FROM service_zones sz WHERE sz.geo_zone_id = hood.id)
		FROM geo_zones hood
		JOIN geo_zones lga ON lga.id = hood.parent_id
		JOIN geo_states gs ON gs.id = lga.state_id
		LEFT JOIN geo_neighbourhood_shapes ns ON ns.geo_zone_id = hood.id
		ORDER BY gs.name, lga.lga, hood.name, hood.id`)
	if err != nil {
		return nil, fmt.Errorf("load neighbourhood report rows: %w", err)
	}
	defer rows.Close()
	items := make([]neighbourhoodRow, 0)
	for rows.Next() {
		var item neighbourhoodRow
		if err := rows.Scan(&item.StateName, &item.LGA, &item.Name, &item.ShapeKind, &item.Source, &item.RadiusM, &item.ProviderUses); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func normalizeState(value string) string {
	normalized := geo.NormalizeBoundaryName(value)
	if alias, ok := geo.StateNameAliases[normalized]; ok {
		return geo.NormalizeBoundaryName(alias)
	}
	return normalized
}

func fileChecksum(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "geoimport: "+format+"\n", args...)
	os.Exit(1)
}

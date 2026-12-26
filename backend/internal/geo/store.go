package geo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore loads boundary data and stores the resolution cache. It is
// both a BoundarySource and a ResolutionCache.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore wraps a pgx pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// BoundaryVersion returns the current boundary version.
func (s *PostgresStore) BoundaryVersion(ctx context.Context) (int64, error) {
	var version int64
	err := s.pool.QueryRow(ctx, `SELECT version FROM geo_boundary_version WHERE id = true`).Scan(&version)
	if err != nil {
		return 0, err
	}
	return version, nil
}

// LoadBoundaries loads country, supported-state, LGA and neighbourhood shapes.
func (s *PostgresStore) LoadBoundaries(ctx context.Context) (BoundaryData, error) {
	var data BoundaryData

	country, err := s.loadCountry(ctx)
	if err != nil {
		return BoundaryData{}, err
	}
	data.Country = country

	states, err := s.loadStates(ctx)
	if err != nil {
		return BoundaryData{}, err
	}
	data.States = states

	lgas, err := s.loadLGAs(ctx)
	if err != nil {
		return BoundaryData{}, err
	}
	data.LGAs = lgas

	hoods, err := s.loadNeighbourhoods(ctx)
	if err != nil {
		return BoundaryData{}, err
	}
	data.Neighbourhoods = hoods
	return data, nil
}

func (s *PostgresStore) loadCountry(ctx context.Context) (*Area, error) {
	var raw string
	err := s.pool.QueryRow(ctx, `
		SELECT geometry::text FROM geo_country_boundaries WHERE country_code = 'NG'`).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load country boundary: %w", err)
	}
	geometry, bbox, err := ParseGeometry([]byte(raw))
	if err != nil {
		return nil, fmt.Errorf("country boundary: %w", err)
	}
	return &Area{Geometry: geometry, BBox: bbox}, nil
}

func (s *PostgresStore) loadStates(ctx context.Context) ([]StateArea, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT gs.id, gs.code, gs.name, sb.geometry::text
		FROM geo_state_boundaries sb
		JOIN geo_states gs ON gs.id = sb.state_id
		ORDER BY gs.name`)
	if err != nil {
		return nil, fmt.Errorf("load state boundaries: %w", err)
	}
	defer rows.Close()
	states := make([]StateArea, 0)
	for rows.Next() {
		var state StateArea
		var raw string
		if err := rows.Scan(&state.StateID, &state.StateCode, &state.StateName, &raw); err != nil {
			return nil, fmt.Errorf("scan state boundary: %w", err)
		}
		geometry, bbox, parseErr := ParseGeometry([]byte(raw))
		if parseErr != nil {
			return nil, fmt.Errorf("state boundary %s: %w", state.StateID, parseErr)
		}
		state.Geometry = geometry
		state.BBox = bbox
		states = append(states, state)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return states, nil
}

func (s *PostgresStore) loadLGAs(ctx context.Context) ([]LgaArea, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT gz.id, gs.id, gs.code, gs.name, gz.lga, gz.name, lb.geometry::text
		FROM geo_lga_boundaries lb
		JOIN geo_zones gz ON gz.id = lb.geo_zone_id
		JOIN geo_states gs ON gs.id = gz.state_id
		WHERE gz.parent_id IS NULL
		ORDER BY gs.name, gz.lga, gz.id`)
	if err != nil {
		return nil, fmt.Errorf("load LGA boundaries: %w", err)
	}
	defer rows.Close()
	lgas := make([]LgaArea, 0)
	for rows.Next() {
		var lga LgaArea
		var raw string
		if err := rows.Scan(&lga.GeoZoneID, &lga.StateID, &lga.StateCode, &lga.State, &lga.LGA, &lga.Name, &raw); err != nil {
			return nil, fmt.Errorf("scan LGA boundary: %w", err)
		}
		geometry, bbox, parseErr := ParseGeometry([]byte(raw))
		if parseErr != nil {
			return nil, fmt.Errorf("LGA boundary %s: %w", lga.GeoZoneID, parseErr)
		}
		lga.Geometry = geometry
		lga.BBox = bbox
		lgas = append(lgas, lga)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return lgas, nil
}

func (s *PostgresStore) loadNeighbourhoods(ctx context.Context) ([]NeighbourhoodShape, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT hood.id, lga.id, gs.id, hood.name, lga.lga, lga.state,
		       ns.shape_kind, COALESCE(ns.geometry::text, ''),
		       ns.center_lat, ns.center_lng, ns.radius_m
		FROM geo_neighbourhood_shapes ns
		JOIN geo_zones hood ON hood.id = ns.geo_zone_id
		JOIN geo_zones lga ON lga.id = hood.parent_id
		JOIN geo_states gs ON gs.id = lga.state_id
		ORDER BY gs.name, lga.lga, hood.name, hood.id`)
	if err != nil {
		return nil, fmt.Errorf("load neighbourhood shapes: %w", err)
	}
	defer rows.Close()
	hoods := make([]NeighbourhoodShape, 0)
	for rows.Next() {
		var hood NeighbourhoodShape
		var raw string
		var centerLat, centerLng *float64
		var radius *int
		if err := rows.Scan(
			&hood.GeoZoneID, &hood.LgaID, &hood.StateID,
			&hood.Name, &hood.LGA, &hood.State,
			&hood.ShapeKind, &raw, &centerLat, &centerLng, &radius,
		); err != nil {
			return nil, fmt.Errorf("scan neighbourhood shape: %w", err)
		}
		if hood.ShapeKind == "polygon" {
			geometry, bbox, parseErr := ParseGeometry([]byte(raw))
			if parseErr != nil {
				return nil, fmt.Errorf("neighbourhood shape %s: %w", hood.GeoZoneID, parseErr)
			}
			hood.Polygon = geometry
			hood.Area = Area{Geometry: geometry, BBox: bbox}
		}
		if centerLat != nil {
			hood.CenterLat = *centerLat
		}
		if centerLng != nil {
			hood.CenterLng = *centerLng
		}
		if radius != nil {
			hood.RadiusM = float64(*radius)
		}
		hoods = append(hoods, hood)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hoods, nil
}

// GetCachedResolution returns a cached result only if it has not expired and
// was built from the current boundary version.
func (s *PostgresStore) GetCachedResolution(ctx context.Context, key string, version int64, now time.Time) (Result, bool, error) {
	var rowVersion int64
	var raw string
	err := s.pool.QueryRow(ctx, `
		SELECT boundary_version, result::text
		FROM location_resolution_cache
		WHERE cache_key = $1 AND expires_at > $2`, key, now).Scan(&rowVersion, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Result{}, false, nil
	}
	if err != nil {
		return Result{}, false, err
	}
	if rowVersion != version {
		return Result{}, false, nil
	}
	var result Result
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return Result{}, false, err
	}
	return result, true, nil
}

// PutCachedResolution writes a BOL-only resolution result.
func (s *PostgresStore) PutCachedResolution(ctx context.Context, key string, version int64, result Result, expiresAt time.Time) error {
	encoded, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO location_resolution_cache (cache_key, boundary_version, result, expires_at)
		VALUES ($1, $2, $3::jsonb, $4)
		ON CONFLICT (cache_key) DO UPDATE SET
			boundary_version = EXCLUDED.boundary_version,
			result = EXCLUDED.result,
			expires_at = EXCLUDED.expires_at,
			created_at = now()`, key, version, string(encoded), expiresAt)
	return err
}

// DeleteExpiredCache removes expired cache rows. It returns the deleted count.
func (s *PostgresStore) DeleteExpiredCache(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM location_resolution_cache WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ZoneCovered reports whether at least one active, listed provider route
// covers a zone on the requested side and service mode. This mirrors the
// recursive zone rules in ListMarketplaceZoneRoutesForLane and includes the
// drop-off facility rule.
func (s *PostgresStore) ZoneCovered(ctx context.Context, zoneID uuid.UUID, serviceMode, side string) (bool, error) {
	if serviceMode != "dropoff" && serviceMode != "pickup" {
		serviceMode = "any"
	}
	if side != "destination" {
		side = "origin"
	}
	var covered bool
	err := s.pool.QueryRow(ctx, `
		WITH RECURSIVE zone_ancestors AS (
			SELECT gz.id FROM geo_zones gz WHERE gz.id = $1
			UNION ALL
			SELECT g.parent_id FROM geo_zones g
			JOIN zone_ancestors a ON g.id = a.id
			WHERE g.parent_id IS NOT NULL
		), zone_descendants AS (
			SELECT gz.id FROM geo_zones gz WHERE gz.id = $1
			UNION ALL
			SELECT g.id FROM geo_zones g
			JOIN zone_descendants d ON g.parent_id = d.id
			WHERE g.status = 'active'
		)
		SELECT EXISTS (
			SELECT 1
			FROM pricing_zone_rates r
			JOIN companies c ON c.id = r.company_id
				AND c.deleted_at IS NULL AND c.status = 'verified'
			JOIN service_zones fz ON fz.id = r.from_zone_id AND fz.company_id = c.id
			JOIN service_zones tz ON tz.id = r.to_zone_id AND tz.company_id = c.id
			JOIN geo_zones fg ON fg.id = fz.geo_zone_id
			JOIN geo_zones tg ON tg.id = tz.geo_zone_id
			LEFT JOIN marketplace_settings ms ON ms.company_id = c.id
			LEFT JOIN branches hub ON hub.id = r.dropoff_branch_id
				AND hub.company_id = c.id AND hub.deleted_at IS NULL AND hub.status = 'active'
			WHERE r.status = 'active'
				AND (ms.company_id IS NULL OR (ms.is_listed AND ms.visibility_status = 'listed'))
				AND (
					($2 = 'dropoff' AND r.dropoff_available)
					OR ($2 = 'pickup' AND r.pickup_available)
					OR ($2 = 'any' AND (r.pickup_available OR r.dropoff_available))
				)
				AND ($2 <> 'dropoff' OR hub.id IS NOT NULL)
				AND (
					($3 = 'destination' AND tz.geo_zone_id IN (SELECT id FROM zone_ancestors))
					OR (
						$3 = 'origin' AND $2 IN ('dropoff', 'any')
						AND fz.geo_zone_id IN (
							SELECT id FROM zone_ancestors UNION SELECT id FROM zone_descendants
						)
					)
					OR (
						$3 = 'origin' AND $2 = 'pickup'
						AND fz.geo_zone_id IN (SELECT id FROM zone_ancestors)
					)
				)
		)`, zoneID, serviceMode, side).Scan(&covered)
	if err != nil {
		return false, err
	}
	return covered, nil
}

package geocoder

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bol-platform/backend/internal/geo"
)

// Store persists address sessions, provider usage, health, events and the
// provider-keyed BOL resolution cache.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type SessionRecord struct {
	Session
	Token           string
	SuggestionCache []byte
	Degraded        bool
}

func randomToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func nullableUUIDString(value *string) *uuid.UUID {
	if value == nil || *value == "" {
		return nil
	}
	id, err := uuid.Parse(*value)
	if err != nil {
		return nil
	}
	return &id
}

func (s *Store) CreateSession(ctx context.Context, provider, providerToken string, customerID *string, ttl time.Duration) (SessionRecord, error) {
	if s == nil || s.pool == nil {
		return SessionRecord{}, ErrProviderUnavailable
	}
	token, err := randomToken(32)
	if err != nil {
		return SessionRecord{}, err
	}
	now := time.Now().UTC()
	expiresAt := now.Add(ttl)
	var id uuid.UUID
	err = s.pool.QueryRow(ctx, `
		INSERT INTO address_search_sessions
			(handle_hash, provider, provider_session_token, customer_id, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		hashToken(token), provider, providerToken, nullableUUIDString(customerID), expiresAt,
	).Scan(&id)
	if err != nil {
		return SessionRecord{}, fmt.Errorf("create address session: %w", err)
	}
	return SessionRecord{
		Session: Session{
			ID:                   id.String(),
			Provider:             provider,
			ProviderSessionToken: providerToken,
			CustomerID:           customerID,
			ExpiresAt:            expiresAt,
		},
		Token:           token,
		SuggestionCache: []byte("{}"),
	}, nil
}

func (s *Store) GetSessionByToken(ctx context.Context, token string) (SessionRecord, error) {
	if s == nil || s.pool == nil {
		return SessionRecord{}, ErrInvalidSession
	}
	var record SessionRecord
	var id uuid.UUID
	var customerID *uuid.UUID
	var expiresAt time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT id, provider, provider_session_token, customer_id, degraded, suggestion_cache, expires_at
		FROM address_search_sessions
		WHERE handle_hash = $1 AND expires_at > now()`,
		hashToken(token),
	).Scan(&id, &record.Provider, &record.ProviderSessionToken, &customerID, &record.Degraded, &record.SuggestionCache, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionRecord{}, ErrInvalidSession
	}
	if err != nil {
		return SessionRecord{}, fmt.Errorf("load address session: %w", err)
	}
	record.ID = id.String()
	record.Token = token
	record.ExpiresAt = expiresAt
	if customerID != nil {
		value := customerID.String()
		record.CustomerID = &value
	}
	return record, nil
}

func (s *Store) SessionHash(token string) string {
	return hashToken(token)
}

func (s *Store) UpdateSession(ctx context.Context, id string, suggestionCache []byte, degraded bool) error {
	if s == nil || s.pool == nil {
		return nil
	}
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return ErrInvalidSession
	}
	if len(suggestionCache) == 0 {
		suggestionCache = []byte("{}")
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE address_search_sessions
		SET suggestion_cache = $2::jsonb, degraded = $3, last_used_at = now()
		WHERE id = $1`, sessionID, string(suggestionCache), degraded)
	return err
}

func (s *Store) IncrementUsage(ctx context.Context, provider string, day time.Time, field string) error {
	if s == nil || s.pool == nil {
		return nil
	}
	column := ""
	switch field {
	case "requests":
		column = "requests"
	case "errors":
		column = "errors"
	case "timeouts":
		column = "timeouts"
	case "cap_hit":
		column = "cap_hit"
	default:
		return fmt.Errorf("unknown usage field %q", field)
	}
	_, err := s.pool.Exec(ctx, fmt.Sprintf(`
		INSERT INTO provider_usage_daily (provider, day, %[1]s, updated_at)
		VALUES ($1, $2, 1, now())
		ON CONFLICT (provider, day) DO UPDATE
		SET %[1]s = provider_usage_daily.%[1]s + 1, updated_at = now()`, column),
		provider, day.Format("2006-01-02"))
	return err
}

func (s *Store) RecordHealth(ctx context.Context, provider, status, reason string, latencyMS int) error {
	if s == nil || s.pool == nil {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO provider_health_checks (provider, status, reason, latency_ms)
		VALUES ($1, $2, $3, $4)`, provider, status, reason, latencyMS)
	return err
}

func (s *Store) LogEvent(ctx context.Context, event Event) error {
	if s == nil || s.pool == nil {
		return nil
	}
	var requestID *uuid.UUID
	if event.RequestID != nil {
		requestID = nullableUUIDString(event.RequestID)
	}
	var rank *int32
	if event.RankSelected != nil {
		value := int32(*event.RankSelected)
		rank = &value
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO address_search_events
			(request_id, session_hash, customer_id, provider, event, rank_selected, suggestion_count,
			 status, method, latency_ms, error_code, fallback_step, result_count)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		requestID, event.SessionHash, nullableUUIDString(event.CustomerID), event.Provider, event.Event,
		rank, event.SuggestionCount, event.Status, event.Method, event.LatencyMS,
		event.ErrorCode, event.FallbackStep, event.ResultCount)
	return err
}

func (s *Store) InsertGuestLocation(ctx context.Context, requestID *string, sessionHash string, lat, lng float64, expiresAt time.Time) error {
	if s == nil || s.pool == nil {
		return nil
	}
	var requestUUID *uuid.UUID
	if requestID != nil {
		requestUUID = nullableUUIDString(requestID)
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO address_search_guest_locations
			(request_id, session_hash, latitude, longitude, expires_at)
		VALUES ($1, $2, $3, $4, $5)`,
		requestUUID, sessionHash, lat, lng, expiresAt)
	return err
}

func (s *Store) GetProviderCache(ctx context.Context, provider, placeID string, boundaryVersion int64, now time.Time) (geo.Result, bool, error) {
	if s == nil || s.pool == nil {
		return geo.Result{}, false, nil
	}
	var raw string
	var version int64
	var expiresAt time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT result::text, boundary_version, expires_at
		FROM location_resolution_cache
		WHERE provider = $1 AND provider_place_id = $2`,
		provider, placeID,
	).Scan(&raw, &version, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return geo.Result{}, false, nil
	}
	if err != nil {
		return geo.Result{}, false, fmt.Errorf("read provider cache: %w", err)
	}
	if version != boundaryVersion || !expiresAt.After(now) {
		return geo.Result{}, false, nil
	}
	var result geo.Result
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return geo.Result{}, false, fmt.Errorf("decode provider cache: %w", err)
	}
	return result, true, nil
}

func (s *Store) PutProviderCache(ctx context.Context, provider, placeID string, boundaryVersion int64, result geo.Result, expiresAt time.Time) error {
	if s == nil || s.pool == nil {
		return nil
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO location_resolution_cache
			(cache_key, provider, provider_place_id, boundary_version, result, expires_at)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6)
		ON CONFLICT (provider, provider_place_id)
		WHERE provider IS NOT NULL AND provider_place_id IS NOT NULL
		DO UPDATE SET
			cache_key = EXCLUDED.cache_key,
			boundary_version = EXCLUDED.boundary_version,
			result = EXCLUDED.result,
			expires_at = EXCLUDED.expires_at,
			created_at = now()`,
		"provider:"+provider+":"+placeID, provider, placeID, boundaryVersion, string(raw), expiresAt)
	return err
}

func (s *Store) SupportedBBox(ctx context.Context) (Bias, error) {
	if s == nil || s.pool == nil {
		return Bias{}, nil
	}
	var count int
	var minLat, minLng, maxLat, maxLng *float64
	err := s.pool.QueryRow(ctx, `
		SELECT count(*), min(min_lat), min(min_lng), max(max_lat), max(max_lng)
		FROM geo_state_boundaries`).Scan(&count, &minLat, &minLng, &maxLat, &maxLng)
	if err != nil {
		return Bias{}, fmt.Errorf("load supported bbox: %w", err)
	}
	if count == 0 || minLat == nil || minLng == nil || maxLat == nil || maxLng == nil {
		return Bias{}, nil
	}
	return Bias{Valid: true, MinLat: *minLat, MinLng: *minLng, MaxLat: *maxLat, MaxLng: *maxLng}, nil
}

type ZoneDetails struct {
	ID        uuid.UUID
	StateID   *uuid.UUID
	ParentID  *uuid.UUID
	StateName string
	Name      string
	LGA       string
}

func parseOptionalUUID(value string) *uuid.UUID {
	if value == "" {
		return nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil
	}
	return &id
}

func (s *Store) ZoneDetails(ctx context.Context, zoneID uuid.UUID) (ZoneDetails, error) {
	if s == nil || s.pool == nil {
		return ZoneDetails{}, ErrNotFound
	}
	var details ZoneDetails
	var stateID, parentID string
	err := s.pool.QueryRow(ctx, `
		SELECT gz.id, gz.name, gz.lga,
		       COALESCE(gz.state_id::text, ''), COALESCE(gz.parent_id::text, ''),
		       COALESCE(gs.name, gz.state)
		FROM geo_zones gz
		LEFT JOIN geo_states gs ON gs.id = gz.state_id
		WHERE gz.id = $1`, zoneID,
	).Scan(&details.ID, &details.Name, &details.LGA, &stateID, &parentID, &details.StateName)
	if errors.Is(err, pgx.ErrNoRows) {
		return ZoneDetails{}, ErrNotFound
	}
	if err != nil {
		return ZoneDetails{}, fmt.Errorf("load zone details: %w", err)
	}
	details.StateID = parseOptionalUUID(stateID)
	details.ParentID = parseOptionalUUID(parentID)
	return details, nil
}

type LocationLabels struct {
	StateName         string `json:"state_name,omitempty"`
	LgaName           string `json:"lga_name,omitempty"`
	NeighbourhoodName string `json:"neighbourhood_name,omitempty"`
}

func (s *Store) LocationLabels(ctx context.Context, result geo.Result) (LocationLabels, error) {
	labels := LocationLabels{}
	if s == nil || s.pool == nil {
		return labels, nil
	}
	if result.StateID != nil {
		_ = s.pool.QueryRow(ctx, `SELECT name FROM geo_states WHERE id = $1`, *result.StateID).Scan(&labels.StateName)
	}
	if result.LgaID != nil {
		_ = s.pool.QueryRow(ctx, `SELECT COALESCE(NULLIF(lga, ''), name) FROM geo_zones WHERE id = $1`, *result.LgaID).Scan(&labels.LgaName)
	}
	if result.NeighbourhoodZoneID != nil {
		_ = s.pool.QueryRow(ctx, `SELECT name FROM geo_zones WHERE id = $1`, *result.NeighbourhoodZoneID).Scan(&labels.NeighbourhoodName)
	}
	return labels, nil
}

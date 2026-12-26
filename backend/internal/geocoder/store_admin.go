package geocoder

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ProviderSettings is the single row of admin-controlled location settings.
type ProviderSettings struct {
	ActiveProvider    string     `json:"active_provider"`
	FallbackProvider  string     `json:"fallback_provider"`
	AutoSwitchOnCap   bool       `json:"auto_switch_on_cap"`
	UpdatedAt         *time.Time `json:"updated_at"`
	UpdatedBy         *uuid.UUID `json:"updated_by"`
}

func (s *Store) GetProviderSettings(ctx context.Context, defaultActive string) (ProviderSettings, error) {
	if defaultActive == "" {
		defaultActive = ProviderGeoapify
	}
	if s == nil || s.pool == nil {
		return ProviderSettings{ActiveProvider: defaultActive}, nil
	}
	var settings ProviderSettings
	var fallback *string
	err := s.pool.QueryRow(ctx, `
		SELECT active_provider, fallback_provider, auto_switch_on_cap, updated_at, updated_by
		FROM location_provider_settings WHERE id = true`).Scan(
		&settings.ActiveProvider, &fallback, &settings.AutoSwitchOnCap,
		&settings.UpdatedAt, &settings.UpdatedBy,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderSettings{ActiveProvider: defaultActive}, nil
	}
	if err != nil {
		return ProviderSettings{}, err
	}
	if fallback != nil {
		settings.FallbackProvider = *fallback
	}
	return settings, nil
}

func (s *Store) SaveProviderSettings(ctx context.Context, active, fallback string, autoSwitch bool, updatedBy *uuid.UUID) error {
	if s == nil || s.pool == nil {
		return ErrProviderUnavailable
	}
	var fallbackValue *string
	if fallback != "" {
		value := fallback
		fallbackValue = &value
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO location_provider_settings
			(id, active_provider, fallback_provider, auto_switch_on_cap, updated_at, updated_by)
		VALUES (true, $1, $2, $3, now(), $4)
		ON CONFLICT (id) DO UPDATE SET
			active_provider = EXCLUDED.active_provider,
			fallback_provider = EXCLUDED.fallback_provider,
			auto_switch_on_cap = EXCLUDED.auto_switch_on_cap,
			updated_at = now(),
			updated_by = EXCLUDED.updated_by`,
		active, fallbackValue, autoSwitch, updatedBy)
	return err
}

func (s *Store) UpdateSessionProvider(ctx context.Context, id, provider, providerToken string) error {
	if s == nil || s.pool == nil {
		return nil
	}
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return ErrInvalidSession
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE address_search_sessions
		SET provider = $2, provider_session_token = $3, last_used_at = now()
		WHERE id = $1`, sessionID, provider, providerToken)
	return err
}

type ProviderUsage struct {
	Requests int `json:"requests"`
	Errors   int `json:"errors"`
	Timeouts int `json:"timeouts"`
	CapHit   int `json:"cap_hit"`
}

func (s *Store) ProviderUsage(ctx context.Context, provider string, day time.Time) (ProviderUsage, error) {
	if s == nil || s.pool == nil {
		return ProviderUsage{}, nil
	}
	var usage ProviderUsage
	err := s.pool.QueryRow(ctx, `
		SELECT requests, errors, timeouts, cap_hit
		FROM provider_usage_daily WHERE provider = $1 AND day = $2`,
		provider, day.UTC().Format("2006-01-02")).Scan(
		&usage.Requests, &usage.Errors, &usage.Timeouts, &usage.CapHit)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProviderUsage{}, nil
	}
	return usage, err
}

func (s *Store) ProviderErrors24h(ctx context.Context, provider string, since time.Time) (int, error) {
	if s == nil || s.pool == nil {
		return 0, nil
	}
	var count int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM address_search_events
		WHERE provider = $1 AND created_at >= $2
		  AND event IN ('provider_error', 'provider_timeout')`, provider, since).Scan(&count)
	return count, err
}

func (s *Store) LatestProviderHealth(ctx context.Context, provider string) (Health, bool, error) {
	if s == nil || s.pool == nil {
		return Health{}, false, nil
	}
	var health Health
	var checkedAt time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT status, reason, latency_ms, checked_at
		FROM provider_health_checks
		WHERE provider = $1
		ORDER BY checked_at DESC LIMIT 1`, provider).Scan(
		&health.Status, &health.Reason, &health.LatencyMS, &checkedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Health{}, false, nil
	}
	if err != nil {
		return Health{}, false, err
	}
	health.CheckedAt = checkedAt
	return health, true, nil
}

// ProviderAnalytics is one provider's aggregated address-search metrics.
type ProviderAnalytics struct {
	Provider                 string  `json:"provider"`
	AutocompleteSessions     int     `json:"autocomplete_sessions"`
	SelectedSessions         int     `json:"selected_sessions"`
	SuggestionHitRate        float64 `json:"suggestion_hit_rate"`
	SelectedTop3             int     `json:"selected_top3"`
	SelectedTop3Rate         float64 `json:"selected_top3_rate"`
	Resolved                 int     `json:"resolved"`
	Ambiguous                int     `json:"ambiguous"`
	Unsupported              int     `json:"unsupported"`
	Unresolved               int     `json:"unresolved"`
	PinDrop                  int     `json:"pin_drop"`
	ManualFallback           int     `json:"manual_fallback"`
	ProviderErrors           int     `json:"provider_errors"`
	ProviderTimeouts         int     `json:"provider_timeouts"`
	AutocompleteLatencyP50MS float64 `json:"autocomplete_latency_p50_ms"`
	AutocompleteLatencyP95MS float64 `json:"autocomplete_latency_p95_ms"`
	ResolveLatencyP50MS      float64 `json:"resolve_latency_p50_ms"`
	ResolveLatencyP95MS      float64 `json:"resolve_latency_p95_ms"`
	ZeroProviders            int     `json:"zero_providers"`
	ZeroUnsupported          int     `json:"zero_unsupported"`
	ZeroNoDirectLane         int     `json:"zero_no_direct_lane"`
}

type DemandSignal struct {
	State       string `json:"state"`
	LGA         string `json:"lga"`
	ZoneID      string `json:"zone_id"`
	SearchCount int    `json:"search_count"`
}

type SearchPathComparison struct {
	SearchPath    string  `json:"search_path"`
	Searches      int     `json:"searches"`
	ZeroResults   int     `json:"zero_results"`
	AverageResult float64 `json:"average_results"`
}

type AddressSearchAnalytics struct {
	Providers    []ProviderAnalytics      `json:"providers"`
	DemandSignals []DemandSignal           `json:"demand_signals"`
	Comparison   []SearchPathComparison   `json:"comparison"`
}

func (s *Store) Analytics(ctx context.Context, from, to time.Time) (AddressSearchAnalytics, error) {
	result := AddressSearchAnalytics{
		Providers: []ProviderAnalytics{}, DemandSignals: []DemandSignal{}, Comparison: []SearchPathComparison{},
	}
	if s == nil || s.pool == nil {
		return result, nil
	}
	rows, err := s.pool.Query(ctx, `
		SELECT provider,
		       count(DISTINCT session_hash) FILTER (WHERE event = 'autocomplete'),
		       count(DISTINCT session_hash) FILTER (WHERE event = 'suggestion_selected'),
		       count(*) FILTER (WHERE event = 'suggestion_selected' AND rank_selected BETWEEN 1 AND 3),
		       count(*) FILTER (WHERE status = 'resolved' OR event = 'resolved'),
		       count(*) FILTER (WHERE status = 'ambiguous' OR event = 'ambiguous'),
		       count(*) FILTER (WHERE status = 'unsupported' OR event = 'unsupported'),
		       count(*) FILTER (WHERE status = 'unresolved' OR event = 'unresolved'),
		       count(*) FILTER (WHERE event = 'pin_drop'),
		       count(*) FILTER (WHERE event = 'manual_fallback'),
		       count(*) FILTER (WHERE event = 'provider_error'),
		       count(*) FILTER (WHERE event = 'provider_timeout'),
		       COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY latency_ms)
		         FILTER (WHERE event = 'autocomplete' AND latency_ms > 0), 0),
		       COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms)
		         FILTER (WHERE event = 'autocomplete' AND latency_ms > 0), 0),
		       COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY latency_ms)
		         FILTER (WHERE event IN ('suggestion_selected', 'pin_drop', 'resolved', 'ambiguous', 'unsupported', 'unresolved') AND latency_ms > 0), 0),
		       COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY latency_ms)
		         FILTER (WHERE event IN ('suggestion_selected', 'pin_drop', 'resolved', 'ambiguous', 'unsupported', 'unresolved') AND latency_ms > 0), 0),
		       count(*) FILTER (WHERE event = 'search_completed' AND result_count = 0),
		       count(*) FILTER (WHERE event = 'search_completed' AND result_count = 0 AND status = 'unsupported'),
		       count(*) FILTER (WHERE event = 'search_completed' AND result_count = 0 AND status <> 'unsupported')
		FROM address_search_events
		WHERE created_at >= $1 AND created_at < $2
		GROUP BY provider
		ORDER BY provider`, from, to)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var item ProviderAnalytics
		if scanErr := rows.Scan(
			&item.Provider, &item.AutocompleteSessions, &item.SelectedSessions, &item.SelectedTop3,
			&item.Resolved, &item.Ambiguous, &item.Unsupported, &item.Unresolved,
			&item.PinDrop, &item.ManualFallback, &item.ProviderErrors, &item.ProviderTimeouts,
			&item.AutocompleteLatencyP50MS, &item.AutocompleteLatencyP95MS,
			&item.ResolveLatencyP50MS, &item.ResolveLatencyP95MS,
			&item.ZeroProviders, &item.ZeroUnsupported, &item.ZeroNoDirectLane,
		); scanErr != nil {
			return result, scanErr
		}
		if item.AutocompleteSessions > 0 {
			item.SuggestionHitRate = float64(item.SelectedSessions) / float64(item.AutocompleteSessions)
		}
		if item.SelectedSessions > 0 {
			item.SelectedTop3Rate = float64(item.SelectedTop3) / float64(item.SelectedSessions)
		} else if item.SelectedTop3 > 0 {
			item.SelectedTop3Rate = 1
		}
		result.Providers = append(result.Providers, item)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}

	demandRows, err := s.pool.Query(ctx, `
		SELECT COALESCE(origin_state, ''), COALESCE(origin_city, ''),
		       COALESCE(origin_geo_zone_id::text, ''), count(*)
		FROM marketplace_search_logs
		WHERE search_path = 'address' AND result_count = 0
		  AND created_at >= $1 AND created_at < $2
		GROUP BY 1, 2, 3
		UNION ALL
		SELECT COALESCE(destination_state, ''), COALESCE(destination_city, ''),
		       COALESCE(destination_geo_zone_id::text, ''), count(*)
		FROM marketplace_search_logs
		WHERE search_path = 'address' AND result_count = 0
		  AND created_at >= $1 AND created_at < $2
		GROUP BY 1, 2, 3
		ORDER BY count(*) DESC
		LIMIT 50`, from, to)
	if err != nil {
		return result, err
	}
	defer demandRows.Close()
	merged := map[string]DemandSignal{}
	order := []string{}
	for demandRows.Next() {
		var signal DemandSignal
		var count int
		if scanErr := demandRows.Scan(&signal.State, &signal.LGA, &signal.ZoneID, &count); scanErr != nil {
			return result, scanErr
		}
		key := signal.State + "|" + signal.LGA + "|" + signal.ZoneID
		existing, ok := merged[key]
		if !ok {
			signal.SearchCount = count
			merged[key] = signal
			order = append(order, key)
		} else {
			existing.SearchCount += count
			merged[key] = existing
		}
	}
	for _, key := range order {
		result.DemandSignals = append(result.DemandSignals, merged[key])
	}

	comparisonRows, err := s.pool.Query(ctx, `
		SELECT search_path, count(*),
		       count(*) FILTER (WHERE result_count = 0),
		       COALESCE(avg(result_count), 0)
		FROM marketplace_search_logs
		WHERE created_at >= $1 AND created_at < $2
		GROUP BY search_path
		ORDER BY search_path`, from, to)
	if err != nil {
		return result, err
	}
	defer comparisonRows.Close()
	for comparisonRows.Next() {
		var item SearchPathComparison
		if scanErr := comparisonRows.Scan(&item.SearchPath, &item.Searches, &item.ZeroResults, &item.AverageResult); scanErr != nil {
			return result, scanErr
		}
		result.Comparison = append(result.Comparison, item)
	}
	return result, demandRows.Err()
}

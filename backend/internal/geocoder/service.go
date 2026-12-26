package geocoder

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/bol-platform/backend/internal/geo"
)

// Deps are the runtime dependencies for the address-search service.
type Deps struct {
	Store            *Store
	Geo              *geo.Service
	GeoStore         *geo.PostgresStore
	Signer           *Signer
	Providers        map[string]Provider
	ActiveProvider   string
	GeoapifyDailyCap int
	GeoapifyRPS      int
	GoogleDailyCap   int
	SessionTTL       time.Duration
	Now              func() time.Time
	Log              *slog.Logger
}

// Service coordinates sessions, provider guards, provider-keyed cache,
// signed tokens and BOL resolution.
type Service struct {
	store         *Store
	geo           *geo.Service
	geoStore      *geo.PostgresStore
	signer        *Signer
	providers     map[string]Provider
	guards        map[string]*Guard
	active        string
	defaultActive string
	sessionTTL    time.Duration
	now           func() time.Time
	log           *slog.Logger

	biasMu sync.Mutex
	bias   Bias
	biasAt time.Time

	autoMu         sync.Mutex
	autoSwitched   bool
	autoSwitchFrom string
	autoSwitchTo   string
	autoSwitchDay  time.Time
	autoSwitchHook func(ctx context.Context, from, to string, reverted bool)
}

func NewService(deps Deps) *Service {
	now := deps.Now
	if now == nil {
		now = time.Now
	}
	sessionTTL := deps.SessionTTL
	if sessionTTL <= 0 {
		sessionTTL = 30 * time.Minute
	}
	providers := deps.Providers
	if providers == nil {
		providers = map[string]Provider{}
	}
	guards := map[string]*Guard{
		ProviderGeoapify: NewGuard(ProviderGeoapify, deps.GeoapifyDailyCap, deps.GeoapifyRPS, deps.Store, now),
		ProviderGoogle:   NewGuard(ProviderGoogle, deps.GoogleDailyCap, deps.GeoapifyRPS, deps.Store, now),
	}
	active := strings.ToLower(strings.TrimSpace(deps.ActiveProvider))
	if active == "" {
		active = ProviderGeoapify
	}
	return &Service{
		store: deps.Store, geo: deps.Geo, geoStore: deps.GeoStore, signer: deps.Signer,
		providers: providers, guards: guards, active: active, defaultActive: active,
		sessionTTL: sessionTTL, now: now, log: deps.Log,
	}
}

func (s *Service) ActiveProvider() string { return s.active }

// SetAutoSwitchHook registers the admin notification/audit callback used when
// the temporary cap auto-switch turns on or reverts.
func (s *Service) SetAutoSwitchHook(hook func(ctx context.Context, from, to string, reverted bool)) {
	s.autoSwitchHook = hook
}

// ProviderSettings returns the saved admin location provider settings.
func (s *Service) ProviderSettings(ctx context.Context) (ProviderSettings, error) {
	if s.store == nil {
		return ProviderSettings{ActiveProvider: s.defaultActive}, nil
	}
	return s.store.GetProviderSettings(ctx, s.defaultActive)
}

// ProviderEnabled reports whether a provider is enabled by deployment flag.
func (s *Service) ProviderEnabled(name string) bool {
	switch typed := s.providers[name].(type) {
	case *GoogleAdapter:
		return typed.enabled
	case *GeoapifyAdapter:
		return true
	default:
		return false
	}
}

// ProviderKeyConfigured reports whether a provider key is present. Key values
// are never returned.
func (s *Service) ProviderKeyConfigured(name string) bool {
	switch typed := s.providers[name].(type) {
	case *GeoapifyAdapter:
		return typed.apiKey != ""
	case *GoogleAdapter:
		return typed.apiKey != ""
	default:
		return false
	}
}

// EnabledProviders lists providers that may be selected in admin settings.
func (s *Service) EnabledProviders() []string {
	result := []string{ProviderGeoapify}
	if s.ProviderEnabled(ProviderGoogle) {
		result = append(result, ProviderGoogle)
	}
	return result
}

// CurrentProvider returns the saved active provider (without temporary
// auto-switch), which is the provider advertised to new visitors.
func (s *Service) CurrentProvider(ctx context.Context) string {
	settings, err := s.ProviderSettings(ctx)
	if err != nil {
		return s.defaultActive
	}
	active := strings.ToLower(strings.TrimSpace(settings.ActiveProvider))
	if active != ProviderGeoapify && active != ProviderGoogle {
		return s.defaultActive
	}
	return active
}

type AutoSwitchStatus struct {
	SavedActiveProvider string     `json:"saved_active_provider"`
	EffectiveProvider   string     `json:"effective_provider"`
	AutoSwitched        bool       `json:"auto_switched"`
	SwitchedFrom        string     `json:"switched_from,omitempty"`
	SwitchedTo          string     `json:"switched_to,omitempty"`
	SwitchedDay         *time.Time `json:"switched_day,omitempty"`
	ResetAt             time.Time  `json:"reset_at"`
}

func (s *Service) startOfUTCDay(now time.Time) time.Time {
	utc := now.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) AutoSwitchStatus(ctx context.Context) AutoSwitchStatus {
	now := s.now()
	day := s.startOfUTCDay(now)
	settings, _ := s.ProviderSettings(ctx)
	active := strings.ToLower(strings.TrimSpace(settings.ActiveProvider))
	if active == "" {
		active = s.defaultActive
	}
	s.autoMu.Lock()
	switched := s.autoSwitched
	switchedDay := s.autoSwitchDay
	from, to := s.autoSwitchFrom, s.autoSwitchTo
	s.autoMu.Unlock()
	status := AutoSwitchStatus{
		SavedActiveProvider: active, EffectiveProvider: active,
		AutoSwitched: switched && switchedDay.Equal(day),
		SwitchedFrom: from, SwitchedTo: to, ResetAt: day.Add(24 * time.Hour),
	}
	if status.AutoSwitched {
		status.EffectiveProvider = to
		if switchedDay.IsZero() {
			status.SwitchedDay = nil
		} else {
			switchedDayCopy := switchedDay
			status.SwitchedDay = &switchedDayCopy
		}
	}
	return status
}

func (s *Service) clearAutoSwitch() {
	s.autoMu.Lock()
	s.autoSwitched = false
	s.autoSwitchFrom = ""
	s.autoSwitchTo = ""
	s.autoSwitchDay = time.Time{}
	s.autoMu.Unlock()
}

func (s *Service) validFallback(settings ProviderSettings, active string) string {
	fallback := strings.ToLower(strings.TrimSpace(settings.FallbackProvider))
	if fallback == "" || fallback == active {
		return ""
	}
	if fallback != ProviderGeoapify && fallback != ProviderGoogle {
		return ""
	}
	if !s.ProviderEnabled(fallback) || !s.ProviderKeyConfigured(fallback) {
		return ""
	}
	return fallback
}

func (s *Service) activeCapReached(ctx context.Context, provider string) bool {
	guard := s.guards[provider]
	if guard == nil || guard.dailyCap <= 0 {
		return false
	}
	now := s.now()
	day := s.startOfUTCDay(now)
	if s.store != nil {
		usage, err := s.store.ProviderUsage(ctx, provider, day)
		if err == nil {
			return usage.Requests >= guard.dailyCap
		}
	}
	requests, _, _, _ := guard.Usage()
	return requests >= guard.dailyCap
}

// effectiveActiveProvider reads the admin setting, applies temporary cap
// auto-switch, and reverts after the first successful health probe following
// the UTC day boundary.
func (s *Service) effectiveActiveProvider(ctx context.Context) string {
	settings, err := s.ProviderSettings(ctx)
	if err != nil {
		return s.defaultActive
	}
	active := strings.ToLower(strings.TrimSpace(settings.ActiveProvider))
	if active != ProviderGeoapify && active != ProviderGoogle {
		active = s.defaultActive
	}
	fallback := s.validFallback(settings, active)
	if !settings.AutoSwitchOnCap || fallback == "" {
		s.clearAutoSwitch()
		return active
	}
	day := s.startOfUTCDay(s.now())
	s.autoMu.Lock()
	switched := s.autoSwitched
	from := s.autoSwitchFrom
	to := s.autoSwitchTo
	switchedDay := s.autoSwitchDay
	s.autoMu.Unlock()
	if switched {
		if from != active || to != fallback {
			s.clearAutoSwitch()
		} else if day.After(switchedDay) {
			// First request after the UTC boundary probes the saved active
			// provider. Only a successful probe reverts new sessions.
			if provider, providerErr := s.provider(active); providerErr == nil {
				health := provider.Health(ctx)
				if s.store != nil {
					_ = s.store.RecordHealth(ctx, active, health.Status, health.Reason, health.LatencyMS)
				}
				if health.Status == "ok" {
					s.clearAutoSwitch()
					if s.autoSwitchHook != nil {
						s.autoSwitchHook(ctx, to, active, true)
					}
					return active
				}
			}
			return fallback
		} else {
			return fallback
		}
	}
	if s.activeCapReached(ctx, active) {
		s.autoMu.Lock()
		s.autoSwitched = true
		s.autoSwitchFrom = active
		s.autoSwitchTo = fallback
		s.autoSwitchDay = day
		s.autoMu.Unlock()
		if s.autoSwitchHook != nil {
			s.autoSwitchHook(ctx, active, fallback, false)
		}
		return fallback
	}
	return active
}

func (s *Service) SessionHash(token string) string {
	if s.store == nil {
		return ""
	}
	return s.store.SessionHash(token)
}

func (s *Service) providerConfigured(name string) bool {
	provider := s.providers[name]
	if provider == nil {
		return false
	}
	switch typed := provider.(type) {
	case *GeoapifyAdapter:
		return typed.apiKey != ""
	case *GoogleAdapter:
		return typed.enabled && typed.apiKey != ""
	default:
		return true
	}
}

func (s *Service) provider(name string) (Provider, error) {
	provider := s.providers[name]
	if provider == nil {
		return nil, ErrProviderDisabled
	}
	switch name {
	case ProviderGoogle:
		if !s.providerConfigured(name) {
			return nil, ErrProviderDisabled
		}
	case ProviderGeoapify:
		if !s.providerConfigured(name) {
			return nil, ErrProviderUnavailable
		}
	}
	return provider, nil
}

func (s *Service) effectiveProvider(ctx context.Context, requested string) (string, error) {
	name := strings.ToLower(strings.TrimSpace(requested))
	if name == "" {
		name = s.effectiveActiveProvider(ctx)
	}
	if name != ProviderGeoapify && name != ProviderGoogle {
		return "", ErrProviderDisabled
	}
	if _, err := s.provider(name); err != nil {
		return "", err
	}
	return name, nil
}

// AutocompleteRequest is the first address-search call.
type AutocompleteRequest struct {
	Query        string
	SessionToken string
	Provider     string
	RequestID    string
	CustomerID   *string
	IP           string
}

// AutocompleteResponse is returned to the browser.
type AutocompleteResponse struct {
	SessionToken string       `json:"session_token"`
	Provider     string       `json:"provider"`
	Suggestions  []Suggestion `json:"suggestions"`
	RequestID    string       `json:"request_id"`
}

type cachedPlace struct {
	Place     Place     `json:"place"`
	ExpiresAt time.Time `json:"expires_at"`
}

func decodeSuggestionCache(raw []byte) map[string]cachedPlace {
	cache := map[string]cachedPlace{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &cache)
	}
	return cache
}

func (s *Service) providerSessionToken(provider string) (string, error) {
	if provider == ProviderGoogle {
		return uuid.NewString(), nil
	}
	token, err := randomToken(16)
	if err != nil {
		return "", err
	}
	return token, nil
}

func normalizeModeSide(mode, side string) (string, string) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "pickup" && mode != "dropoff" {
		mode = "any"
	}
	side = strings.ToLower(strings.TrimSpace(side))
	if side != "destination" {
		side = "origin"
	}
	return mode, side
}

func (s *Service) getBias(ctx context.Context) Bias {
	s.biasMu.Lock()
	if !s.biasAt.IsZero() && s.biasAt.Add(5*time.Minute).After(s.now()) {
		bias := s.bias
		s.biasMu.Unlock()
		return bias
	}
	s.biasMu.Unlock()
	if s.store == nil {
		return Bias{}
	}
	bias, err := s.store.SupportedBBox(ctx)
	if err != nil && s.log != nil {
		s.log.Warn("could not load supported states bbox", "error", err)
	}
	s.biasMu.Lock()
	s.bias = bias
	s.biasAt = s.now()
	s.biasMu.Unlock()
	return bias
}

func (s *Service) logEvent(ctx context.Context, event Event) {
	if s.store == nil {
		return
	}
	if err := s.store.LogEvent(ctx, event); err != nil && s.log != nil {
		s.log.Warn("could not write address search event", "event", event.Event, "error", err)
	}
}

// LogEvent lets the HTTP layer record search-level events such as
// search_completed without exposing the store.
func (s *Service) LogEvent(ctx context.Context, event Event) {
	s.logEvent(ctx, event)
}

func (s *Service) loadOrCreateSession(ctx context.Context, token, requestedProvider, customerID string) (SessionRecord, error) {
	if strings.TrimSpace(token) != "" {
		record, err := s.store.GetSessionByToken(ctx, strings.TrimSpace(token))
		if err != nil {
			return SessionRecord{}, err
		}
		if requestedProvider != "" && strings.ToLower(strings.TrimSpace(requestedProvider)) != record.Provider {
			return SessionRecord{}, ErrProviderMismatch
		}
		if customerID != "" && record.CustomerID == nil {
			record.CustomerID = &customerID
		}
		return record, nil
	}
	providerName, err := s.effectiveProvider(ctx, requestedProvider)
	if err != nil {
		return SessionRecord{}, err
	}
	providerSessionToken, err := s.providerSessionToken(providerName)
	if err != nil {
		return SessionRecord{}, err
	}
	var customer *string
	if customerID != "" {
		customer = &customerID
	}
	return s.store.CreateSession(ctx, providerName, providerSessionToken, customer, s.sessionTTL)
}

func (s *Service) fallbackProvider(ctx context.Context, current string) string {
	settings, err := s.ProviderSettings(ctx)
	if err != nil {
		return ""
	}
	fallback := s.validFallback(settings, current)
	if fallback == "" || fallback == current {
		return ""
	}
	return fallback
}

// Autocomplete returns signed suggestions bound to an address session.
func (s *Service) Autocomplete(ctx context.Context, input AutocompleteRequest) (AutocompleteResponse, error) {
	query := strings.TrimSpace(input.Query)
	if len([]rune(query)) < autocompleteMinLen || len([]rune(query)) > autocompleteMaxLen {
		return AutocompleteResponse{}, ErrInvalidInput
	}
	if s.store == nil {
		return AutocompleteResponse{}, ErrProviderUnavailable
	}
	record, err := s.loadOrCreateSession(ctx, input.SessionToken, input.Provider, deref(input.CustomerID))
	if err != nil {
		return AutocompleteResponse{}, err
	}
	provider, err := s.provider(record.Provider)
	if err != nil {
		return AutocompleteResponse{}, err
	}
	requestID := requestIDOrDefault(input.RequestID, "")
	guard := s.guards[record.Provider]
	start := s.now()
	var suggestions []Suggestion
	var callErr error
	latency := 0
	if consumeErr := guard.Consume(ctx); consumeErr != nil {
		callErr = consumeErr
		s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
			CustomerID: record.CustomerID, Provider: record.Provider, Event: "provider_error",
			ErrorCode: errCode(consumeErr), LatencyMS: int(s.now().Sub(start).Milliseconds())})
	} else {
		suggestions, callErr = provider.Autocomplete(ctx, query, record.Session, s.getBias(ctx))
		latency = int(s.now().Sub(start).Milliseconds())
		guard.RecordResult(ctx, callErr)
		if callErr != nil {
			eventName := "provider_error"
			if callErr == ErrProviderTimeout {
				eventName = "provider_timeout"
			}
			s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
				CustomerID: record.CustomerID, Provider: record.Provider, Event: eventName,
				ErrorCode: errCode(callErr), LatencyMS: latency})
		}
	}
	// Fallback chain: if the bound provider fails, try the enabled fallback
	// provider once and move the session binding when it succeeds.
	if callErr != nil {
		if fallback := s.fallbackProvider(ctx, record.Provider); fallback != "" {
			if fallbackAdapter, providerErr := s.provider(fallback); providerErr == nil {
				fallbackGuard := s.guards[fallback]
				if fallbackGuard != nil {
					if consumeErr := fallbackGuard.Consume(ctx); consumeErr == nil {
						fallbackToken, tokenErr := s.providerSessionToken(fallback)
						if tokenErr == nil {
							fallbackSession := record.Session
							fallbackSession.Provider = fallback
							fallbackSession.ProviderSessionToken = fallbackToken
							fallbackStart := s.now()
							fallbackSuggestions, fallbackErr := fallbackAdapter.Autocomplete(ctx, query, fallbackSession, s.getBias(ctx))
							fallbackGuard.RecordResult(ctx, fallbackErr)
							if fallbackErr == nil {
								if updateErr := s.store.UpdateSessionProvider(ctx, record.ID, fallback, fallbackToken); updateErr == nil {
									record.Provider = fallback
									record.ProviderSessionToken = fallbackToken
									record.Session.Provider = fallback
									record.Session.ProviderSessionToken = fallbackToken
									provider = fallbackAdapter
									suggestions = fallbackSuggestions
									latency = int(s.now().Sub(fallbackStart).Milliseconds())
									callErr = nil
								}
							}
						}
					}
				}
			}
		}
	}
	if callErr != nil {
		return AutocompleteResponse{}, callErr
	}

	cache := decodeSuggestionCache(record.SuggestionCache)
	now := s.now()
	for key, entry := range cache {
		if !entry.ExpiresAt.After(now) {
			delete(cache, key)
		}
	}
	expiresAt := now.Add(s.sessionTTL)
	signed := make([]Suggestion, 0, len(suggestions))
	for index, suggestion := range suggestions {
		token, signErr := s.signer.signSuggestionRank(record.Provider, suggestion.SuggestionID, record.ID, index+1, expiresAt)
		if signErr != nil {
			return AutocompleteResponse{}, signErr
		}
		if suggestion.Place != nil {
			cache[suggestion.SuggestionID] = cachedPlace{Place: *suggestion.Place, ExpiresAt: expiresAt}
		}
		signed = append(signed, Suggestion{
			SuggestionID: token, PrimaryText: suggestion.PrimaryText, SecondaryText: suggestion.SecondaryText,
		})
	}
	if encoded, marshalErr := json.Marshal(cache); marshalErr == nil {
		if updateErr := s.store.UpdateSession(ctx, record.ID, encoded, record.Degraded); updateErr != nil && s.log != nil {
			s.log.Warn("could not update address session cache", "error", updateErr)
		}
	}
	s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
		CustomerID: record.CustomerID, Provider: record.Provider, Event: "autocomplete",
		SuggestionCount: len(signed), LatencyMS: latency})
	return AutocompleteResponse{SessionToken: record.Token, Provider: record.Provider, Suggestions: signed, RequestID: requestID}, nil
}

// DetailsRequest selects one signed suggestion and resolves it through BOL.
type DetailsRequest struct {
	SuggestionID string
	Provider     string
	SessionToken string
	ServiceMode  string
	Side         string
	RequestID    string
	CustomerID   *string
}

type CoverageInfo struct {
	Checked bool `json:"checked"`
	Covered bool `json:"covered"`
}

type LocationDisplay struct {
	FormattedAddress string  `json:"formatted_address"`
	Name             string  `json:"name"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	LabelSource      string  `json:"label_source,omitempty"`
}

type ResolvedLocation struct {
	Status              geo.Status      `json:"status"`
	StateID             *uuid.UUID      `json:"state_id"`
	LgaID               *uuid.UUID      `json:"lga_id"`
	NeighbourhoodZoneID *uuid.UUID      `json:"neighbourhood_zone_id"`
	ResolvedZoneIDs     []uuid.UUID     `json:"resolved_zone_ids"`
	Confidence          float64         `json:"confidence"`
	Method              string          `json:"method"`
	Confirmed           bool            `json:"confirmed"`
	Candidates          []geo.Candidate `json:"candidates,omitempty"`
	Flags               []string        `json:"flags,omitempty"`
	StateName           string          `json:"state_name,omitempty"`
	LgaName             string          `json:"lga_name,omitempty"`
	NeighbourhoodName   string          `json:"neighbourhood_name,omitempty"`
}

// ToResolvedLocation converts a BOL result and labels into the API shape.
func ToResolvedLocation(result geo.Result, labels LocationLabels) ResolvedLocation {
	return resolvedLocation(result, labels)
}

func resolvedLocation(result geo.Result, labels LocationLabels) ResolvedLocation {
	return ResolvedLocation{
		Status: result.Status, StateID: result.StateID, LgaID: result.LgaID,
		NeighbourhoodZoneID: result.NeighbourhoodZoneID, ResolvedZoneIDs: nonNilUUIDs(result.ResolvedZoneIDs),
		Confidence: result.Confidence, Method: result.Method, Confirmed: result.Confirmed,
		Candidates: result.Candidates, Flags: result.Flags,
		StateName: labels.StateName, LgaName: labels.LgaName, NeighbourhoodName: labels.NeighbourhoodName,
	}
}

func nonNilUUIDs(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
}

// LocationResponse is the shared shape for details, reverse and confirm.
type LocationResponse struct {
	RequestID            string           `json:"request_id"`
	Provider             string           `json:"provider"`
	SessionToken         string           `json:"session_token"`
	LocationToken        string           `json:"location_token"`
	Display              LocationDisplay  `json:"display"`
	ResolvedLocation     ResolvedLocation `json:"resolved_location"`
	RequiresConfirmation bool             `json:"requires_confirmation"`
	Coverage             CoverageInfo     `json:"coverage"`
	Attribution          string           `json:"attribution"`
	LabelSource          string           `json:"label_source,omitempty"`
	ReverseFallback      bool             `json:"reverse_fallback,omitempty"`
}

func hitsFromComponents(components AddressComponents) geo.Hints {
	return geo.Hints{
		CountryCode: components.CountryCode, State: components.State, LGA: components.LGA,
		Locality: components.Locality, Neighbourhood: components.Neighbourhood,
	}
}

func (s *Service) classify(ctx context.Context, result geo.Result, mode, side string) (geo.Result, CoverageInfo, error) {
	mode, side = normalizeModeSide(mode, side)
	if result.Status != geo.StatusResolved {
		return result, CoverageInfo{Checked: false}, nil
	}
	zone := result.PrimaryZoneID()
	if zone == nil || s.geoStore == nil {
		return result, CoverageInfo{Checked: false}, nil
	}
	covered, err := s.geoStore.ZoneCovered(ctx, *zone, mode, side)
	if err != nil {
		return result, CoverageInfo{}, err
	}
	info := CoverageInfo{Checked: true, Covered: covered}
	return geo.ClassifyCoverage(result, covered), info, nil
}

func (s *Service) resolvePlace(ctx context.Context, provider string, place Place, mode, side string, applyCoverage bool) (geo.Result, LocationLabels, CoverageInfo, error) {
	if code := strings.ToLower(strings.TrimSpace(place.Components.CountryCode)); code != "" && code != "ng" {
		result := geo.Result{
			Status: geo.StatusUnresolved, Confidence: 0.1, Method: "outside_nigeria",
			ResolvedZoneIDs: []uuid.UUID{}, Flags: []string{"outside_nigeria"},
		}
		return result, LocationLabels{}, CoverageInfo{Checked: false}, nil
	}
	var result geo.Result
	cached := false
	now := s.now()
	if s.store != nil && s.geoStore != nil && place.ProviderPlaceID != "" {
		version, err := s.geoStore.BoundaryVersion(ctx)
		if err != nil {
			return geo.Result{}, LocationLabels{}, CoverageInfo{}, err
		}
		if cachedResult, ok, cacheErr := s.store.GetProviderCache(ctx, provider, place.ProviderPlaceID, version, now); cacheErr == nil && ok {
			result = cachedResult
			cached = true
		}
	}
	if !cached {
		if s.geo == nil {
			return geo.Result{Status: geo.StatusUnresolved, Method: "boundary_unavailable", Confidence: 0.1, ResolvedZoneIDs: []uuid.UUID{}}, LocationLabels{}, CoverageInfo{}, nil
		}
		var err error
		result, err = s.geo.ResolveGeometry(ctx, geo.ResolveInput{
			Latitude: place.Latitude, Longitude: place.Longitude, Hints: hitsFromComponents(place.Components),
		})
		if err != nil {
			return geo.Result{}, LocationLabels{}, CoverageInfo{}, err
		}
		if s.geoStore != nil && place.ProviderPlaceID != "" && s.store != nil {
			if version, versionErr := s.geoStore.BoundaryVersion(ctx); versionErr == nil {
				_ = s.store.PutProviderCache(ctx, provider, place.ProviderPlaceID, version, result, now.Add(providerCacheTTL))
			}
		}
	}
	coverage := CoverageInfo{}
	if applyCoverage {
		var err error
		result, coverage, err = s.classify(ctx, result, mode, side)
		if err != nil {
			return geo.Result{}, LocationLabels{}, CoverageInfo{}, err
		}
	}
	labels := LocationLabels{}
	if s.store != nil {
		labels, _ = s.store.LocationLabels(ctx, result)
	}
	return result, labels, coverage, nil
}

func (s *Service) buildLocationResponse(ctx context.Context, provider, sessionToken, requestID, side, labelSource string,
	place Place, display LabelDisplay, result geo.Result, labels LocationLabels, coverage CoverageInfo,
	customerID *string, sessionHash string) (LocationResponse, error) {
	claims := locationClaims{
		Provider: provider, Side: side, SessionID: sessionToken, Latitude: place.Latitude, Longitude: place.Longitude,
		Label: display.FormattedAddress, LabelName: display.Name, LabelSrc: labelSource,
		Hints: hitsFromComponents(place.Components), Result: result,
		ExpiresAt: s.now().Add(locationTokenTTL),
	}
	token, err := s.signer.signLocation(claims)
	if err != nil {
		return LocationResponse{}, err
	}
	_ = customerID
	_ = sessionHash
	return LocationResponse{
		RequestID: requestID, Provider: provider, SessionToken: sessionToken, LocationToken: token,
		Display: display, ResolvedLocation: resolvedLocation(result, labels),
		RequiresConfirmation: result.Status == geo.StatusAmbiguous && !result.Confirmed,
		Coverage:             coverage, Attribution: geoapifyAttribution, LabelSource: labelSource,
	}, nil
}

// LabelDisplay is the display payload set by a place or reverse fallback.
type LabelDisplay = LocationDisplay

// Details verifies a suggestion token, loads the place and resolves BOL zones.
func (s *Service) Details(ctx context.Context, input DetailsRequest) (LocationResponse, error) {
	if s.store == nil {
		return LocationResponse{}, ErrProviderUnavailable
	}
	suggestionToken := strings.TrimSpace(input.SuggestionID)
	if suggestionToken == "" || strings.TrimSpace(input.SessionToken) == "" {
		return LocationResponse{}, ErrInvalidInput
	}
	record, err := s.store.GetSessionByToken(ctx, strings.TrimSpace(input.SessionToken))
	if err != nil {
		return LocationResponse{}, err
	}
	if requested := strings.ToLower(strings.TrimSpace(input.Provider)); requested != "" && requested != record.Provider {
		return LocationResponse{}, ErrProviderMismatch
	}
	claims, err := s.signer.verifySuggestion(suggestionToken)
	if err != nil {
		return LocationResponse{}, err
	}
	if claims.Provider != record.Provider || claims.SessionID != record.ID {
		return LocationResponse{}, ErrInvalidToken
	}
	provider, err := s.provider(record.Provider)
	if err != nil {
		return LocationResponse{}, err
	}
	requestID := requestIDOrDefault(input.RequestID, "")
	start := s.now()
	var place Place
	cache := decodeSuggestionCache(record.SuggestionCache)
	if entry, ok := cache[claims.PlaceID]; ok && entry.ExpiresAt.After(s.now()) {
		place = entry.Place
	} else {
		guard := s.guards[record.Provider]
		if consumeErr := guard.Consume(ctx); consumeErr != nil {
			s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
				CustomerID: record.CustomerID, Provider: record.Provider, Event: "provider_error", ErrorCode: errCode(consumeErr)})
			return LocationResponse{}, consumeErr
		}
		place, err = provider.Details(ctx, claims.PlaceID, record.Session)
		guard.RecordResult(ctx, err)
		if err != nil {
			eventName := "provider_error"
			if err == ErrProviderTimeout {
				eventName = "provider_timeout"
			}
			s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
				CustomerID: record.CustomerID, Provider: record.Provider, Event: eventName,
				LatencyMS: int(s.now().Sub(start).Milliseconds()), ErrorCode: errCode(err)})
			return LocationResponse{}, err
		}
	}
	mode, side := normalizeModeSide(input.ServiceMode, input.Side)
	// Details sends only suggestion_id, provider and session_token. Coverage is
	// re-checked by search with the real mode and side.
	applyCoverage := strings.TrimSpace(input.ServiceMode) != "" || strings.TrimSpace(input.Side) != ""
	result, labels, coverage, err := s.resolvePlace(ctx, record.Provider, place, mode, side, applyCoverage)
	if err != nil {
		return LocationResponse{}, err
	}
	display := LocationDisplay{FormattedAddress: place.FormattedAddress, Name: place.Name, Latitude: place.Latitude, Longitude: place.Longitude}
	// Details identifies only the suggestion, provider and session. When the
	// browser does not send a side, the location token is side-neutral and the
	// search endpoint binds it to origin or destination.
	tokenSide := side
	if strings.TrimSpace(input.Side) == "" {
		tokenSide = "any"
	}
	response, err := s.buildLocationResponse(ctx, record.Provider, record.Token, requestID, tokenSide, "provider", place, display, result, labels, coverage, input.CustomerID, record.Token)
	if err != nil {
		return LocationResponse{}, err
	}
	if input.CustomerID == nil {
		_ = s.store.InsertGuestLocation(ctx, &requestID, s.store.SessionHash(record.Token), place.Latitude, place.Longitude, s.now().Add(guestLocationTTL))
	}
	eventName := string(result.Status)
	if eventName == "unsupported" || eventName == "unresolved" || eventName == "resolved" || eventName == "ambiguous" {
		var rankSelected *int
		if claims.Rank > 0 {
			rank := claims.Rank
			rankSelected = &rank
		}
		s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
			CustomerID: record.CustomerID, Provider: record.Provider, Event: "suggestion_selected",
			RankSelected: rankSelected, Status: string(result.Status), Method: result.Method,
			LatencyMS: int(s.now().Sub(start).Milliseconds())})
	}
	return response, nil
}

// ReverseRequest resolves a dropped pin. Provider reverse is label-only and
// failure falls back to coordinates plus the BOL zone name.
type ReverseRequest struct {
	Latitude     float64
	Longitude    float64
	Provider     string
	SessionToken string
	ServiceMode  string
	Side         string
	RequestID    string
	CustomerID   *string
}

func (s *Service) Reverse(ctx context.Context, input ReverseRequest) (LocationResponse, error) {
	if input.Latitude < -90 || input.Latitude > 90 || input.Longitude < -180 || input.Longitude > 180 {
		return LocationResponse{}, ErrInvalidInput
	}
	if s.store == nil {
		return LocationResponse{}, ErrProviderUnavailable
	}
	record, err := s.loadOrCreateSession(ctx, input.SessionToken, input.Provider, deref(input.CustomerID))
	if err != nil {
		return LocationResponse{}, err
	}
	provider, err := s.provider(record.Provider)
	if err != nil {
		return LocationResponse{}, err
	}
	requestID := requestIDOrDefault(input.RequestID, "")
	mode, side := normalizeModeSide(input.ServiceMode, input.Side)
	place := Place{
		Provider: record.Provider, FormattedAddress: fmt.Sprintf("%.5f, %.5f", input.Latitude, input.Longitude),
		Latitude: input.Latitude, Longitude: input.Longitude,
	}
	labelSource := "coordinates"
	reverseFallback := false
	start := s.now()
	guard := s.guards[record.Provider]
	if consumeErr := guard.Consume(ctx); consumeErr != nil {
		reverseFallback = true
		s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
			CustomerID: record.CustomerID, Provider: record.Provider, Event: "provider_error", ErrorCode: errCode(consumeErr)})
	} else {
		reversed, reverseErr := provider.Reverse(ctx, input.Latitude, input.Longitude)
		guard.RecordResult(ctx, reverseErr)
		if reverseErr == nil {
			place.FormattedAddress = reversed.FormattedAddress
			place.Name = reversed.Name
			place.ProviderPlaceID = reversed.ProviderPlaceID
			place.Components = reversed.Components
			// The pin coordinates are always the input coordinates.
			place.Latitude = input.Latitude
			place.Longitude = input.Longitude
			labelSource = "provider"
		} else {
			reverseFallback = true
			eventName := "provider_error"
			if reverseErr == ErrProviderTimeout {
				eventName = "provider_timeout"
			}
			s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
				CustomerID: record.CustomerID, Provider: record.Provider, Event: eventName,
				LatencyMS: int(s.now().Sub(start).Milliseconds()), ErrorCode: errCode(reverseErr)})
		}
	}
	// Pin coordinates resolve directly against BOL polygons. Do not let
	// reverse label components change the result.
	noHintPlace := place
	noHintPlace.Components = AddressComponents{}
	noHintPlace.ProviderPlaceID = ""
	result, labels, coverage, err := s.resolvePlace(ctx, record.Provider, noHintPlace, mode, side, true)
	if err != nil {
		return LocationResponse{}, err
	}
	var display LocationDisplay
	if labelSource == "provider" {
		display = LocationDisplay{FormattedAddress: place.FormattedAddress, Name: place.Name, Latitude: input.Latitude, Longitude: input.Longitude, LabelSource: "provider"}
	} else {
		zoneName := joinNonEmpty(labels.NeighbourhoodName, labels.LgaName, labels.StateName)
		fallback := fmt.Sprintf("%.5f, %.5f", input.Latitude, input.Longitude)
		if zoneName != "" {
			fallback += " · " + zoneName
		}
		display = LocationDisplay{FormattedAddress: fallback, Name: zoneName, Latitude: input.Latitude, Longitude: input.Longitude, LabelSource: "coordinates"}
	}
	response, err := s.buildLocationResponse(ctx, record.Provider, record.Token, requestID, side, labelSource, place, display, result, labels, coverage, input.CustomerID, record.Token)
	if err != nil {
		return LocationResponse{}, err
	}
	response.ReverseFallback = reverseFallback
	if input.CustomerID == nil {
		_ = s.store.InsertGuestLocation(ctx, &requestID, s.store.SessionHash(record.Token), input.Latitude, input.Longitude, s.now().Add(guestLocationTTL))
	}
	s.logEvent(ctx, Event{RequestID: &requestID, SessionHash: s.store.SessionHash(record.Token),
		CustomerID: record.CustomerID, Provider: record.Provider, Event: "pin_drop",
		Status: string(result.Status), Method: result.Method, LatencyMS: int(s.now().Sub(start).Milliseconds())})
	return response, nil
}

// ConfirmRequest confirms one candidate from an ambiguous location token.
type ConfirmRequest struct {
	LocationToken string
	CandidateID   string
	ServiceMode   string
	Side          string
	RequestID     string
	CustomerID    *string
}

func (s *Service) Confirm(ctx context.Context, input ConfirmRequest) (LocationResponse, error) {
	claims, err := s.signer.verifyLocation(strings.TrimSpace(input.LocationToken))
	if err != nil {
		return LocationResponse{}, err
	}
	if claims.Result.Status != geo.StatusAmbiguous {
		return LocationResponse{}, ErrLocationNotReady
	}
	candidateID, err := uuid.Parse(strings.TrimSpace(input.CandidateID))
	if err != nil {
		return LocationResponse{}, ErrInvalidCandidate
	}
	var candidate *geo.Candidate
	for i := range claims.Result.Candidates {
		if claims.Result.Candidates[i].ZoneID == candidateID {
			candidate = &claims.Result.Candidates[i]
			break
		}
	}
	if candidate == nil {
		return LocationResponse{}, ErrInvalidCandidate
	}
	result := claims.Result
	result.Confirmed = true
	if candidate.Kind == "lga" {
		details, detailErr := s.store.ZoneDetails(ctx, candidate.ZoneID)
		if detailErr != nil {
			return LocationResponse{}, detailErr
		}
		id := candidate.ZoneID
		result.LgaID = &id
		result.NeighbourhoodZoneID = nil
		result.ResolvedZoneIDs = []uuid.UUID{candidate.ZoneID}
		result.StateID = details.StateID
	} else if candidate.Kind == "neighbourhood" {
		details, detailErr := s.store.ZoneDetails(ctx, candidate.ZoneID)
		if detailErr != nil {
			return LocationResponse{}, detailErr
		}
		id := candidate.ZoneID
		result.NeighbourhoodZoneID = &id
		result.ResolvedZoneIDs = []uuid.UUID{candidate.ZoneID}
		if details.ParentID != nil {
			result.LgaID = details.ParentID
			result.ResolvedZoneIDs = append(result.ResolvedZoneIDs, *details.ParentID)
		}
		result.StateID = details.StateID
	}
	labels, _ := s.store.LocationLabels(ctx, result)
	side := claims.Side
	if strings.TrimSpace(input.Side) != "" {
		side = sameSide(input.Side)
	} else if side != "any" {
		side = sameSide(side)
	}
	provider := claims.Provider
	if provider == "" {
		provider = ProviderGeoapify
	}
	display := LocationDisplay{FormattedAddress: claims.Label, Name: claims.LabelName, Latitude: claims.Latitude, Longitude: claims.Longitude, LabelSource: claims.LabelSrc}
	place := Place{Provider: provider, Latitude: claims.Latitude, Longitude: claims.Longitude, FormattedAddress: claims.Label}
	// Confirm does not carry a provider call; coverage is checked again by the
	// search endpoint with the actual mode and side.
	requestID := requestIDOrDefault(input.RequestID, "")
	return s.buildLocationResponse(ctx, provider, claims.SessionID, requestID, side, claims.LabelSrc, place, display, result, labels, CoverageInfo{Checked: false}, input.CustomerID, "")
}

func sameSide(side string) string {
	if strings.ToLower(strings.TrimSpace(side)) == "destination" {
		return "destination"
	}
	return "origin"
}

// SearchLocation is the verified location for one side of an address search.
type SearchLocation struct {
	Provider string
	Side     string
	Result   geo.Result
	Labels   LocationLabels
	Display  LocationDisplay
}

// ResolveSearchToken validates a signed location token, re-checks current
// coverage and returns the BOL zones for the search.
func (s *Service) ResolveSearchToken(ctx context.Context, token, side, mode string) (SearchLocation, error) {
	claims, err := s.signer.verifyLocation(strings.TrimSpace(token))
	if err != nil {
		return SearchLocation{}, err
	}
	side = sameSide(side)
	if claims.Side != "any" && claims.Side != side {
		return SearchLocation{}, ErrLocationSide
	}
	mode, side = normalizeModeSide(mode, side)
	location := SearchLocation{
		Provider: claims.Provider, Side: side,
		Display: LocationDisplay{FormattedAddress: claims.Label, Name: claims.LabelName, Latitude: claims.Latitude, Longitude: claims.Longitude, LabelSource: claims.LabelSrc},
	}
	var result geo.Result
	if claims.Result.Status == geo.StatusAmbiguous && claims.Result.Confirmed {
		result = claims.Result
		zone := result.PrimaryZoneID()
		if zone == nil {
			return location, ErrLocationNotReady
		}
		covered := false
		if s.geoStore != nil {
			value, coverErr := s.geoStore.ZoneCovered(ctx, *zone, mode, side)
			if coverErr != nil {
				return SearchLocation{}, coverErr
			}
			covered = value
		}
		result = geo.ClassifyCoverage(result, covered)
	} else if claims.Result.Status == geo.StatusResolved {
		if s.geo == nil {
			return SearchLocation{}, ErrProviderUnavailable
		}
		fresh, resolveErr := s.geo.Resolve(ctx, geo.ResolveInput{
			Latitude: claims.Latitude, Longitude: claims.Longitude, ServiceMode: mode, Side: side,
		})
		if resolveErr != nil {
			return SearchLocation{}, resolveErr
		}
		result = fresh
	} else if claims.Result.Status == geo.StatusUnsupported {
		location.Result = claims.Result
		labels, _ := s.store.LocationLabels(ctx, claims.Result)
		location.Labels = labels
		return location, nil
	} else {
		return SearchLocation{}, ErrLocationNotReady
	}
	if result.Status == geo.StatusAmbiguous && !result.Confirmed {
		return location, ErrLocationNotReady
	}
	if result.Status == geo.StatusUnresolved {
		return location, ErrLocationNotReady
	}
	labels := LocationLabels{}
	if s.store != nil {
		labels, _ = s.store.LocationLabels(ctx, result)
	}
	location.Result = result
	location.Labels = labels
	return location, nil
}

func SearchEligible(result geo.Result) bool {
	return result.Status == geo.StatusResolved || (result.Status == geo.StatusAmbiguous && result.Confirmed)
}

// Health runs a guarded provider health check and records it.
func (s *Service) Health(ctx context.Context, providerName string) (Health, error) {
	name := strings.ToLower(strings.TrimSpace(providerName))
	if name == "" {
		name = s.active
	}
	provider, err := s.provider(name)
	if err != nil {
		return Health{Status: "degraded", Reason: err.Error(), CheckedAt: s.now().UTC()}, err
	}
	guard := s.guards[name]
	if err := guard.Consume(ctx); err != nil {
		health := Health{Status: "degraded", Reason: err.Error(), CheckedAt: s.now().UTC()}
		if s.store != nil {
			_ = s.store.RecordHealth(ctx, name, health.Status, health.Reason, health.LatencyMS)
		}
		return health, err
	}
	health := provider.Health(ctx)
	if health.CheckedAt.IsZero() {
		health.CheckedAt = s.now().UTC()
	}
	if s.store != nil {
		_ = s.store.RecordHealth(ctx, name, health.Status, health.Reason, health.LatencyMS)
	}
	return health, nil
}

func requestIDOrDefault(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	if fallback != "" {
		return fallback
	}
	return uuid.NewString()
}

func errCode(err error) string {
	switch err {
	case ErrProviderTimeout:
		return "provider_timeout"
	case ErrRateLimited:
		return "provider_rate_limited"
	case ErrCapReached:
		return "provider_cap_reached"
	case ErrNoSuggestions:
		return "no_suggestions"
	case ErrProviderDisabled:
		return "provider_disabled"
	case ErrProviderUnavailable:
		return "provider_unavailable"
	case ErrProviderMismatch:
		return "provider_mismatch"
	case ErrInvalidSession:
		return "invalid_session"
	case ErrInvalidToken:
		return "invalid_token"
	case ErrInvalidCandidate:
		return "invalid_candidate"
	default:
		return "provider_error"
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func joinNonEmpty(values ...string) string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, ", ")
}

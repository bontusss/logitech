package geo

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
)

// BoundarySource loads BOL boundary data and its current version.
type BoundarySource interface {
	BoundaryVersion(ctx context.Context) (int64, error)
	LoadBoundaries(ctx context.Context) (BoundaryData, error)
}

// ResolutionCache stores BOL-only resolution results keyed by rounded
// coordinates. A row from an older boundary version is a miss.
type ResolutionCache interface {
	GetCachedResolution(ctx context.Context, key string, version int64, now time.Time) (Result, bool, error)
	PutCachedResolution(ctx context.Context, key string, version int64, result Result, expiresAt time.Time) error
}

// CoverageChecker answers whether an active listed provider route covers a
// zone on one side of a shipment. It mirrors the existing lane query rules.
type CoverageChecker interface {
	ZoneCovered(ctx context.Context, zoneID uuid.UUID, serviceMode, side string) (bool, error)
}

// Service resolves locations with an in-memory boundary index and a 30-day
// cache. Provider coverage is checked fresh on every call so a new route does
// not wait for the geometry cache to expire.
type Service struct {
	source   BoundarySource
	cache    ResolutionCache
	coverage CoverageChecker
	now      func() time.Time

	mu            sync.Mutex
	resolver      *Resolver
	loadedVersion int64
	loaded        bool
}

// NewService creates a resolver service. cache and coverage may be nil.
func NewService(source BoundarySource, cache ResolutionCache, coverage CoverageChecker) *Service {
	return &Service{source: source, cache: cache, coverage: coverage, now: time.Now}
}

// Resolve returns a BOL-only normalized location for the coordinates, with
// fresh provider coverage classified for the requested side and mode.
func (s *Service) Resolve(ctx context.Context, input ResolveInput) (Result, error) {
	result, err := s.ResolveGeometry(ctx, input)
	if err != nil {
		return Result{}, err
	}
	return s.classify(ctx, input, result)
}

// ResolveGeometry returns the BOL geometry/hint result without provider
// coverage. Provider-keyed caches use this shape so route changes never
// invalidate geometry cache rows.
func (s *Service) ResolveGeometry(ctx context.Context, input ResolveInput) (Result, error) {
	now := s.now()
	version, err := s.source.BoundaryVersion(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("geo: load boundary version: %w", err)
	}
	resolver, err := s.resolverFor(ctx, version)
	if err != nil {
		return Result{}, err
	}

	key := CoordCacheKey(input.Latitude, input.Longitude)
	validCoords := !math.IsNaN(input.Latitude) && !math.IsNaN(input.Longitude) &&
		!math.IsInf(input.Latitude, 0) && !math.IsInf(input.Longitude, 0) &&
		input.Latitude >= -90 && input.Latitude <= 90 && input.Longitude >= -180 && input.Longitude <= 180

	var base Result
	cacheHit := false
	if s.cache != nil && validCoords {
		cached, ok, cacheErr := s.cache.GetCachedResolution(ctx, key, version, now)
		if cacheErr != nil {
			return Result{}, fmt.Errorf("geo: read resolution cache: %w", cacheErr)
		}
		if ok {
			base = cached
			cacheHit = true
		}
	}

	if !cacheHit {
		// Cache only the hint-free geometry result. Geocoder hints are applied
		// after the cache so one request's hint cannot affect another.
		base = resolver.ResolveGeometry(input.Latitude, input.Longitude)
		if s.cache != nil && validCoords {
			if putErr := s.cache.PutCachedResolution(ctx, key, version, base, now.Add(CacheTTL)); putErr != nil {
				return Result{}, fmt.Errorf("geo: write resolution cache: %w", putErr)
			}
		}
	}

	return resolver.ApplyHints(base, input.Hints), nil
}

func (s *Service) resolverFor(ctx context.Context, version int64) (*Resolver, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loaded && s.loadedVersion == version && s.resolver != nil {
		return s.resolver, nil
	}
	data, err := s.source.LoadBoundaries(ctx)
	if err != nil {
		return nil, fmt.Errorf("geo: load boundaries: %w", err)
	}
	s.resolver = NewResolver(data)
	s.loadedVersion = version
	s.loaded = true
	return s.resolver, nil
}

func (s *Service) classify(ctx context.Context, input ResolveInput, result Result) (Result, error) {
	if result.Status != StatusResolved || s.coverage == nil {
		return result, nil
	}
	zoneID := result.PrimaryZoneID()
	if zoneID == nil {
		return result, nil
	}
	mode := input.ServiceMode
	if mode != "pickup" && mode != "dropoff" {
		mode = "any"
	}
	side := input.Side
	if side == "" {
		side = "origin"
	}
	covered, err := s.coverage.ZoneCovered(ctx, *zoneID, mode, side)
	if err != nil {
		return Result{}, fmt.Errorf("geo: check provider coverage: %w", err)
	}
	return ClassifyCoverage(result, covered), nil
}

// CoordCacheKey rounds coordinates to 4 decimal places (about 11 m) and
// returns the cache key. The boundary version is checked separately.
func CoordCacheKey(lat, lng float64) string {
	return "coord:" + roundCoord(lat) + ":" + roundCoord(lng)
}

func roundCoord(value float64) string {
	rounded := math.Round(value*10000) / 10000
	if rounded == 0 {
		rounded = 0 // avoid "-0.0000"
	}
	return strconv.FormatFloat(rounded, 'f', 4, 64)
}

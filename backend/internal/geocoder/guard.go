package geocoder

import (
	"context"
	"sync"
	"time"
)

// Guard enforces the provider-wide request rate and daily credit/request cap.
// The daily counter is a local lower bound, persisted in provider_usage_daily.
type Guard struct {
	provider string
	dailyCap int
	rps      int
	store    *Store
	now      func() time.Time

	mu        sync.Mutex
	day       time.Time
	requests  int
	errors    int
	timeouts  int
	capHits   int
	tokens    float64
	lastRefil time.Time
}

func NewGuard(provider string, dailyCap, rps int, store *Store, now func() time.Time) *Guard {
	if now == nil {
		now = time.Now
	}
	if rps <= 0 {
		rps = 5
	}
	return &Guard{provider: provider, dailyCap: dailyCap, rps: rps, store: store, now: now,
		tokens: float64(rps), lastRefil: now()}
}

func (g *Guard) startOfDay(now time.Time) time.Time {
	utc := now.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

// Consume takes one request from the rate bucket and the daily cap. A cap hit
// or rate limit returns an error so the fallback chain can run.
func (g *Guard) Consume(ctx context.Context) error {
	now := g.now()
	g.mu.Lock()
	day := g.startOfDay(now)
	if !day.Equal(g.day) {
		g.day = day
		g.requests = 0
		g.errors = 0
		g.timeouts = 0
		g.capHits = 0
		// The local counter resets at UTC midnight. Geoapify's exact reset hour
		// is not public; auto-switch revert still needs a health probe.
		g.tokens = float64(g.rps)
		g.lastRefil = now
	}
	if g.dailyCap > 0 && g.requests >= g.dailyCap {
		g.capHits++
		g.mu.Unlock()
		g.persist(ctx, "cap_hit")
		return ErrCapReached
	}
	elapsed := now.Sub(g.lastRefil).Seconds()
	if elapsed > 0 {
		g.tokens += elapsed * float64(g.rps)
		if max := float64(g.rps); g.tokens > max {
			g.tokens = max
		}
		g.lastRefil = now
	}
	if g.tokens < 1 {
		g.mu.Unlock()
		return ErrRateLimited
	}
	g.tokens--
	g.requests++
	g.mu.Unlock()
	g.persist(ctx, "requests")
	return nil
}

// RecordResult increments error/timeout counters after a provider call.
func (g *Guard) RecordResult(ctx context.Context, err error) {
	if err == nil {
		return
	}
	g.mu.Lock()
	g.errors++
	field := "errors"
	if err == ErrProviderTimeout {
		g.timeouts++
		field = "timeouts"
	}
	g.mu.Unlock()
	if field == "timeouts" {
		g.persist(ctx, "timeouts")
	}
	g.persist(ctx, "errors")
}

func (g *Guard) persist(ctx context.Context, field string) {
	if g.store == nil {
		return
	}
	_ = g.store.IncrementUsage(ctx, g.provider, g.startOfDay(g.now()), field)
}

// Usage returns in-memory counters since the current UTC day started.
func (g *Guard) Usage() (requests, errors, timeouts, capHits int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.requests, g.errors, g.timeouts, g.capHits
}

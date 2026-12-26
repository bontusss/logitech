-- Phase 2 of address-first marketplace search: address sessions, provider
-- usage counters, health checks and provider-keyed resolution cache columns.

CREATE TABLE address_search_sessions (
  id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  handle_hash            text NOT NULL UNIQUE,
  provider               text NOT NULL CHECK (provider IN ('geoapify', 'google')),
  provider_session_token text NOT NULL DEFAULT '',
  customer_id            uuid REFERENCES users (id) ON DELETE SET NULL,
  degraded               boolean NOT NULL DEFAULT false,
  suggestion_cache       jsonb NOT NULL DEFAULT '{}'::jsonb,
  expires_at             timestamptz NOT NULL,
  created_at             timestamptz NOT NULL DEFAULT now(),
  last_used_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX address_search_sessions_expires_idx
  ON address_search_sessions (expires_at);
CREATE INDEX address_search_sessions_customer_idx
  ON address_search_sessions (customer_id);

CREATE TABLE provider_usage_daily (
  provider   text NOT NULL CHECK (provider IN ('geoapify', 'google')),
  day        date NOT NULL,
  requests   integer NOT NULL DEFAULT 0,
  errors     integer NOT NULL DEFAULT 0,
  timeouts   integer NOT NULL DEFAULT 0,
  cap_hit    integer NOT NULL DEFAULT 0,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (provider, day)
);

CREATE TABLE provider_health_checks (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  provider   text NOT NULL CHECK (provider IN ('geoapify', 'google')),
  checked_at timestamptz NOT NULL DEFAULT now(),
  status     text NOT NULL CHECK (status IN ('ok', 'degraded')),
  reason     text NOT NULL DEFAULT '',
  latency_ms integer NOT NULL DEFAULT 0
);

CREATE INDEX provider_health_checks_provider_idx
  ON provider_health_checks (provider, checked_at DESC);

-- Provider-keyed cache entries hold BOL resolution data only. The coordinate
-- cache continues to use cache_key without a provider. A provider row must
-- carry both provider and provider_place_id, and a pair is unique.
ALTER TABLE location_resolution_cache
  ADD COLUMN provider text CHECK (provider IN ('geoapify', 'google')),
  ADD COLUMN provider_place_id text;

CREATE UNIQUE INDEX location_resolution_cache_provider_place_idx
  ON location_resolution_cache (provider, provider_place_id)
  WHERE provider IS NOT NULL AND provider_place_id IS NOT NULL;

CREATE INDEX location_resolution_cache_provider_idx
  ON location_resolution_cache (provider, expires_at);

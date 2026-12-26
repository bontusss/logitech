-- Phase 2 address search events, temporary guest location records, search log
-- columns and additive location snapshots on quotes and deliveries.

CREATE TABLE address_search_events (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id       uuid,
  session_hash     text NOT NULL DEFAULT '',
  customer_id      uuid REFERENCES users (id) ON DELETE SET NULL,
  provider         text NOT NULL DEFAULT '',
  event            text NOT NULL CHECK (event IN (
    'autocomplete', 'suggestion_selected', 'resolved', 'ambiguous', 'unsupported',
    'unresolved', 'pin_drop', 'manual_fallback', 'provider_error', 'provider_timeout',
    'search_completed'
  )),
  rank_selected    integer,
  suggestion_count integer NOT NULL DEFAULT 0,
  status           text NOT NULL DEFAULT '',
  method           text NOT NULL DEFAULT '',
  latency_ms       integer NOT NULL DEFAULT 0,
  error_code       text NOT NULL DEFAULT '',
  fallback_step    text NOT NULL DEFAULT '',
  result_count     integer NOT NULL DEFAULT 0,
  created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX address_search_events_request_idx ON address_search_events (request_id);
CREATE INDEX address_search_events_provider_created_idx
  ON address_search_events (provider, created_at DESC);
CREATE INDEX address_search_events_session_idx
  ON address_search_events (session_hash, created_at DESC);

-- Temporary exact coordinates for guest searches. The retention job in Phase 3
-- deletes or rounds these at 90 days. No raw address text is stored here.
CREATE TABLE address_search_guest_locations (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id   uuid,
  session_hash text NOT NULL DEFAULT '',
  latitude     double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
  longitude    double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
  expires_at   timestamptz NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX address_search_guest_locations_expires_idx
  ON address_search_guest_locations (expires_at);
CREATE INDEX address_search_guest_locations_request_idx
  ON address_search_guest_locations (request_id);

ALTER TABLE marketplace_search_logs
  ADD COLUMN request_id uuid,
  ADD COLUMN search_path text NOT NULL DEFAULT 'manual'
    CHECK (search_path IN ('manual', 'address')),
  ADD COLUMN origin_geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  ADD COLUMN destination_geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  ADD COLUMN location_provider text NOT NULL DEFAULT '',
  ADD COLUMN fallback_used boolean NOT NULL DEFAULT false;

CREATE INDEX marketplace_search_logs_request_idx ON marketplace_search_logs (request_id);

ALTER TABLE marketplace_quotes
  ADD COLUMN location_snapshot jsonb NOT NULL DEFAULT '{"mode":"manual","legacy":true}'::jsonb;

ALTER TABLE deliveries
  ADD COLUMN location_snapshot jsonb NOT NULL DEFAULT '{"mode":"manual","legacy":true}'::jsonb;

-- Address-first search becomes the only marketplace search.
-- Remove the rollout flag column, map branches to zones and store search
-- options temporarily until a customer selects one.

ALTER TABLE platform_settings
  DROP COLUMN IF EXISTS address_search_rollout_percent;

ALTER TABLE branches
  ADD COLUMN IF NOT EXISTS geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS branches_geo_zone_idx ON branches (geo_zone_id);

-- Existing branches get the LGA zone that matches their city and state.
UPDATE branches b
SET geo_zone_id = g.id
FROM geo_zones g
WHERE b.geo_zone_id IS NULL
  AND b.deleted_at IS NULL
  AND g.parent_id IS NULL
  AND g.status = 'active'
  AND lower(g.state) = lower(b.state)
  AND lower(g.lga) = lower(b.city);

CREATE TABLE marketplace_search_options (
  option_reference     text PRIMARY KEY,
  search_id            uuid NOT NULL REFERENCES marketplace_search_logs (id) ON DELETE CASCADE,
  company_id           uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  route_id             uuid REFERENCES pricing_zone_rates (id) ON DELETE SET NULL,
  handover_method      text NOT NULL CHECK (handover_method IN ('rider_pickup', 'hub_dropoff')),
  service_level        text NOT NULL CHECK (service_level IN ('standard', 'same_day', 'instant')),
  facility_id          uuid REFERENCES branches (id) ON DELETE SET NULL,
  total_price_minor    bigint NOT NULL CHECK (total_price_minor >= 0),
  quote_snapshot       jsonb NOT NULL,
  package_snapshot     jsonb NOT NULL,
  location_snapshot    jsonb NOT NULL DEFAULT '{}'::jsonb,
  expires_at           timestamptz NOT NULL,
  created_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX marketplace_search_options_search_idx ON marketplace_search_options (search_id);
CREATE INDEX marketplace_search_options_expiry_idx ON marketplace_search_options (expires_at);
CREATE INDEX marketplace_search_options_company_idx ON marketplace_search_options (company_id, created_at DESC);

-- Save a provider's quoted price as a confirmed-price route, and track how
-- quickly providers answer quote requests.

ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS origin_geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS destination_geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS saved_route_id uuid REFERENCES pricing_zone_rates (id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS deliveries_provider_response_idx
  ON deliveries (company_id, created_at)
  WHERE quote_proposed_at IS NOT NULL OR accepted_at IS NOT NULL OR declined_at IS NOT NULL;

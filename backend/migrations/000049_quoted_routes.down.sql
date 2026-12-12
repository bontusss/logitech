DROP INDEX IF EXISTS deliveries_provider_response_idx;

ALTER TABLE deliveries
  DROP COLUMN IF EXISTS saved_route_id,
  DROP COLUMN IF EXISTS destination_geo_zone_id,
  DROP COLUMN IF EXISTS origin_geo_zone_id;

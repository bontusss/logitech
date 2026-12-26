ALTER TABLE deliveries DROP COLUMN IF EXISTS location_snapshot;
ALTER TABLE marketplace_quotes DROP COLUMN IF EXISTS location_snapshot;
DROP INDEX IF EXISTS marketplace_search_logs_request_idx;
ALTER TABLE marketplace_search_logs
  DROP COLUMN IF EXISTS fallback_used,
  DROP COLUMN IF EXISTS location_provider,
  DROP COLUMN IF EXISTS destination_geo_zone_id,
  DROP COLUMN IF EXISTS origin_geo_zone_id,
  DROP COLUMN IF EXISTS search_path,
  DROP COLUMN IF EXISTS request_id;
DROP TABLE IF EXISTS address_search_guest_locations;
DROP TABLE IF EXISTS address_search_events;

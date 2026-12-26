DROP INDEX IF EXISTS location_resolution_cache_provider_idx;
DROP INDEX IF EXISTS location_resolution_cache_provider_place_idx;
ALTER TABLE location_resolution_cache
  DROP COLUMN IF EXISTS provider_place_id,
  DROP COLUMN IF EXISTS provider;
DROP TABLE IF EXISTS provider_health_checks;
DROP TABLE IF EXISTS provider_usage_daily;
DROP TABLE IF EXISTS address_search_sessions;

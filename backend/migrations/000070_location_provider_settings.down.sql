ALTER TABLE platform_settings
  DROP COLUMN IF EXISTS address_search_rollout_percent;
DROP TABLE IF EXISTS location_provider_settings;

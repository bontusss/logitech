DROP TABLE IF EXISTS marketplace_search_options;

ALTER TABLE branches DROP COLUMN IF EXISTS geo_zone_id;

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS address_search_rollout_percent smallint NOT NULL DEFAULT 0
    CHECK (address_search_rollout_percent BETWEEN 0 AND 100);

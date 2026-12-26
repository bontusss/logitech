-- Phase 3 location provider setting, rollout control and fallback switch.
CREATE TABLE location_provider_settings (
  id                 boolean PRIMARY KEY DEFAULT true CHECK (id),
  active_provider    text NOT NULL DEFAULT 'geoapify'
                       CHECK (active_provider IN ('geoapify', 'google')),
  fallback_provider  text NULL
                       CHECK (fallback_provider IN ('geoapify', 'google')),
  auto_switch_on_cap boolean NOT NULL DEFAULT false,
  updated_at         timestamptz NOT NULL DEFAULT now(),
  updated_by         uuid REFERENCES users (id) ON DELETE SET NULL,
  CHECK (fallback_provider IS NULL OR fallback_provider <> active_provider)
);

INSERT INTO location_provider_settings (id, active_provider, fallback_provider, auto_switch_on_cap)
VALUES (true, 'geoapify', NULL, false)
ON CONFLICT (id) DO NOTHING;

ALTER TABLE platform_settings
  ADD COLUMN address_search_rollout_percent smallint NOT NULL DEFAULT 0
    CHECK (address_search_rollout_percent BETWEEN 0 AND 100);

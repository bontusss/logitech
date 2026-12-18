-- Optional pricing controls on directional routes. Every field defaults to an
-- off/blank value so existing routes keep the same price and behaviour.

ALTER TABLE pricing_zone_rates
  ADD COLUMN IF NOT EXISTS pickup_fee_minor bigint NOT NULL DEFAULT 0
    CHECK (pickup_fee_minor >= 0),
  ADD COLUMN IF NOT EXISTS hub_dropoff_discount_minor bigint NOT NULL DEFAULT 0
    CHECK (hub_dropoff_discount_minor >= 0),
  ADD COLUMN IF NOT EXISTS size_tiers jsonb NOT NULL DEFAULT '[]'::jsonb,
  ADD COLUMN IF NOT EXISTS volumetric_weight_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS distance_km numeric(10,2)
    CHECK (distance_km IS NULL OR distance_km >= 0),
  ADD COLUMN IF NOT EXISTS pickup_window_unit text NOT NULL DEFAULT 'hours'
    CHECK (pickup_window_unit IN ('hours', 'days', 'business_days')),
  ADD COLUMN IF NOT EXISTS delivery_window_unit text NOT NULL DEFAULT 'hours'
    CHECK (delivery_window_unit IN ('hours', 'days', 'business_days')),
  ADD COLUMN IF NOT EXISTS cod_fee_type text NOT NULL DEFAULT 'flat'
    CHECK (cod_fee_type IN ('flat', 'percent')),
  ADD COLUMN IF NOT EXISTS cod_fee_minor bigint NOT NULL DEFAULT 0
    CHECK (cod_fee_minor >= 0),
  ADD COLUMN IF NOT EXISTS cod_fee_percent numeric(6,2) NOT NULL DEFAULT 0
    CHECK (cod_fee_percent >= 0 AND cod_fee_percent <= 100),
  ADD COLUMN IF NOT EXISTS return_fee_minor bigint NOT NULL DEFAULT 0
    CHECK (return_fee_minor >= 0),
  ADD COLUMN IF NOT EXISTS effective_from timestamptz;

ALTER TABLE route_service_options
  ADD COLUMN IF NOT EXISTS surcharge_type text NOT NULL DEFAULT 'flat'
    CHECK (surcharge_type IN ('flat', 'percent')),
  ADD COLUMN IF NOT EXISTS surcharge_value numeric(14,2) NOT NULL DEFAULT 0;

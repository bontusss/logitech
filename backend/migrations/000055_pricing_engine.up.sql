-- Pricing engine settings and immutable booking price snapshots.

ALTER TABLE pricing_zone_rates
  ADD COLUMN IF NOT EXISTS insurance_rate_percent numeric(6,3) NOT NULL DEFAULT 0
    CHECK (insurance_rate_percent >= 0 AND insurance_rate_percent <= 100),
  ADD COLUMN IF NOT EXISTS failed_delivery_fee_minor bigint NOT NULL DEFAULT 0
    CHECK (failed_delivery_fee_minor >= 0),
  ADD COLUMN IF NOT EXISTS price_rounding_minor bigint NOT NULL DEFAULT 1000
    CHECK (price_rounding_minor >= 0),
  ADD COLUMN IF NOT EXISTS size_tier_overflow text NOT NULL DEFAULT 'reject'
    CHECK (size_tier_overflow IN ('reject', 'bump')),
  ADD COLUMN IF NOT EXISTS after_cutoff_action text NOT NULL DEFAULT 'reject'
    CHECK (after_cutoff_action IN ('reject', 'next_day'));

ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS price_breakdown jsonb NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN IF NOT EXISTS price_version_used text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS failed_delivery_fee_minor bigint NOT NULL DEFAULT 0
    CHECK (failed_delivery_fee_minor >= 0);

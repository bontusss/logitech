ALTER TABLE deliveries
  DROP COLUMN IF EXISTS price_breakdown,
  DROP COLUMN IF EXISTS price_version_used,
  DROP COLUMN IF EXISTS failed_delivery_fee_minor;

ALTER TABLE pricing_zone_rates
  DROP COLUMN IF EXISTS insurance_rate_percent,
  DROP COLUMN IF EXISTS failed_delivery_fee_minor,
  DROP COLUMN IF EXISTS price_rounding_minor,
  DROP COLUMN IF EXISTS size_tier_overflow,
  DROP COLUMN IF EXISTS after_cutoff_action;

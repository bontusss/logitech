ALTER TABLE route_service_options
  DROP COLUMN IF EXISTS surcharge_value,
  DROP COLUMN IF EXISTS surcharge_type;

ALTER TABLE pricing_zone_rates
  DROP COLUMN IF EXISTS effective_from,
  DROP COLUMN IF EXISTS return_fee_minor,
  DROP COLUMN IF EXISTS cod_fee_percent,
  DROP COLUMN IF EXISTS cod_fee_minor,
  DROP COLUMN IF EXISTS cod_fee_type,
  DROP COLUMN IF EXISTS delivery_window_unit,
  DROP COLUMN IF EXISTS pickup_window_unit,
  DROP COLUMN IF EXISTS distance_km,
  DROP COLUMN IF EXISTS volumetric_weight_enabled,
  DROP COLUMN IF EXISTS size_tiers,
  DROP COLUMN IF EXISTS hub_dropoff_discount_minor,
  DROP COLUMN IF EXISTS pickup_fee_minor;

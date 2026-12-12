ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_service_mode_check;
ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_delivery_speed_check;
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_delivery_speed_check
    CHECK (delivery_speed IN ('standard', 'express', 'same_day'));

ALTER TABLE deliveries
  DROP COLUMN IF EXISTS dropoff_branch_address,
  DROP COLUMN IF EXISTS dropoff_branch_id,
  DROP COLUMN IF EXISTS pickup_instructions,
  DROP COLUMN IF EXISTS service_mode,
  DROP COLUMN IF EXISTS service_cutoff_time,
  DROP COLUMN IF EXISTS service_delivery_hours,
  DROP COLUMN IF EXISTS service_speed,
  DROP COLUMN IF EXISTS service_option_id;

DROP TABLE IF EXISTS route_service_options;

ALTER TABLE pricing_zone_rates
  DROP COLUMN IF EXISTS capacity_per_day,
  DROP COLUMN IF EXISTS restricted_items,
  DROP COLUMN IF EXISTS max_width_cm,
  DROP COLUMN IF EXISTS max_length_cm,
  DROP COLUMN IF EXISTS max_height_cm,
  DROP COLUMN IF EXISTS max_weight_kg;

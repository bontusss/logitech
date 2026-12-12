-- Route service options: a provider sets up a route once, then attaches the
-- speeds, prices, delivery windows and booking cutoffs offered on it.

ALTER TABLE pricing_zone_rates
  ADD COLUMN IF NOT EXISTS max_weight_kg numeric(10,2),
  ADD COLUMN IF NOT EXISTS max_length_cm numeric(10,2),
  ADD COLUMN IF NOT EXISTS max_width_cm numeric(10,2),
  ADD COLUMN IF NOT EXISTS max_height_cm numeric(10,2),
  ADD COLUMN IF NOT EXISTS restricted_items text[] NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS capacity_per_day integer NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS route_service_options (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id     uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  route_id       uuid NOT NULL REFERENCES pricing_zone_rates (id) ON DELETE CASCADE,
  speed          text NOT NULL CHECK (speed IN ('instant', 'same_day', 'standard')),
  price_minor    bigint NOT NULL CHECK (price_minor >= 0),
  delivery_hours numeric(6,2),
  cutoff_time    text,
  status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (route_id, speed)
);

CREATE INDEX IF NOT EXISTS route_service_options_company_idx
  ON route_service_options (company_id, status);
CREATE INDEX IF NOT EXISTS route_service_options_route_idx
  ON route_service_options (route_id);

CREATE TRIGGER route_service_options_set_updated_at
BEFORE UPDATE ON route_service_options
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS service_option_id uuid REFERENCES route_service_options (id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS service_speed text,
  ADD COLUMN IF NOT EXISTS service_delivery_hours numeric(6,2),
  ADD COLUMN IF NOT EXISTS service_cutoff_time text,
  ADD COLUMN IF NOT EXISTS service_mode text,
  ADD COLUMN IF NOT EXISTS pickup_instructions text,
  ADD COLUMN IF NOT EXISTS dropoff_branch_id uuid REFERENCES branches (id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS dropoff_branch_address text;

ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_delivery_speed_check;
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_delivery_speed_check
    CHECK (delivery_speed IN ('instant', 'standard', 'express', 'same_day'));

ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_service_mode_check
    CHECK (service_mode IS NULL OR service_mode IN ('pickup', 'dropoff'));

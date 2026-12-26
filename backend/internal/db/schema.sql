CREATE EXTENSION IF NOT EXISTS citext;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE users (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email             citext NOT NULL,
  password_hash     text NOT NULL,
  full_name         text NOT NULL,
  phone             text,
  account_type      text NOT NULL DEFAULT 'customer'
                    CHECK (account_type IN ('platform', 'company', 'customer')),
  platform_role     text
                    CHECK (platform_role IN ('super_admin', 'admin', 'support')),
  email_verified_at timestamptz,
  status            text NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active', 'suspended')),
  last_login_at     timestamptz,
  totp_secret       text,
  totp_enabled_at   timestamptz,
  two_factor_prompt_dismissed_at timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  deleted_at        timestamptz,
  CHECK (platform_role IS NULL OR account_type = 'platform')
);

CREATE UNIQUE INDEX users_email_active_unique ON users (email) WHERE deleted_at IS NULL;
CREATE INDEX users_account_type_idx ON users (account_type);

CREATE TRIGGER users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE login_otp_challenges (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  method       text NOT NULL CHECK (method IN ('email', 'totp')),
  code_hash    text NOT NULL DEFAULT '',
  attempts     int NOT NULL DEFAULT 0,
  expires_at   timestamptz NOT NULL,
  consumed_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX login_otp_challenges_user_idx
  ON login_otp_challenges (user_id, created_at DESC);

CREATE TABLE user_recovery_codes (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  code_hash  text NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX user_recovery_codes_hash_unique
  ON user_recovery_codes (user_id, code_hash);

CREATE INDEX user_recovery_codes_unused_idx
  ON user_recovery_codes (user_id) WHERE used_at IS NULL;

CREATE TABLE companies (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name              text NOT NULL,
  slug              citext NOT NULL,
  business_email    citext NOT NULL,
  phone             text NOT NULL,
  cac_business_name text,
  country           text NOT NULL DEFAULT 'NG',
  state             text,
  city              text,
  address           text,
  accepted_item_categories text[] NOT NULL DEFAULT ARRAY['cloth', 'electronics', 'document', 'food', 'jewelry', 'other']::text[],
  prohibited_item_categories text[] NOT NULL DEFAULT '{}'::text[],
  status            text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'under_review', 'verified', 'rejected', 'suspended')),
  onboarding_status text NOT NULL DEFAULT 'incomplete'
                    CHECK (onboarding_status IN ('incomplete', 'pending_review', 'complete')),
  owner_user_id     uuid NOT NULL REFERENCES users (id),
  verified_at       timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  deleted_at        timestamptz
);

CREATE UNIQUE INDEX companies_slug_active_unique ON companies (slug) WHERE deleted_at IS NULL;
CREATE INDEX companies_owner_idx ON companies (owner_user_id);

CREATE TRIGGER companies_set_updated_at
BEFORE UPDATE ON companies
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE company_members (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id  uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  status      text NOT NULL DEFAULT 'active'
              CHECK (status IN ('invited', 'active', 'suspended', 'removed')),
  title       text,
  invited_by  uuid REFERENCES users (id),
  joined_at   timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);

CREATE UNIQUE INDEX company_members_company_user_unique
  ON company_members (company_id, user_id);
CREATE INDEX company_members_user_active_idx
  ON company_members (user_id) WHERE deleted_at IS NULL AND status = 'active';

CREATE TRIGGER company_members_set_updated_at
BEFORE UPDATE ON company_members
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE roles (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id  uuid REFERENCES companies (id) ON DELETE CASCADE,
  key         text NOT NULL,
  name        text NOT NULL,
  description text,
  is_system   boolean NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX roles_company_key_unique
  ON roles (company_id, key) WHERE company_id IS NOT NULL;
CREATE UNIQUE INDEX roles_system_key_unique
  ON roles (key) WHERE company_id IS NULL;

CREATE TRIGGER roles_set_updated_at
BEFORE UPDATE ON roles
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE permissions (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  key         text NOT NULL UNIQUE,
  description text,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE role_permissions (
  role_id       uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE member_roles (
  member_id uuid NOT NULL REFERENCES company_members (id) ON DELETE CASCADE,
  role_id   uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
  PRIMARY KEY (member_id, role_id)
);

CREATE TABLE company_settings (
  company_id            uuid PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
  timezone              text NOT NULL DEFAULT 'Africa/Lagos',
  currency              text NOT NULL DEFAULT 'NGN',
  weight_unit           text NOT NULL DEFAULT 'kg'
                        CHECK (weight_unit IN ('kg', 'lb')),
  auto_accept_bookings  boolean NOT NULL DEFAULT false,
  notify_email          boolean NOT NULL DEFAULT true,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER company_settings_set_updated_at
BEFORE UPDATE ON company_settings
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE company_branding (
  company_id      uuid PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
  logo_url        text,
  primary_color   text NOT NULL DEFAULT '#2b4bff',
  secondary_color text NOT NULL DEFAULT '#0a1220',
  favicon_url     text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER company_branding_set_updated_at
BEFORE UPDATE ON company_branding
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE email_verifications (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash  text NOT NULL UNIQUE,
  expires_at  timestamptz NOT NULL,
  consumed_at timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX email_verifications_user_idx ON email_verifications (user_id);

CREATE TABLE password_resets (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash  text NOT NULL UNIQUE,
  expires_at  timestamptz NOT NULL,
  consumed_at timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX password_resets_user_idx ON password_resets (user_id);

CREATE TABLE refresh_tokens (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash  text NOT NULL UNIQUE,
  family_id   uuid NOT NULL,
  user_agent  text,
  ip          text,
  expires_at  timestamptz NOT NULL,
  revoked_at  timestamptz,
  replaced_by uuid,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);

CREATE TABLE user_phone_verifications (
  user_id           uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  phone             text NOT NULL,
  token_hash        text NOT NULL,
  expires_at        timestamptz NOT NULL,
  verified_at       timestamptz,
  last_sent_at      timestamptz NOT NULL,
  window_started_at timestamptz NOT NULL,
  sends_in_window   smallint NOT NULL DEFAULT 1,
  attempts          smallint NOT NULL DEFAULT 0,
  created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE company_invitations (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id  uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  email       citext NOT NULL,
  role_id     uuid NOT NULL REFERENCES roles (id),
  token_hash  text NOT NULL UNIQUE,
  invited_by  uuid REFERENCES users (id),
  expires_at  timestamptz NOT NULL,
  accepted_at timestamptz,
  revoked_at  timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX company_invitations_pending_unique
  ON company_invitations (company_id, email)
  WHERE accepted_at IS NULL AND revoked_at IS NULL;

CREATE TABLE audit_logs (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  actor_user_id uuid REFERENCES users (id) ON DELETE SET NULL,
  company_id    uuid REFERENCES companies (id) ON DELETE SET NULL,
  action        text NOT NULL,
  entity_type   text,
  entity_id     uuid,
  metadata      jsonb NOT NULL DEFAULT '{}'::jsonb,
  ip            text,
  user_agent    text,
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_logs_company_created_idx ON audit_logs (company_id, created_at DESC);
CREATE INDEX audit_logs_actor_created_idx ON audit_logs (actor_user_id, created_at DESC);

ALTER TABLE companies
  ADD COLUMN IF NOT EXISTS description text,
  ADD COLUMN IF NOT EXISTS cover_image_url text,
  ADD COLUMN IF NOT EXISTS operating_hours jsonb NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE company_branding
  ADD COLUMN IF NOT EXISTS cover_image_url text,
  ADD COLUMN IF NOT EXISTS public_name text,
  ADD COLUMN IF NOT EXISTS description text,
  ADD COLUMN IF NOT EXISTS pwa_short_name text;

ALTER TABLE company_invitations
  ADD COLUMN IF NOT EXISTS accepted_by_user_id uuid REFERENCES users (id) ON DELETE SET NULL;

CREATE TABLE branches (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id        uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  name              text NOT NULL,
  code              citext NOT NULL,
  address           text NOT NULL,
  city              text NOT NULL,
  state             text NOT NULL,
  country           text NOT NULL DEFAULT 'NG',
  phone             text,
  email             citext,
  manager_member_id uuid REFERENCES company_members (id) ON DELETE SET NULL,
  geo_zone_id       uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  operating_hours   jsonb NOT NULL DEFAULT '{}'::jsonb,
  status            text NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active', 'inactive')),
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  deleted_at        timestamptz
);

CREATE UNIQUE INDEX branches_company_code_unique
  ON branches (company_id, code) WHERE deleted_at IS NULL;
CREATE INDEX branches_company_status_idx
  ON branches (company_id, status) WHERE deleted_at IS NULL;
CREATE INDEX branches_manager_idx ON branches (manager_member_id);

CREATE TRIGGER branches_set_updated_at
BEFORE UPDATE ON branches
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE branch_members (
  branch_id  uuid NOT NULL REFERENCES branches (id) ON DELETE CASCADE,
  member_id  uuid NOT NULL REFERENCES company_members (id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (branch_id, member_id)
);

CREATE INDEX branch_members_member_idx ON branch_members (member_id);

CREATE TABLE invitation_branches (
  invitation_id uuid NOT NULL REFERENCES company_invitations (id) ON DELETE CASCADE,
  branch_id     uuid NOT NULL REFERENCES branches (id) ON DELETE CASCADE,
  PRIMARY KEY (invitation_id, branch_id)
);

CREATE INDEX invitation_branches_branch_idx ON invitation_branches (branch_id);

CREATE TABLE company_subdomains (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id uuid NOT NULL UNIQUE REFERENCES companies (id) ON DELETE CASCADE,
  subdomain  citext NOT NULL UNIQUE
             CHECK (subdomain ~ '^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER company_subdomains_set_updated_at
BEFORE UPDATE ON company_subdomains
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ---------------------------------------------------------------------------
-- Rate Engine Tables (Task 3)

-- Countries table - catalogue of supported countries
CREATE TABLE countries (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL,
  code        citext NOT NULL UNIQUE,
  numeric_code integer NOT NULL,
  status      text NOT NULL DEFAULT 'active'
              CHECK (status IN ('active', 'retired')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);

CREATE UNIQUE INDEX countries_code_active_unique ON countries (code) WHERE deleted_at IS NULL;

CREATE INDEX idx_countries_name ON countries (name);

-- States table - Nigerian states and other African countries
CREATE TABLE states (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL,
  code        text,
  country_id  uuid NOT NULL REFERENCES countries (id) ON DELETE CASCADE,
  status      text NOT NULL DEFAULT 'active'
              CHECK (status IN ('active', 'retired')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);

CREATE UNIQUE INDEX states_code_country_unique ON states (code, country_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_states_country ON states (country_id);

-- Cities table
CREATE TABLE cities (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL,
  state_id    uuid REFERENCES states (id) ON DELETE SET NULL,
  country_id  uuid NOT NULL REFERENCES countries (id) ON DELETE CASCADE,
  status      text NOT NULL DEFAULT 'active',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);

CREATE UNIQUE INDEX cities_name_state_unique ON cities (name, state_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_cities_state ON cities (state_id);
CREATE INDEX idx_cities_country ON cities (country_id);

-- Areas/Districts
CREATE TABLE areas (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL,
  city_id     uuid REFERENCES cities (id) ON DELETE SET NULL,
  status      text NOT NULL DEFAULT 'active',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);

CREATE UNIQUE INDEX areas_name_city_unique ON areas (name, city_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_areas_city ON areas (city_id);

-- Terminals
CREATE TABLE terminals (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name        text NOT NULL,
  code        citext NOT NULL,
  city_id     uuid REFERENCES cities (id) ON DELETE SET NULL,
  address     text,
  status      text NOT NULL DEFAULT 'active',
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now(),
  deleted_at  timestamptz
);

CREATE UNIQUE INDEX terminals_code_unique ON terminals (code) WHERE deleted_at IS NULL;
CREATE INDEX idx_terminals_city ON terminals (city_id);

-- ---------------------------------------------------------------------------
-- Booking pages

CREATE TABLE booking_pages (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id   uuid NOT NULL UNIQUE REFERENCES companies (id) ON DELETE CASCADE,
  slug         citext NOT NULL UNIQUE
               CHECK (slug ~ '^[a-z0-9]([a-z0-9-]{0,38}[a-z0-9])?$'),
  headline     text,
  description  text,
  is_published boolean NOT NULL DEFAULT true,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER booking_pages_set_updated_at
BEFORE UPDATE ON booking_pages
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE driver_profiles (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id        uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  full_name         text NOT NULL,
  phone             text NOT NULL,
  vehicle_plate     text NOT NULL,
  email             citext NOT NULL,
  portal_token_hash text NOT NULL UNIQUE,
  status            text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'inactive')),
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  UNIQUE (company_id, email),
  UNIQUE (company_id, id)
);

CREATE INDEX driver_profiles_company_status_idx ON driver_profiles (company_id, status);
CREATE UNIQUE INDEX driver_profiles_rider_slug_unique
  ON driver_profiles (upper(regexp_replace(vehicle_plate, '[^A-Za-z0-9]', '', 'g')));

CREATE TRIGGER driver_profiles_set_updated_at
BEFORE UPDATE ON driver_profiles
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE deliveries (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id            uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  sender_name           text NOT NULL,
  sender_phone          text NOT NULL,
  receiver_name         text NOT NULL,
  receiver_phone        text NOT NULL,
  pickup_address        text NOT NULL,
  dropoff_address       text NOT NULL,
  item_description      text NOT NULL,
  declared_value_minor  bigint NOT NULL CHECK (declared_value_minor >= 0),
  delivery_price_minor  bigint NOT NULL CHECK (delivery_price_minor >= 0),
  payer                 text NOT NULL CHECK (payer IN ('sender', 'receiver')),
  is_paid               boolean NOT NULL DEFAULT false,
  payment_method        text CHECK (payment_method IN ('cash', 'pos', 'bank_transfer', 'paystack')),
  assigned_driver_id    uuid,
  status                text NOT NULL DEFAULT 'created'
                        CHECK (status IN ('created', 'assigned', 'picked_up', 'in_transit', 'delivered', 'cancelled')),
  created_by            uuid NOT NULL REFERENCES users (id),
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, assigned_driver_id)
    REFERENCES driver_profiles (company_id, id),
  CHECK ((is_paid AND payment_method IS NOT NULL) OR (NOT is_paid AND payment_method IS NULL))
);

CREATE INDEX deliveries_company_created_idx ON deliveries (company_id, created_at DESC);
CREATE INDEX deliveries_company_status_idx ON deliveries (company_id, status);
CREATE INDEX deliveries_assigned_driver_idx ON deliveries (assigned_driver_id) WHERE assigned_driver_id IS NOT NULL;

CREATE TRIGGER deliveries_set_updated_at
BEFORE UPDATE ON deliveries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE deliveries
  ALTER COLUMN created_by DROP NOT NULL,
  DROP CONSTRAINT deliveries_status_check,
  ADD CONSTRAINT deliveries_status_check
    CHECK (status IN ('requested', 'created', 'assigned', 'picked_up', 'in_transit', 'delivered', 'cancelled')),
  ADD COLUMN package_category text NOT NULL DEFAULT 'other'
    CHECK (package_category IN ('cloth', 'electronics', 'document', 'food', 'jewelry', 'other')),
  ADD COLUMN weight_kg numeric(10,2) NOT NULL DEFAULT 0 CHECK (weight_kg >= 0),
  ADD COLUMN additional_instructions text NOT NULL DEFAULT '',
  ADD COLUMN package_photo_url text,
  ADD COLUMN pickup_latitude numeric(10,7),
  ADD COLUMN pickup_longitude numeric(10,7),
  ADD COLUMN dropoff_latitude numeric(10,7),
  ADD COLUMN dropoff_longitude numeric(10,7),
  ADD COLUMN selected_route_id uuid,
  ADD COLUMN price_is_estimate boolean NOT NULL DEFAULT true,
  ADD COLUMN booking_source text NOT NULL DEFAULT 'dashboard'
    CHECK (booking_source IN ('dashboard', 'booking_page'));

ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_pickup_coordinates_check
    CHECK ((pickup_latitude IS NULL AND pickup_longitude IS NULL)
      OR (pickup_latitude BETWEEN -90 AND 90 AND pickup_longitude BETWEEN -180 AND 180)),
  ADD CONSTRAINT deliveries_dropoff_coordinates_check
    CHECK ((dropoff_latitude IS NULL AND dropoff_longitude IS NULL)
      OR (dropoff_latitude BETWEEN -90 AND 90 AND dropoff_longitude BETWEEN -180 AND 180));

CREATE TABLE company_booking_routes (
  id                          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id                  uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  origin_state                text NOT NULL,
  origin_city                 text NOT NULL,
  destination_state           text NOT NULL,
  destination_city            text NOT NULL,
  distance_km                 numeric(10,2) NOT NULL CHECK (distance_km > 0),
  standard_price_per_km_minor bigint CHECK (standard_price_per_km_minor >= 0),
  express_price_per_km_minor  bigint CHECK (express_price_per_km_minor >= 0),
  same_day_price_per_km_minor bigint CHECK (same_day_price_per_km_minor >= 0),
  minimum_charge_minor        bigint NOT NULL DEFAULT 0 CHECK (minimum_charge_minor >= 0),
  status                      text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
  created_at                  timestamptz NOT NULL DEFAULT now(),
  updated_at                  timestamptz NOT NULL DEFAULT now(),
  CHECK (
    standard_price_per_km_minor IS NOT NULL
    OR express_price_per_km_minor IS NOT NULL
    OR same_day_price_per_km_minor IS NOT NULL
  )
);

CREATE UNIQUE INDEX company_booking_routes_lane_unique
  ON company_booking_routes (company_id, lower(origin_state), lower(origin_city), lower(destination_state), lower(destination_city));
CREATE INDEX company_booking_routes_company_status_idx
  ON company_booking_routes (company_id, status);

CREATE TRIGGER company_booking_routes_set_updated_at
BEFORE UPDATE ON company_booking_routes
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE deliveries
  ADD COLUMN delivery_speed text NOT NULL DEFAULT 'standard'
    CHECK (delivery_speed IN ('standard', 'express', 'same_day')),
  ADD COLUMN distance_km numeric(10,2) NOT NULL DEFAULT 0 CHECK (distance_km >= 0);

ALTER TABLE company_booking_routes
  ADD COLUMN estimated_transit_time text,
  ADD COLUMN departure_schedule text,
  ADD COLUMN pickup_available boolean NOT NULL DEFAULT true,
  ADD COLUMN delivery_available boolean NOT NULL DEFAULT true,
  ADD COLUMN description text,
  ADD COLUMN max_weight_kg numeric(10,2),
  ADD COLUMN max_length_cm numeric(10,2),
  ADD COLUMN max_width_cm numeric(10,2),
  ADD COLUMN max_height_cm numeric(10,2),
  ADD COLUMN price_is_estimate boolean NOT NULL DEFAULT true,
  ADD CONSTRAINT company_booking_routes_weight_check CHECK (max_weight_kg IS NULL OR max_weight_kg >= 0);

CREATE TABLE last_mile_service_areas (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  name text NOT NULL, state text, city text, coverage_status text NOT NULL DEFAULT 'draft' CHECK (coverage_status IN ('draft','active','inactive')),
  pricing_model text NOT NULL DEFAULT 'flat' CHECK (pricing_model IN ('flat','zone','distance','manual')),
  flat_price_minor bigint, base_delivery_fee_minor bigint, price_per_km_minor bigint, minimum_fee_minor bigint,
  maximum_distance_km numeric(10,2), maximum_fee_minor bigint, volumetric_divisor numeric(10,2), price_is_estimate boolean NOT NULL DEFAULT true,
  max_weight_kg numeric(10,2), max_length_cm numeric(10,2), max_width_cm numeric(10,2), max_height_cm numeric(10,2),
  express_available boolean NOT NULL DEFAULT false, pickup_available boolean NOT NULL DEFAULT true, delivery_available boolean NOT NULL DEFAULT true,
  operating_hours jsonb NOT NULL DEFAULT '{}'::jsonb, supported_parcel_types text[] NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX last_mile_service_areas_company_status_idx ON last_mile_service_areas(company_id, coverage_status);
CREATE TRIGGER last_mile_service_areas_set_updated_at BEFORE UPDATE ON last_mile_service_areas FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE geo_zones (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), country_code text NOT NULL DEFAULT 'NG',
  state text NOT NULL, lga text NOT NULL, name text NOT NULL,
  parent_id uuid REFERENCES geo_zones(id) ON DELETE SET NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE (country_code, state, lga, name)
);
CREATE INDEX geo_zones_state_lga_idx ON geo_zones (lower(state), lower(lga));
CREATE INDEX geo_zones_parent_idx ON geo_zones(parent_id);

CREATE TABLE service_zones (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  area_id uuid REFERENCES last_mile_service_areas(id) ON DELETE CASCADE, geo_zone_id uuid REFERENCES geo_zones(id) ON DELETE SET NULL,
  name text NOT NULL, neighbourhoods text[] NOT NULL DEFAULT '{}', state text, city text, lga text, custom_location text,
  parent_zone_id uuid REFERENCES service_zones(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), UNIQUE (area_id, name)
);
CREATE INDEX service_zones_company_idx ON service_zones(company_id);
CREATE UNIQUE INDEX service_zones_company_geo_unique ON service_zones(company_id, geo_zone_id) WHERE geo_zone_id IS NOT NULL;
CREATE INDEX service_zones_parent_idx ON service_zones(parent_zone_id);
CREATE TRIGGER service_zones_set_updated_at BEFORE UPDATE ON service_zones FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE pricing_zone_rates (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(), company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  area_id uuid REFERENCES last_mile_service_areas(id) ON DELETE CASCADE,
  from_zone_id uuid NOT NULL REFERENCES service_zones(id) ON DELETE CASCADE, to_zone_id uuid NOT NULL REFERENCES service_zones(id) ON DELETE CASCADE,
  price_minor bigint NOT NULL CHECK (price_minor >= 0),
  included_weight_kg numeric(10,2) NOT NULL DEFAULT 0 CHECK (included_weight_kg >= 0),
  additional_weight_fee_minor bigint NOT NULL DEFAULT 0 CHECK (additional_weight_fee_minor >= 0),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (area_id, from_zone_id, to_zone_id)
);
CREATE INDEX pricing_zone_rates_company_idx ON pricing_zone_rates(company_id, status);
CREATE UNIQUE INDEX pricing_zone_rates_company_direction_unique ON pricing_zone_rates(company_id, from_zone_id, to_zone_id);
CREATE INDEX pricing_zone_rates_area_idx ON pricing_zone_rates(area_id);
CREATE TRIGGER pricing_zone_rates_set_updated_at BEFORE UPDATE ON pricing_zone_rates FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE deliveries
  ADD COLUMN request_status text NOT NULL DEFAULT 'accepted'
    CHECK (request_status IN ('pending', 'accepted', 'declined')),
  ADD COLUMN tracking_code text,
  ADD COLUMN rider_link_token text,
  ADD COLUMN declined_at timestamptz,
  ADD COLUMN accepted_at timestamptz;

UPDATE deliveries
SET request_status = CASE WHEN status = 'requested' THEN 'pending' ELSE 'accepted' END,
    tracking_code = CASE
      WHEN status <> 'requested' THEN 'TRK-' || upper(substr(replace(id::text, '-', ''), 1, 12))
      ELSE NULL
    END;

CREATE UNIQUE INDEX deliveries_tracking_code_unique
  ON deliveries (tracking_code) WHERE tracking_code IS NOT NULL;
CREATE INDEX deliveries_company_request_status_idx
  ON deliveries (company_id, request_status, created_at DESC);

CREATE TABLE delivery_timeline_events (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id uuid NOT NULL REFERENCES deliveries(id) ON DELETE CASCADE,
  company_id uuid NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
  status text NOT NULL,
  note text,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX delivery_timeline_delivery_created_idx
  ON delivery_timeline_events(delivery_id, created_at DESC);
-- Marketplace: provider listing, quote snapshots, customer selections and
-- search telemetry. Quotes intentionally snapshot every price component so a
-- later rate change cannot rewrite a saved quote.

CREATE TABLE marketplace_settings (
  company_id          uuid PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
  is_listed           boolean NOT NULL DEFAULT false,
  visibility_status   text NOT NULL DEFAULT 'draft'
                      CHECK (visibility_status IN ('draft', 'listed', 'paused')),
  public_description  text,
  published_at        timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX marketplace_settings_listed_idx
  ON marketplace_settings (visibility_status, is_listed);

CREATE TRIGGER marketplace_settings_set_updated_at
BEFORE UPDATE ON marketplace_settings
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE marketplace_search_logs (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  customer_id         uuid REFERENCES users (id) ON DELETE SET NULL,
  origin_state        text NOT NULL,
  origin_city         text NOT NULL,
  destination_state   text NOT NULL,
  destination_city    text NOT NULL,
  search_metadata     jsonb NOT NULL DEFAULT '{}'::jsonb,
  result_count        integer NOT NULL DEFAULT 0,
  failure_count       integer NOT NULL DEFAULT 0,
  created_at          timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX marketplace_search_logs_created_idx
  ON marketplace_search_logs (created_at DESC);
CREATE INDEX marketplace_search_logs_route_idx
  ON marketplace_search_logs (lower(origin_state), lower(origin_city), lower(destination_state), lower(destination_city));

CREATE TABLE marketplace_quotes (
  id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  quote_reference         text NOT NULL UNIQUE,
  search_id               uuid REFERENCES marketplace_search_logs (id) ON DELETE SET NULL,
  company_id              uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  provider_name           text NOT NULL,
  provider_logo           text NOT NULL DEFAULT '',
  provider_slug           text NOT NULL,
  route_id                uuid REFERENCES company_booking_routes (id) ON DELETE SET NULL,
  origin_state            text NOT NULL,
  origin_city             text NOT NULL,
  destination_state       text NOT NULL,
  destination_city        text NOT NULL,
  service_key             text NOT NULL CHECK (service_key IN ('standard', 'express', 'same_day', 'last_mile', 'zone_route')),
  service_name            text NOT NULL,
  distance_km             numeric(10,2) NOT NULL,
  package_snapshot        jsonb NOT NULL,
  chargeable_weight_kg    numeric(10,2) NOT NULL,
  base_price_minor        bigint NOT NULL CHECK (base_price_minor >= 0),
  additional_charges_minor bigint NOT NULL DEFAULT 0 CHECK (additional_charges_minor >= 0),
  discount_minor          bigint NOT NULL DEFAULT 0 CHECK (discount_minor >= 0),
  total_price_minor       bigint NOT NULL CHECK (total_price_minor >= 0),
  currency                text NOT NULL DEFAULT 'NGN',
  price_confirmation_type text NOT NULL CHECK (price_confirmation_type IN ('confirmed', 'estimated')),
  price_breakdown         jsonb NOT NULL DEFAULT '[]'::jsonb,
  rate_snapshot           jsonb NOT NULL,
  estimated_delivery      text,
  estimated_duration_days integer,
  pickup_available        boolean NOT NULL DEFAULT false,
  delivery_available      boolean NOT NULL DEFAULT false,
  delivery_method         text NOT NULL DEFAULT 'terminal-to-terminal',
  conditions              text,
  status                  text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'selected', 'expired')),
  expires_at              timestamptz NOT NULL,
  created_at              timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX marketplace_quotes_company_idx ON marketplace_quotes (company_id);
CREATE INDEX marketplace_quotes_search_idx ON marketplace_quotes (search_id);
CREATE INDEX marketplace_quotes_expiry_idx ON marketplace_quotes (expires_at);
CREATE INDEX marketplace_quotes_service_idx ON marketplace_quotes (company_id, service_key);

CREATE TABLE customer_saved_quotes (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  customer_id       uuid REFERENCES users (id) ON DELETE CASCADE,
  guest_token_hash  text,
  quote_id          uuid NOT NULL REFERENCES marketplace_quotes (id) ON DELETE CASCADE,
  selection_status  text NOT NULL DEFAULT 'selected'
                    CHECK (selection_status IN ('selected', 'expired', 'converted', 'discarded')),
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CHECK (customer_id IS NOT NULL OR guest_token_hash IS NOT NULL)
);

CREATE UNIQUE INDEX customer_saved_quotes_customer_unique
  ON customer_saved_quotes (customer_id, quote_id) WHERE customer_id IS NOT NULL;
CREATE UNIQUE INDEX customer_saved_quotes_guest_unique
  ON customer_saved_quotes (guest_token_hash, quote_id) WHERE guest_token_hash IS NOT NULL;
CREATE INDEX customer_saved_quotes_customer_created_idx
  ON customer_saved_quotes (customer_id, created_at DESC);

CREATE TRIGGER customer_saved_quotes_set_updated_at
BEFORE UPDATE ON customer_saved_quotes
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Customer self-service bookings: a booking made on a provider's public page
-- can be linked to a customer account, and every booking-page request gets a
-- tracking code so guests can copy a working tracking URL immediately.
ALTER TABLE deliveries
  ADD COLUMN customer_id uuid REFERENCES users (id) ON DELETE SET NULL;

CREATE INDEX deliveries_customer_created_idx
  ON deliveries (customer_id, created_at DESC)
  WHERE customer_id IS NOT NULL;

-- Public provider profile details shown on the booking page, and customer
-- reviews. Reviews are published immediately and tied to the reviewer's
-- account when they are signed in.
ALTER TABLE companies
  ADD COLUMN website_url text,
  ADD COLUMN instagram_url text,
  ADD COLUMN facebook_url text,
  ADD COLUMN twitter_url text,
  ADD COLUMN linkedin_url text,
  ADD COLUMN year_established integer
    CHECK (year_established IS NULL OR year_established BETWEEN 1800 AND 2200),
  ADD COLUMN photo_urls text[] NOT NULL DEFAULT '{}';

CREATE TABLE company_reviews (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id    uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  customer_id   uuid REFERENCES users (id) ON DELETE SET NULL,
  reviewer_name text NOT NULL,
  rating        smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
  comment       text NOT NULL DEFAULT '',
  created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX company_reviews_company_created_idx
  ON company_reviews (company_id, created_at DESC);

-- Driver GPS broadcasts. One row per driver, updated only while the driver has
-- an active assigned delivery and is sharing their location from the portal.
CREATE TABLE driver_locations (
  driver_id       uuid PRIMARY KEY,
  company_id      uuid NOT NULL,
  latitude        double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
  longitude       double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
  accuracy_m      double precision CHECK (accuracy_m IS NULL OR accuracy_m >= 0),
  heading         double precision CHECK (heading IS NULL OR (heading >= 0 AND heading < 360)),
  speed_kph       double precision CHECK (speed_kph IS NULL OR speed_kph >= 0),
  is_broadcasting boolean NOT NULL DEFAULT true,
  updated_at      timestamptz NOT NULL DEFAULT now(),
  FOREIGN KEY (company_id, driver_id)
    REFERENCES driver_profiles (company_id, id) ON DELETE CASCADE
);

CREATE INDEX driver_locations_company_updated_idx
  ON driver_locations (company_id, updated_at DESC);

-- Google OAuth identity link. Only customer and company accounts may link a
-- Google identity; platform administrator accounts are rejected in the API.
ALTER TABLE users
  ADD COLUMN google_subject text;

CREATE UNIQUE INDEX users_google_subject_unique
  ON users (google_subject)
  WHERE google_subject IS NOT NULL AND deleted_at IS NULL;

-- Directional zone routes declare the origin service mode and leg durations.
ALTER TABLE pricing_zone_rates
  ADD COLUMN pickup_available boolean NOT NULL DEFAULT true,
  ADD COLUMN dropoff_available boolean NOT NULL DEFAULT true,
  ADD COLUMN estimated_pickup_hours numeric(6,2),
  ADD COLUMN estimated_delivery_hours numeric(6,2),
  ADD CONSTRAINT pricing_zone_rates_pickup_hours_check
    CHECK (estimated_pickup_hours IS NULL OR estimated_pickup_hours >= 0),
  ADD CONSTRAINT pricing_zone_rates_delivery_hours_check
    CHECK (estimated_delivery_hours IS NULL OR estimated_delivery_hours >= 0);

-- Quotes snapshot the service mode and configured pickup/delivery windows.
ALTER TABLE marketplace_quotes
  ADD COLUMN service_mode text NOT NULL DEFAULT 'pickup'
    CHECK (service_mode IN ('pickup', 'dropoff')),
  ADD COLUMN estimated_pickup text,
  ADD COLUMN estimated_pickup_hours numeric(6,2),
  ADD COLUMN estimated_delivery_hours numeric(6,2);

-- Neighbourhood-level geo zones: unique names within an LGA parent.
CREATE UNIQUE INDEX geo_zones_area_name_unique
  ON geo_zones (parent_id, lower(name))
  WHERE parent_id IS NOT NULL;

ALTER TABLE pricing_zone_rates
  ADD COLUMN dropoff_branch_id uuid REFERENCES branches (id) ON DELETE SET NULL;

CREATE INDEX pricing_zone_rates_dropoff_branch_idx
  ON pricing_zone_rates (dropoff_branch_id);

ALTER TABLE marketplace_quotes
  ADD COLUMN origin_zone_name text,
  ADD COLUMN destination_zone_name text,
  ADD COLUMN dropoff_branch_name text,
  ADD COLUMN dropoff_branch_address text;

-- Customer-owned saved addresses and provider favourites.
CREATE TABLE customer_addresses (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  customer_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  label             text NOT NULL,
  address_type      text NOT NULL DEFAULT 'residential'
                    CHECK (address_type IN ('residential', 'business', 'warehouse', 'other')),
  contact_name      text NOT NULL DEFAULT '',
  phone             text NOT NULL DEFAULT '',
  state             text NOT NULL,
  city              text NOT NULL,
  area              text NOT NULL DEFAULT '',
  street_address    text NOT NULL,
  directions        text NOT NULL DEFAULT '',
  latitude          numeric(10, 7),
  longitude         numeric(10, 7),
  default_pickup    boolean NOT NULL DEFAULT false,
  default_delivery  boolean NOT NULL DEFAULT false,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CHECK ((latitude IS NULL AND longitude IS NULL)
    OR (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180))
);

CREATE INDEX customer_addresses_customer_idx
  ON customer_addresses (customer_id, created_at DESC);
CREATE UNIQUE INDEX customer_addresses_default_pickup_unique
  ON customer_addresses (customer_id) WHERE default_pickup;
CREATE UNIQUE INDEX customer_addresses_default_delivery_unique
  ON customer_addresses (customer_id) WHERE default_delivery;

CREATE TRIGGER customer_addresses_set_updated_at
BEFORE UPDATE ON customer_addresses
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE customer_favourite_providers (
  customer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  company_id  uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (customer_id, company_id)
);

CREATE INDEX customer_favourite_providers_company_idx
  ON customer_favourite_providers (company_id);

CREATE TABLE delivery_issues (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  customer_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  issue_type  text NOT NULL CHECK (issue_type IN ('delayed', 'missing', 'damaged', 'other')),
  description text NOT NULL DEFAULT '',
  status      text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved')),
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX delivery_issues_customer_created_idx
  ON delivery_issues (customer_id, created_at DESC);
CREATE INDEX delivery_issues_delivery_idx
  ON delivery_issues (delivery_id);

-- Payment capture timestamp for deliveries, set by the trigger below.
ALTER TABLE deliveries
  ADD COLUMN paid_at timestamptz;

CREATE OR REPLACE FUNCTION set_delivery_paid_at()
RETURNS trigger AS $$
BEGIN
  IF NEW.is_paid THEN
    IF TG_OP = 'INSERT' OR OLD.is_paid IS DISTINCT FROM true THEN
      NEW.paid_at := COALESCE(NEW.paid_at, now());
    END IF;
  ELSE
    NEW.paid_at := NULL;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER deliveries_set_paid_at
BEFORE INSERT OR UPDATE ON deliveries
FOR EACH ROW EXECUTE FUNCTION set_delivery_paid_at();

CREATE TABLE customer_recurring_shipments (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  customer_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  label          text NOT NULL DEFAULT '',
  frequency      text NOT NULL DEFAULT 'monthly'
                 CHECK (frequency IN ('weekly', 'biweekly', 'monthly')),
  search_payload jsonb NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CHECK (jsonb_typeof(search_payload) = 'object')
);

CREATE INDEX customer_recurring_shipments_customer_idx
  ON customer_recurring_shipments (customer_id, created_at DESC);

CREATE TRIGGER customer_recurring_shipments_set_updated_at
BEFORE UPDATE ON customer_recurring_shipments
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE email_jobs (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind                 text NOT NULL,
  to_email             text NOT NULL,
  subject              text NOT NULL,
  body                 text NOT NULL,
  from_email           text NOT NULL,
  from_name            text NOT NULL,
  reply_to             text,
  status               text NOT NULL DEFAULT 'pending'
                       CHECK (status IN ('pending', 'processing', 'sent', 'delivered', 'failed')),
  attempts             smallint NOT NULL DEFAULT 0,
  max_attempts         smallint NOT NULL DEFAULT 6,
  next_attempt_at      timestamptz NOT NULL DEFAULT now(),
  lease_expires_at     timestamptz,
  idempotency_key      text NOT NULL UNIQUE,
  provider_message_id  text,
  last_error           text,
  sent_at              timestamptz,
  delivered_at         timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX email_jobs_due_idx ON email_jobs (status, next_attempt_at)
  WHERE status IN ('pending', 'processing');

CREATE INDEX email_jobs_created_idx ON email_jobs (created_at DESC);

CREATE INDEX email_jobs_status_idx ON email_jobs (status, created_at DESC);

CREATE INDEX email_jobs_provider_idx ON email_jobs (provider_message_id)
  WHERE provider_message_id IS NOT NULL;

-- ---------------------------------------------------------------------------
-- Booking lifecycle, Paystack payments, provider ledger and payouts

ALTER TABLE deliveries
  ADD COLUMN original_price_minor bigint NOT NULL DEFAULT 0,
  ADD COLUMN revised_price_minor bigint,
  ADD COLUMN quote_note text,
  ADD COLUMN quote_proposed_at timestamptz,
  ADD COLUMN quote_accepted_at timestamptz,
  ADD COLUMN provider_response_deadline timestamptz,
  ADD COLUMN payment_deadline timestamptz,
  ADD COLUMN payment_reference text,
  ADD COLUMN payment_provider text,
  ADD COLUMN payment_status text NOT NULL DEFAULT 'unpaid',
  ADD COLUMN payment_verified_at timestamptz,
  ADD COLUMN receipt_number text,
  ADD COLUMN receipt_token text,
  ADD COLUMN receipt_issued_at timestamptz,
  ADD COLUMN delivery_code_hash text,
  ADD COLUMN delivery_code_expires_at timestamptz,
  ADD COLUMN delivery_code_attempts integer NOT NULL DEFAULT 0,
  ADD COLUMN delivery_code_used_at timestamptz,
  ADD COLUMN delivery_code_sent_at timestamptz,
  ADD COLUMN delivery_verified_at timestamptz,
  ADD COLUMN delivered_at timestamptz,
  ADD COLUMN proof_of_delivery_url text,
  ADD COLUMN recipient_confirmed_name text,
  ADD COLUMN commission_minor bigint NOT NULL DEFAULT 0,
  ADD COLUMN provider_amount_minor bigint NOT NULL DEFAULT 0,
  ADD COLUMN disputed_at timestamptz,
  ADD COLUMN refunded_at timestamptz;

CREATE UNIQUE INDEX deliveries_payment_reference_unique
  ON deliveries (payment_reference) WHERE payment_reference IS NOT NULL;
CREATE UNIQUE INDEX deliveries_receipt_number_unique
  ON deliveries (receipt_number) WHERE receipt_number IS NOT NULL;
CREATE UNIQUE INDEX deliveries_receipt_token_unique
  ON deliveries (receipt_token) WHERE receipt_token IS NOT NULL;
CREATE INDEX deliveries_lifecycle_deadline_idx
  ON deliveries (request_status, provider_response_deadline, payment_deadline)
  WHERE request_status IN ('pending', 'revised', 'awaiting_payment');

CREATE TABLE booking_payments (
  id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id             uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id              uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  customer_id             uuid REFERENCES users (id) ON DELETE SET NULL,
  reference               text NOT NULL UNIQUE,
  provider                text NOT NULL DEFAULT 'paystack',
  amount_minor            bigint NOT NULL CHECK (amount_minor > 0),
  currency                text NOT NULL DEFAULT 'NGN',
  status                  text NOT NULL DEFAULT 'pending',
  checkout_url            text,
  provider_order_id       text,
  provider_transaction_id text,
  failure_reason          text,
  metadata                jsonb NOT NULL DEFAULT '{}'::jsonb,
  paid_at                 timestamptz,
  verified_at             timestamptz,
  created_at              timestamptz NOT NULL DEFAULT now(),
  updated_at              timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX booking_payments_delivery_idx ON booking_payments (delivery_id, created_at DESC);
CREATE INDEX booking_payments_customer_idx ON booking_payments (customer_id, created_at DESC);

CREATE TRIGGER booking_payments_set_updated_at
BEFORE UPDATE ON booking_payments
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE provider_ledger_entries (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id        uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id       uuid NOT NULL UNIQUE REFERENCES deliveries (id) ON DELETE RESTRICT,
  payment_id        uuid NOT NULL REFERENCES booking_payments (id) ON DELETE RESTRICT,
  booking_reference text NOT NULL,
  payment_reference text NOT NULL,
  gross_minor       bigint NOT NULL CHECK (gross_minor >= 0),
  commission_minor  bigint NOT NULL DEFAULT 0 CHECK (commission_minor >= 0),
  net_minor         bigint NOT NULL CHECK (net_minor >= 0),
  currency          text NOT NULL DEFAULT 'NGN',
  status            text NOT NULL DEFAULT 'pending',
  available_at      timestamptz,
  payout_id         uuid,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX provider_ledger_company_status_idx
  ON provider_ledger_entries (company_id, status, available_at);
CREATE INDEX provider_ledger_payout_idx
  ON provider_ledger_entries (payout_id) WHERE payout_id IS NOT NULL;

CREATE TRIGGER provider_ledger_entries_set_updated_at
BEFORE UPDATE ON provider_ledger_entries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE provider_payout_accounts (
  company_id            uuid PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
  bank_code             text NOT NULL,
  bank_name             text NOT NULL,
  account_number        text NOT NULL,
  account_name          text NOT NULL,
  verified_at           timestamptz NOT NULL,
  verification_source   text NOT NULL DEFAULT 'paystack',
  paystack_recipient_code text,
  updated_by            uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER provider_payout_accounts_set_updated_at
BEFORE UPDATE ON provider_payout_accounts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE payout_batches (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  business_date   date NOT NULL UNIQUE,
  status          text NOT NULL DEFAULT 'pending',
  provider_count  integer NOT NULL DEFAULT 0,
  total_minor     bigint NOT NULL DEFAULT 0,
  currency        text NOT NULL DEFAULT 'NGN',
  started_at      timestamptz,
  completed_at    timestamptz,
  failure_reason  text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER payout_batches_set_updated_at
BEFORE UPDATE ON payout_batches
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE provider_payouts (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  batch_id              uuid NOT NULL REFERENCES payout_batches (id) ON DELETE RESTRICT,
  company_id            uuid NOT NULL REFERENCES companies (id) ON DELETE RESTRICT,
  amount_minor          bigint NOT NULL CHECK (amount_minor > 0),
  currency              text NOT NULL DEFAULT 'NGN',
  status                text NOT NULL DEFAULT 'pending',
  reference             text NOT NULL UNIQUE,
  provider_transfer_id  text,
  bank_code             text NOT NULL,
  bank_name             text NOT NULL,
  account_number        text NOT NULL,
  account_name          text NOT NULL,
  failure_reason        text,
  requested_at          timestamptz,
  completed_at          timestamptz,
  last_checked_at       timestamptz,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now(),
  UNIQUE (batch_id, company_id)
);

CREATE INDEX provider_payouts_company_idx ON provider_payouts (company_id, created_at DESC);
CREATE INDEX provider_payouts_status_idx ON provider_payouts (status, created_at);

CREATE TRIGGER provider_payouts_set_updated_at
BEFORE UPDATE ON provider_payouts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE payment_refunds (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  payment_id            uuid NOT NULL REFERENCES booking_payments (id) ON DELETE RESTRICT,
  delivery_id           uuid NOT NULL REFERENCES deliveries (id) ON DELETE RESTRICT,
  amount_minor          bigint NOT NULL CHECK (amount_minor > 0),
  currency              text NOT NULL DEFAULT 'NGN',
  reason                text NOT NULL,
  status                text NOT NULL DEFAULT 'pending',
  provider_reference    text,
  requested_by          uuid REFERENCES users (id) ON DELETE SET NULL,
  failure_reason        text,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX payment_refunds_delivery_idx ON payment_refunds (delivery_id, created_at DESC);

CREATE TRIGGER payment_refunds_set_updated_at
BEFORE UPDATE ON payment_refunds
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE provider_recoveries (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id        uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id       uuid NOT NULL REFERENCES deliveries (id) ON DELETE RESTRICT,
  refund_id         uuid NOT NULL REFERENCES payment_refunds (id) ON DELETE RESTRICT,
  amount_minor      bigint NOT NULL CHECK (amount_minor > 0),
  status            text NOT NULL DEFAULT 'open',
  note              text,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER provider_recoveries_set_updated_at
BEFORE UPDATE ON provider_recoveries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Save a provider's quoted price as a confirmed-price route, and track how
-- quickly providers answer quote requests.

ALTER TABLE deliveries
  ADD COLUMN origin_geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  ADD COLUMN destination_geo_zone_id uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  ADD COLUMN saved_route_id uuid REFERENCES pricing_zone_rates (id) ON DELETE SET NULL;

CREATE INDEX deliveries_provider_response_idx
  ON deliveries (company_id, created_at)
  WHERE quote_proposed_at IS NOT NULL OR accepted_at IS NOT NULL OR declined_at IS NOT NULL;

-- Keep an encrypted copy of the delivery code so the shipper can see it and
-- send it to the receiver. The hash stays the only value used for verification.

ALTER TABLE deliveries
  ADD COLUMN delivery_code_cipher text;

-- Route service options: a provider sets up a route once, then attaches the
-- speeds, prices, delivery windows and booking cutoffs offered on it.

ALTER TABLE pricing_zone_rates
  ADD COLUMN max_weight_kg numeric(10,2),
  ADD COLUMN max_length_cm numeric(10,2),
  ADD COLUMN max_width_cm numeric(10,2),
  ADD COLUMN max_height_cm numeric(10,2),
  ADD COLUMN restricted_items text[] NOT NULL DEFAULT '{}',
  ADD COLUMN capacity_per_day integer NOT NULL DEFAULT 0;

CREATE TABLE route_service_options (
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

CREATE INDEX route_service_options_company_idx
  ON route_service_options (company_id, status);
CREATE INDEX route_service_options_route_idx
  ON route_service_options (route_id);

CREATE TRIGGER route_service_options_set_updated_at
BEFORE UPDATE ON route_service_options
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE deliveries
  ADD COLUMN service_option_id uuid REFERENCES route_service_options (id) ON DELETE SET NULL,
  ADD COLUMN service_speed text,
  ADD COLUMN service_delivery_hours numeric(6,2),
  ADD COLUMN service_cutoff_time text,
  ADD COLUMN service_mode text,
  ADD COLUMN pickup_instructions text,
  ADD COLUMN dropoff_branch_id uuid REFERENCES branches (id) ON DELETE SET NULL,
  ADD COLUMN dropoff_branch_address text;

ALTER TABLE deliveries DROP CONSTRAINT deliveries_delivery_speed_check;
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_delivery_speed_check
    CHECK (delivery_speed IN ('instant', 'standard', 'express', 'same_day'));
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_service_mode_check
    CHECK (service_mode IS NULL OR service_mode IN ('pickup', 'dropoff'));

-- Platform commission settings and founding partner providers.
CREATE TABLE IF NOT EXISTS platform_settings (
  id boolean PRIMARY KEY DEFAULT true CHECK (id),
  platform_commission_bps integer NOT NULL DEFAULT 0
    CHECK (platform_commission_bps BETWEEN 0 AND 10000),
  founding_partner_commission_bps integer NOT NULL DEFAULT 0
    CHECK (founding_partner_commission_bps BETWEEN 0 AND 10000),
  founding_partner_months integer NOT NULL DEFAULT 0
    CHECK (founding_partner_months BETWEEN 0 AND 120),
  updated_at timestamptz NOT NULL DEFAULT now(),
  updated_by uuid REFERENCES users (id) ON DELETE SET NULL
);

ALTER TABLE companies
  ADD COLUMN IF NOT EXISTS founding_partner boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS founding_partner_until timestamptz;

-- Reasons a provider declines a booking request.
ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS declined_reason text;

-- Optional pricing controls on directional routes (migration 000054).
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

-- Pricing engine settings and booking price snapshots (migration 000055).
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

-- Partner carriers phase 1 foundation (migration 000056).
CREATE TABLE company_partners (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id          uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  name                text NOT NULL,
  partner_type        text NOT NULL
                      CHECK (partner_type IN ('interstate_carrier', 'destination_courier', 'motor_park', 'own_fleet')),
  contact_person      text NOT NULL DEFAULT '',
  contact_phone       text NOT NULL DEFAULT '',
  cities_served       text[] NOT NULL DEFAULT '{}',
  handover_address    text NOT NULL DEFAULT '',
  handover_hours      text NOT NULL DEFAULT '',
  notes               text NOT NULL DEFAULT '',
  verification_status text NOT NULL DEFAULT 'unverified'
                      CHECK (verification_status IN ('unverified', 'verified')),
  status              text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
  created_by          uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX company_partners_company_idx
  ON company_partners (company_id, status, name);

CREATE TRIGGER company_partners_set_updated_at
BEFORE UPDATE ON company_partners
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE route_legs (
  id                       uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id               uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  route_id                 uuid NOT NULL REFERENCES pricing_zone_rates (id) ON DELETE CASCADE,
  sequence                 integer NOT NULL CHECK (sequence >= 1),
  operator_type            text NOT NULL CHECK (operator_type IN ('self', 'partner')),
  partner_id               uuid REFERENCES company_partners (id) ON DELETE RESTRICT,
  from_geo_zone_id         uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  from_label               text NOT NULL DEFAULT '',
  to_geo_zone_id           uuid REFERENCES geo_zones (id) ON DELETE SET NULL,
  to_label                 text NOT NULL DEFAULT '',
  agreed_cost_minor        bigint NOT NULL DEFAULT 0 CHECK (agreed_cost_minor >= 0),
  estimated_duration_hours numeric(6,2) NOT NULL DEFAULT 0 CHECK (estimated_duration_hours >= 0),
  handover_buffer_hours    numeric(6,2) NOT NULL DEFAULT 0 CHECK (handover_buffer_hours >= 0),
  tracking_mode            text NOT NULL DEFAULT 'provider_reported'
                           CHECK (tracking_mode IN ('reference_only', 'provider_reported')),
  pickup_address           text NOT NULL DEFAULT '',
  pickup_hours             text NOT NULL DEFAULT '',
  created_at               timestamptz NOT NULL DEFAULT now(),
  updated_at               timestamptz NOT NULL DEFAULT now(),
  UNIQUE (route_id, sequence),
  CHECK ((operator_type = 'partner' AND partner_id IS NOT NULL) OR (operator_type = 'self' AND partner_id IS NULL))
);

CREATE INDEX route_legs_company_route_idx
  ON route_legs (company_id, route_id, sequence);

CREATE TRIGGER route_legs_set_updated_at
BEFORE UPDATE ON route_legs
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE delivery_legs (
  id                         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id                uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id                 uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  sequence                   integer NOT NULL CHECK (sequence >= 1),
  operator_type              text NOT NULL CHECK (operator_type IN ('self', 'partner')),
  partner_id                 uuid REFERENCES company_partners (id) ON DELETE SET NULL,
  operator_name              text NOT NULL DEFAULT '',
  from_label                 text NOT NULL DEFAULT '',
  to_label                   text NOT NULL DEFAULT '',
  agreed_cost_minor          bigint NOT NULL DEFAULT 0 CHECK (agreed_cost_minor >= 0),
  estimated_duration_hours   numeric(6,2) NOT NULL DEFAULT 0 CHECK (estimated_duration_hours >= 0),
  handover_buffer_hours      numeric(6,2) NOT NULL DEFAULT 0 CHECK (handover_buffer_hours >= 0),
  tracking_mode              text NOT NULL DEFAULT 'provider_reported'
                             CHECK (tracking_mode IN ('reference_only', 'provider_reported')),
  pickup_address             text NOT NULL DEFAULT '',
  pickup_hours               text NOT NULL DEFAULT '',
  status                     text NOT NULL DEFAULT 'pending'
                             CHECK (status IN (
                               'pending', 'assigned', 'picked_up', 'in_transit',
                               'arrived_at_hub', 'out_for_delivery', 'ready_for_collection',
                               'delivered', 'exception', 'delivery_failed', 'returned', 'cancelled'
                             )),
  is_current                 boolean NOT NULL DEFAULT false,
  started_at                 timestamptz,
  expected_by                timestamptz,
  completed_at               timestamptz,
  reporting_stale_flagged_at timestamptz,
  reporting_escalated_at     timestamptz,
  created_at                 timestamptz NOT NULL DEFAULT now(),
  updated_at                 timestamptz NOT NULL DEFAULT now(),
  UNIQUE (delivery_id, sequence)
);

CREATE UNIQUE INDEX delivery_legs_current_unique
  ON delivery_legs (delivery_id) WHERE is_current;
CREATE INDEX delivery_legs_company_idx
  ON delivery_legs (company_id, delivery_id, sequence);
CREATE INDEX delivery_legs_stale_idx
  ON delivery_legs (expected_by)
  WHERE is_current AND reporting_stale_flagged_at IS NULL AND completed_at IS NULL;

CREATE TRIGGER delivery_legs_set_updated_at
BEFORE UPDATE ON delivery_legs
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE leg_handovers (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id          uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id           uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  from_leg_id          uuid NOT NULL REFERENCES delivery_legs (id) ON DELETE CASCADE,
  to_leg_id            uuid NOT NULL REFERENCES delivery_legs (id) ON DELETE CASCADE,
  from_operator_name   text NOT NULL DEFAULT '',
  to_operator_name     text NOT NULL DEFAULT '',
  handed_over_at       timestamptz NOT NULL DEFAULT now(),
  location             text NOT NULL DEFAULT '',
  waybill_reference    text NOT NULL DEFAULT '',
  partner_tracking_url text NOT NULL DEFAULT '',
  proof_file_id        uuid,
  recorded_by          uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at           timestamptz NOT NULL DEFAULT now(),
  UNIQUE (delivery_id, to_leg_id)
);

CREATE INDEX leg_handovers_delivery_idx
  ON leg_handovers (delivery_id, created_at);

ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS is_multi_leg boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS final_delivery_mode text
    CHECK (final_delivery_mode IS NULL OR final_delivery_mode IN ('doorstep', 'pickup_point')),
  ADD COLUMN IF NOT EXISTS pickup_point_snapshot jsonb,
  ADD COLUMN IF NOT EXISTS current_leg_id uuid REFERENCES delivery_legs (id) ON DELETE SET NULL;

ALTER TABLE delivery_timeline_events
  ADD COLUMN IF NOT EXISTS leg_id uuid REFERENCES delivery_legs (id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS source text NOT NULL DEFAULT 'provider'
    CHECK (source IN ('provider', 'partner', 'system', 'customer')),
  ADD COLUMN IF NOT EXISTS custodian_name text,
  ADD COLUMN IF NOT EXISTS proof_file_id uuid,
  ADD COLUMN IF NOT EXISTS waybill_reference text,
  ADD COLUMN IF NOT EXISTS tracking_url text;

CREATE INDEX delivery_timeline_leg_idx
  ON delivery_timeline_events (leg_id, created_at) WHERE leg_id IS NOT NULL;

ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_status_check;
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_status_check
  CHECK (status IN (
    'requested', 'created', 'assigned', 'picked_up', 'in_transit',
    'out_for_delivery', 'delivered', 'delivery_failed', 'returned', 'cancelled',
    'arrived_at_hub', 'ready_for_collection', 'exception'
  ));

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS partner_carriers_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS partner_stale_grace_hours integer NOT NULL DEFAULT 4
    CHECK (partner_stale_grace_hours >= 0);

ALTER TABLE companies
  ADD COLUMN IF NOT EXISTS partner_carriers_enabled boolean NOT NULL DEFAULT false;


CREATE TABLE IF NOT EXISTS shipment_notification_log (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  milestone text NOT NULL
    CHECK (milestone IN (
      'picked_up', 'handed_to_partner', 'arrived_destination',
      'out_for_delivery', 'ready_for_collection', 'delivered'
    )),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (delivery_id, milestone)
);

CREATE INDEX IF NOT EXISTS shipment_notification_log_delivery_idx
  ON shipment_notification_log (delivery_id);

-- Phase 3: manual settlement ledger, leg exceptions and optional partner links.

CREATE TABLE IF NOT EXISTS leg_settlements (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  leg_id uuid NOT NULL REFERENCES delivery_legs (id) ON DELETE CASCADE,
  partner_id uuid REFERENCES company_partners (id) ON DELETE SET NULL,
  amount_minor integer NOT NULL CHECK (amount_minor >= 0),
  status text NOT NULL DEFAULT 'owed' CHECK (status IN ('owed', 'paid', 'disputed')),
  is_adjustment boolean NOT NULL DEFAULT false,
  note text NOT NULL DEFAULT '',
  marked_by uuid REFERENCES users (id) ON DELETE SET NULL,
  marked_at timestamptz,
  paid_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS leg_settlements_primary_leg_idx
  ON leg_settlements (leg_id) WHERE NOT is_adjustment;

CREATE INDEX IF NOT EXISTS leg_settlements_company_idx
  ON leg_settlements (company_id, status, created_at DESC);

CREATE TABLE IF NOT EXISTS leg_exceptions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  leg_id uuid NOT NULL REFERENCES delivery_legs (id) ON DELETE CASCADE,
  custodian_name text NOT NULL DEFAULT '',
  exception_type text NOT NULL
    CHECK (exception_type IN ('delay', 'damage', 'loss', 'failed_delivery', 'return')),
  note text NOT NULL DEFAULT '',
  photo_file_ids uuid[] NOT NULL DEFAULT '{}',
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved')),
  fee_minor integer NOT NULL DEFAULT 0 CHECK (fee_minor >= 0),
  reported_by uuid REFERENCES users (id) ON DELETE SET NULL,
  resolved_by uuid REFERENCES users (id) ON DELETE SET NULL,
  resolved_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS leg_exceptions_delivery_idx
  ON leg_exceptions (delivery_id, created_at DESC);

CREATE INDEX IF NOT EXISTS leg_exceptions_company_idx
  ON leg_exceptions (company_id, status);

CREATE TABLE IF NOT EXISTS partner_leg_links (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  leg_id uuid NOT NULL UNIQUE REFERENCES delivery_legs (id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz,
  used_at timestamptz,
  received_at timestamptz,
  delivered_at timestamptz,
  can_report text[] NOT NULL DEFAULT ARRAY['received', 'delivered']::text[],
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS partner_leg_links_delivery_idx
  ON partner_leg_links (delivery_id);

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS turnstile_enabled boolean NOT NULL DEFAULT true;

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS provider_login_otp_enabled boolean NOT NULL DEFAULT true;

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS customer_booking_account_required boolean NOT NULL DEFAULT true;
-- Shipment-specific ephemeral chat. One conversation per shipment (delivery),
-- kept separate from BOL's general support chat. History stays with the
-- shipment record and is never deleted automatically.

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS shipment_chat_grace_hours integer NOT NULL DEFAULT 24
    CHECK (shipment_chat_grace_hours BETWEEN 0 AND 720);

CREATE TABLE shipment_conversations (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id   uuid NOT NULL UNIQUE REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id    uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  customer_id   uuid REFERENCES users (id) ON DELETE SET NULL,
  status        text NOT NULL DEFAULT 'open'
                CHECK (status IN ('open', 'grace', 'read_only')),
  closed_at     timestamptz,
  read_only_at  timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX shipment_conversations_company_idx ON shipment_conversations (company_id, updated_at DESC);
CREATE INDEX shipment_conversations_customer_idx ON shipment_conversations (customer_id, updated_at DESC);

CREATE TABLE shipment_messages (
  id                       uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id          uuid NOT NULL REFERENCES shipment_conversations (id) ON DELETE CASCADE,
  sender_user_id           uuid REFERENCES users (id) ON DELETE SET NULL,
  sender_driver_id         uuid REFERENCES driver_profiles (id) ON DELETE SET NULL,
  sender_role              text NOT NULL CHECK (sender_role IN ('customer', 'provider', 'driver', 'support')),
  body                     text NOT NULL DEFAULT '',
  attachment_url           text,
  attachment_name          text,
  attachment_content_type  text,
  attachment_size_bytes    bigint,
  created_at               timestamptz NOT NULL DEFAULT now(),
  CHECK (length(btrim(body)) > 0 OR attachment_url IS NOT NULL),
  CHECK (
    (sender_role = 'driver' AND sender_driver_id IS NOT NULL)
    OR (sender_role <> 'driver' AND sender_user_id IS NOT NULL)
  )
);

CREATE INDEX shipment_messages_conversation_created_idx
  ON shipment_messages (conversation_id, created_at, id);

CREATE TABLE shipment_message_reads (
  message_id  uuid NOT NULL REFERENCES shipment_messages (id) ON DELETE CASCADE,
  user_id     uuid REFERENCES users (id) ON DELETE CASCADE,
  driver_id   uuid REFERENCES driver_profiles (id) ON DELETE CASCADE,
  read_at     timestamptz NOT NULL DEFAULT now(),
  CHECK ((user_id IS NOT NULL) <> (driver_id IS NOT NULL))
);

CREATE UNIQUE INDEX shipment_message_reads_user_idx
  ON shipment_message_reads (message_id, user_id) WHERE user_id IS NOT NULL;
CREATE UNIQUE INDEX shipment_message_reads_driver_idx
  ON shipment_message_reads (message_id, driver_id) WHERE driver_id IS NOT NULL;

-- Create the conversation once a shipment is confirmed (provider accepted the
-- booking, or the shipment moved to an active state with a customer account).
CREATE OR REPLACE FUNCTION shipment_chat_ensure_conversation() RETURNS trigger AS $$
BEGIN
  IF NEW.customer_id IS NOT NULL
     AND (NEW.request_status IN ('awaiting_payment', 'confirmed')
          OR NEW.status IN ('assigned', 'picked_up', 'in_transit', 'out_for_delivery')) THEN
    INSERT INTO shipment_conversations (delivery_id, company_id, customer_id)
    VALUES (NEW.id, NEW.company_id, NEW.customer_id)
    ON CONFLICT (delivery_id) DO UPDATE
      SET customer_id = EXCLUDED.customer_id,
          updated_at = now()
    WHERE shipment_conversations.customer_id IS DISTINCT FROM EXCLUDED.customer_id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS deliveries_shipment_chat_open ON deliveries;
CREATE TRIGGER deliveries_shipment_chat_open
AFTER INSERT OR UPDATE OF request_status, status, customer_id ON deliveries
FOR EACH ROW EXECUTE FUNCTION shipment_chat_ensure_conversation();

-- Close the conversation when the shipment is delivered or cancelled. Messages
-- stay writable for the grace period, then the conversation becomes read-only.
CREATE OR REPLACE FUNCTION shipment_chat_sync_closed() RETURNS trigger AS $$
DECLARE
  grace_hours integer;
BEGIN
  IF NEW.status IN ('delivered', 'cancelled', 'delivery_failed', 'returned') THEN
    SELECT COALESCE(shipment_chat_grace_hours, 24) INTO grace_hours
      FROM platform_settings WHERE id = true;
    IF grace_hours IS NULL THEN
      grace_hours := 24;
    END IF;
    UPDATE shipment_conversations
    SET status = CASE
          WHEN read_only_at IS NOT NULL AND read_only_at <= now() THEN 'read_only'
          ELSE 'grace'
        END,
        closed_at = COALESCE(closed_at, now()),
        read_only_at = COALESCE(read_only_at, now() + make_interval(hours => grace_hours)),
        updated_at = now()
    WHERE delivery_id = NEW.id;
  ELSIF OLD.status IN ('delivered', 'cancelled', 'delivery_failed', 'returned')
        AND NEW.status NOT IN ('delivered', 'cancelled', 'delivery_failed', 'returned') THEN
    UPDATE shipment_conversations
    SET status = 'open', closed_at = NULL, read_only_at = NULL, updated_at = now()
    WHERE delivery_id = NEW.id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS deliveries_shipment_chat_close ON deliveries;
CREATE TRIGGER deliveries_shipment_chat_close
AFTER UPDATE OF status ON deliveries
FOR EACH ROW EXECUTE FUNCTION shipment_chat_sync_closed();
-- Administrative controls and dispute resolution for shipment chat.
-- Staff can flag messages or conversations, and every staff action and view
-- is recorded in an audit trail. Messages are append-only evidence.

CREATE TABLE shipment_chat_flags (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id   uuid NOT NULL REFERENCES shipment_conversations (id) ON DELETE CASCADE,
  delivery_id       uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  message_id        uuid REFERENCES shipment_messages (id) ON DELETE CASCADE,
  category          text NOT NULL DEFAULT 'other'
                    CHECK (category IN ('delivery_issue', 'cancellation', 'payment', 'complaint', 'abuse', 'other')),
  note              text NOT NULL DEFAULT '',
  status            text NOT NULL DEFAULT 'open'
                    CHECK (status IN ('open', 'resolved', 'dismissed')),
  flagged_by        uuid REFERENCES users (id) ON DELETE SET NULL,
  flagged_by_name   text NOT NULL DEFAULT '',
  flagged_by_role   text NOT NULL DEFAULT '',
  resolved_by       uuid REFERENCES users (id) ON DELETE SET NULL,
  resolved_by_name  text NOT NULL DEFAULT '',
  resolution_note   text NOT NULL DEFAULT '',
  resolved_at       timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX shipment_chat_flags_open_message_idx
  ON shipment_chat_flags (message_id) WHERE message_id IS NOT NULL AND status = 'open';
CREATE UNIQUE INDEX shipment_chat_flags_open_conversation_idx
  ON shipment_chat_flags (delivery_id) WHERE message_id IS NULL AND status = 'open';
CREATE INDEX shipment_chat_flags_delivery_idx
  ON shipment_chat_flags (delivery_id, created_at DESC);
CREATE INDEX shipment_chat_flags_status_idx
  ON shipment_chat_flags (status, created_at DESC);

CREATE TABLE shipment_chat_admin_events (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id       uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  conversation_id   uuid REFERENCES shipment_conversations (id) ON DELETE CASCADE,
  message_id        uuid REFERENCES shipment_messages (id) ON DELETE CASCADE,
  flag_id           uuid REFERENCES shipment_chat_flags (id) ON DELETE CASCADE,
  actor_user_id     uuid,
  actor_name        text NOT NULL DEFAULT '',
  actor_email       text NOT NULL DEFAULT '',
  actor_role        text NOT NULL DEFAULT '',
  action            text NOT NULL
                    CHECK (action IN (
                      'viewed', 'message_sent', 'flagged_message', 'flagged_conversation',
                      'flag_resolved', 'flag_dismissed', 'flag_reopened'
                    )),
  note              text NOT NULL DEFAULT '',
  metadata          jsonb NOT NULL DEFAULT '{}'::jsonb,
  ip                text NOT NULL DEFAULT '',
  user_agent        text NOT NULL DEFAULT '',
  created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX shipment_chat_admin_events_delivery_idx
  ON shipment_chat_admin_events (delivery_id, created_at DESC);
CREATE INDEX shipment_chat_admin_events_actor_idx
  ON shipment_chat_admin_events (actor_user_id, created_at DESC);

-- Dispute evidence must not change. Messages cannot be edited at all. A row may
-- only be deleted when its parent conversation is already gone (cascade from a
-- deleted shipment or account). The same rule applies to conversations.
CREATE OR REPLACE FUNCTION shipment_chat_messages_immutable() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'shipment messages are append-only and cannot be edited';
  END IF;
  IF TG_OP = 'DELETE' THEN
    IF EXISTS (SELECT 1 FROM shipment_conversations WHERE id = OLD.conversation_id) THEN
      RAISE EXCEPTION 'shipment messages cannot be deleted while the conversation exists';
    END IF;
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_messages_immutable ON shipment_messages;
CREATE TRIGGER shipment_messages_immutable
BEFORE UPDATE OR DELETE ON shipment_messages
FOR EACH ROW EXECUTE FUNCTION shipment_chat_messages_immutable();

CREATE OR REPLACE FUNCTION shipment_chat_conversations_protected() RETURNS trigger AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM deliveries WHERE id = OLD.delivery_id) THEN
    RAISE EXCEPTION 'shipment conversations cannot be deleted while the shipment exists';
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_conversations_protected ON shipment_conversations;
CREATE TRIGGER shipment_conversations_protected
BEFORE DELETE ON shipment_conversations
FOR EACH ROW EXECUTE FUNCTION shipment_chat_conversations_protected();

-- Read receipts are evidence too: no edits, and no deletes unless the message is
-- already gone.
CREATE OR REPLACE FUNCTION shipment_chat_reads_protected() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'shipment read receipts cannot be edited';
  END IF;
  IF TG_OP = 'DELETE' THEN
    IF EXISTS (SELECT 1 FROM shipment_messages WHERE id = OLD.message_id) THEN
      RAISE EXCEPTION 'shipment read receipts cannot be deleted while the message exists';
    END IF;
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_message_reads_protected ON shipment_message_reads;
CREATE TRIGGER shipment_message_reads_protected
BEFORE UPDATE OR DELETE ON shipment_message_reads
FOR EACH ROW EXECUTE FUNCTION shipment_chat_reads_protected();

-- Admin events are append-only audit records. They may only be removed by a
-- cascade when the shipment itself is gone.
CREATE OR REPLACE FUNCTION shipment_chat_admin_events_immutable() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'shipment chat admin events cannot be changed';
  END IF;
  IF TG_OP = 'DELETE' THEN
    IF EXISTS (SELECT 1 FROM deliveries WHERE id = OLD.delivery_id) THEN
      RAISE EXCEPTION 'shipment chat admin events cannot be deleted while the shipment exists';
    END IF;
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_chat_admin_events_immutable ON shipment_chat_admin_events;
CREATE TRIGGER shipment_chat_admin_events_immutable
BEFORE UPDATE OR DELETE ON shipment_chat_admin_events
FOR EACH ROW EXECUTE FUNCTION shipment_chat_admin_events_immutable();

-- Flags may change status, but their core evidence fields stay fixed.
CREATE OR REPLACE FUNCTION shipment_chat_flags_protected() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF NEW.conversation_id IS DISTINCT FROM OLD.conversation_id
       OR NEW.delivery_id IS DISTINCT FROM OLD.delivery_id
       OR NEW.message_id IS DISTINCT FROM OLD.message_id
       OR NEW.category IS DISTINCT FROM OLD.category
       OR NEW.note IS DISTINCT FROM OLD.note
       OR NEW.flagged_by IS DISTINCT FROM OLD.flagged_by
       OR NEW.flagged_by_name IS DISTINCT FROM OLD.flagged_by_name
       OR NEW.flagged_by_role IS DISTINCT FROM OLD.flagged_by_role
       OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
      RAISE EXCEPTION 'shipment chat flag details cannot be changed';
    END IF;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_chat_flags_protected ON shipment_chat_flags;
CREATE TRIGGER shipment_chat_flags_protected
BEFORE UPDATE ON shipment_chat_flags
FOR EACH ROW EXECUTE FUNCTION shipment_chat_flags_protected();

-- Admin access and actions also go to the global audit log when possible.
-- Homepage founding partners section. Admins can turn the public section on or
-- off with platform_settings.show_founding_partners.
ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS show_founding_partners boolean NOT NULL DEFAULT true;

CREATE INDEX IF NOT EXISTS companies_founding_partners_active_idx
  ON companies (id)
  WHERE founding_partner = true AND deleted_at IS NULL AND status = 'verified';
-- Testimonials shown on the homepage. Admins create, edit, hide and delete
-- them, and can turn the whole section on or off.

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS show_testimonials boolean NOT NULL DEFAULT true;

CREATE TABLE testimonials (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name         text NOT NULL CHECK (length(btrim(name)) > 0),
  user_type    text NOT NULL CHECK (user_type IN ('shipper', 'partner')),
  rating       smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
  body         text NOT NULL CHECK (length(btrim(body)) > 0),
  published    boolean NOT NULL DEFAULT true,
  sort_order   integer NOT NULL DEFAULT 0,
  created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
  updated_by   uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX testimonials_order_idx ON testimonials (published, sort_order, created_at DESC);

CREATE TRIGGER testimonials_set_updated_at
BEFORE UPDATE ON testimonials
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
-- Partnership enquiries from the public partnerships page. Admins review
-- them in the admin dashboard and move them through new -> in_review -> closed.
CREATE TABLE partnership_enquiries (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  organisation_name  text NOT NULL CHECK (length(btrim(organisation_name)) BETWEEN 2 AND 160),
  contact_name       text NOT NULL CHECK (length(btrim(contact_name)) BETWEEN 2 AND 120),
  business_email     citext NOT NULL,
  phone              text NOT NULL,
  organisation_type  text NOT NULL CHECK (organisation_type IN (
                       'company', 'association', 'government', 'ngo',
                       'education', 'media', 'technology', 'other'
                     )),
  website            text,
  partnership_category text NOT NULL CHECK (partnership_category IN (
                       'ecommerce_retail', 'business_associations', 'logistics_infrastructure',
                       'financial_insurance', 'technology', 'institutional', 'media_marketing'
                     )),
  message            text NOT NULL CHECK (length(btrim(message)) BETWEEN 20 AND 3000),
  status             text NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_review', 'closed')),
  admin_note         text NOT NULL DEFAULT '',
  ip                 text NOT NULL DEFAULT '',
  user_agent         text NOT NULL DEFAULT '',
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX partnership_enquiries_status_idx ON partnership_enquiries (status, created_at DESC);
CREATE INDEX partnership_enquiries_created_idx ON partnership_enquiries (created_at DESC);

CREATE TRIGGER partnership_enquiries_set_updated_at
BEFORE UPDATE ON partnership_enquiries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE marketplace_search_options (
  option_reference     text PRIMARY KEY,
  search_id            uuid NOT NULL REFERENCES marketplace_search_logs (id) ON DELETE CASCADE,
  company_id           uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  route_id             uuid REFERENCES pricing_zone_rates (id) ON DELETE SET NULL,
  handover_method      text NOT NULL CHECK (handover_method IN ('rider_pickup', 'hub_dropoff')),
  service_level        text NOT NULL CHECK (service_level IN ('standard', 'same_day', 'instant')),
  facility_id          uuid REFERENCES branches (id) ON DELETE SET NULL,
  total_price_minor    bigint NOT NULL CHECK (total_price_minor >= 0),
  quote_snapshot       jsonb NOT NULL,
  package_snapshot     jsonb NOT NULL,
  location_snapshot    jsonb NOT NULL DEFAULT '{}'::jsonb,
  expires_at           timestamptz NOT NULL,
  created_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX marketplace_search_options_search_idx ON marketplace_search_options (search_id);
CREATE INDEX marketplace_search_options_expiry_idx ON marketplace_search_options (expires_at);
CREATE INDEX marketplace_search_options_company_idx ON marketplace_search_options (company_id, created_at DESC);

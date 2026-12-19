-- Partner carriers, phase 1 foundation.
--
-- Providers keep a private directory of partner carriers, attach explicit
-- legs to an existing directional route, and snapshot those legs onto a
-- shipment at booking time. Existing routes, quotes, prices and timeline rows
-- keep their meaning.

CREATE TABLE IF NOT EXISTS company_partners (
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

CREATE INDEX IF NOT EXISTS company_partners_company_idx
  ON company_partners (company_id, status, name);

DROP TRIGGER IF EXISTS company_partners_set_updated_at ON company_partners;
CREATE TRIGGER company_partners_set_updated_at
BEFORE UPDATE ON company_partners
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Explicit legs of a multi-leg route. A route with no rows here is a normal
-- single-leg route and behaves exactly as before. Pickup columns override the
-- final-leg collection address; when blank the partner's handover address is
-- used.
CREATE TABLE IF NOT EXISTS route_legs (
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

CREATE INDEX IF NOT EXISTS route_legs_company_route_idx
  ON route_legs (company_id, route_id, sequence);

DROP TRIGGER IF EXISTS route_legs_set_updated_at ON route_legs;
CREATE TRIGGER route_legs_set_updated_at
BEFORE UPDATE ON route_legs
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Immutable copy of the legs for one shipment. Route, partner and cost edits
-- later never rewrite these rows.
CREATE TABLE IF NOT EXISTS delivery_legs (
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

CREATE UNIQUE INDEX IF NOT EXISTS delivery_legs_current_unique
  ON delivery_legs (delivery_id) WHERE is_current;
CREATE INDEX IF NOT EXISTS delivery_legs_company_idx
  ON delivery_legs (company_id, delivery_id, sequence);
CREATE INDEX IF NOT EXISTS delivery_legs_stale_idx
  ON delivery_legs (expected_by)
  WHERE is_current AND reporting_stale_flagged_at IS NULL AND completed_at IS NULL;

DROP TRIGGER IF EXISTS delivery_legs_set_updated_at ON delivery_legs;
CREATE TRIGGER delivery_legs_set_updated_at
BEFORE UPDATE ON delivery_legs
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Custody transfer record between two consecutive legs.
CREATE TABLE IF NOT EXISTS leg_handovers (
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

CREATE INDEX IF NOT EXISTS leg_handovers_delivery_idx
  ON leg_handovers (delivery_id, created_at);

-- Shipment-level preference and current custodian pointer.
ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS is_multi_leg boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS final_delivery_mode text
    CHECK (final_delivery_mode IS NULL OR final_delivery_mode IN ('doorstep', 'pickup_point')),
  ADD COLUMN IF NOT EXISTS pickup_point_snapshot jsonb,
  ADD COLUMN IF NOT EXISTS current_leg_id uuid REFERENCES delivery_legs (id) ON DELETE SET NULL;

-- Timeline events gain leg, reporter and proof fields. Old readers select
-- only status, note and created_at and keep working.
ALTER TABLE delivery_timeline_events
  ADD COLUMN IF NOT EXISTS leg_id uuid REFERENCES delivery_legs (id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS source text NOT NULL DEFAULT 'provider'
    CHECK (source IN ('provider', 'partner', 'system', 'customer')),
  ADD COLUMN IF NOT EXISTS custodian_name text,
  ADD COLUMN IF NOT EXISTS proof_file_id uuid,
  ADD COLUMN IF NOT EXISTS waybill_reference text,
  ADD COLUMN IF NOT EXISTS tracking_url text;

CREATE INDEX IF NOT EXISTS delivery_timeline_leg_idx
  ON delivery_timeline_events (leg_id, created_at) WHERE leg_id IS NOT NULL;

-- Finer statuses used by multi-leg shipments. Existing rows keep their value.
ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_status_check;
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_status_check
  CHECK (status IN (
    'requested', 'created', 'assigned', 'picked_up', 'in_transit',
    'out_for_delivery', 'delivered', 'delivery_failed', 'returned', 'cancelled',
    'arrived_at_hub', 'ready_for_collection', 'exception'
  ));

-- Feature flag: platform default plus a per-company opt-in.
ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS partner_carriers_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS partner_stale_grace_hours integer NOT NULL DEFAULT 4
    CHECK (partner_stale_grace_hours >= 0);

ALTER TABLE companies
  ADD COLUMN IF NOT EXISTS partner_carriers_enabled boolean NOT NULL DEFAULT false;

-- Permissions for the partner directory.
INSERT INTO permissions (key, description) VALUES
  ('partners.view',   'View partner carriers'),
  ('partners.manage', 'Add, edit and deactivate partner carriers')
ON CONFLICT (key) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.key IN ('partners.view', 'partners.manage')
WHERE r.company_id IS NULL AND r.key IN ('owner', 'company_admin')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.key = 'partners.view'
WHERE r.company_id IS NULL AND r.key IN ('branch_manager', 'operations_staff', 'customer_service')
ON CONFLICT DO NOTHING;

-- Backfill: every existing shipment becomes a one-leg shipment operated by
-- the provider. Safe to rerun.
INSERT INTO delivery_legs (
  delivery_id, company_id, sequence, operator_type, partner_id, operator_name,
  agreed_cost_minor, tracking_mode, status, is_current, started_at, completed_at, created_at
)
SELECT
  d.id,
  d.company_id,
  1,
  'self',
  NULL,
  COALESCE(c.name, 'Provider'),
  0,
  'provider_reported',
  CASE
    WHEN d.status = 'created' THEN 'pending'
    WHEN d.status IN ('assigned') THEN 'assigned'
    WHEN d.status = 'picked_up' THEN 'picked_up'
    WHEN d.status = 'in_transit' THEN 'in_transit'
    WHEN d.status = 'out_for_delivery' THEN 'out_for_delivery'
    WHEN d.status = 'delivered' THEN 'delivered'
    WHEN d.status = 'delivery_failed' THEN 'delivery_failed'
    WHEN d.status = 'returned' THEN 'returned'
    WHEN d.status = 'cancelled' THEN 'cancelled'
    ELSE 'pending'
  END,
  d.status NOT IN ('delivered', 'cancelled', 'returned', 'delivery_failed'),
  CASE WHEN d.status NOT IN ('requested', 'created', 'cancelled')
    THEN COALESCE(d.accepted_at, d.created_at) ELSE NULL END,
  CASE WHEN d.status = 'delivered' THEN COALESCE(d.delivered_at, d.updated_at) ELSE NULL END,
  d.created_at
FROM deliveries d
JOIN companies c ON c.id = d.company_id
ON CONFLICT (delivery_id, sequence) DO NOTHING;

UPDATE deliveries d
SET current_leg_id = dl.id
FROM delivery_legs dl
WHERE dl.delivery_id = d.id
  AND dl.sequence = 1
  AND dl.is_current
  AND d.current_leg_id IS NULL;

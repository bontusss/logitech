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

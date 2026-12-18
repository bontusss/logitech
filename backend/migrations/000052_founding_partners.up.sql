-- Platform commission settings and founding partner providers.
-- The platform commission and founding partner terms are stored in one row
-- and can be changed from the admin dashboard.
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

INSERT INTO platform_settings (id) VALUES (true) ON CONFLICT (id) DO NOTHING;

ALTER TABLE companies
  ADD COLUMN IF NOT EXISTS founding_partner boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS founding_partner_until timestamptz;

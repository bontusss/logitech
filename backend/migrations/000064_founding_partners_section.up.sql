-- Homepage founding partners section. Admins can turn the public section on or
-- off with platform_settings.show_founding_partners.
ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS show_founding_partners boolean NOT NULL DEFAULT true;

CREATE INDEX IF NOT EXISTS companies_founding_partners_active_idx
  ON companies (id)
  WHERE founding_partner = true AND deleted_at IS NULL AND status = 'verified';

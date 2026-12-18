ALTER TABLE companies
  DROP COLUMN IF EXISTS founding_partner,
  DROP COLUMN IF EXISTS founding_partner_until;

DROP TABLE IF EXISTS platform_settings;

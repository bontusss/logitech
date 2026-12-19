-- Admin switch for Turnstile on auth pages.
ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS turnstile_enabled boolean NOT NULL DEFAULT true;

-- Admin switch for the emailed or authenticator login code providers must enter.
ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS provider_login_otp_enabled boolean NOT NULL DEFAULT true;

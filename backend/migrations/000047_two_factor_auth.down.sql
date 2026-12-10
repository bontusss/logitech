DROP TABLE IF EXISTS login_otp_challenges;

ALTER TABLE users
  DROP COLUMN IF EXISTS two_factor_prompt_dismissed_at,
  DROP COLUMN IF EXISTS totp_enabled_at,
  DROP COLUMN IF EXISTS totp_secret;

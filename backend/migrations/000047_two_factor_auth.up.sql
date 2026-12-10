-- Provider sign-in second factor: emailed one-time codes and optional TOTP.

ALTER TABLE users
  ADD COLUMN IF NOT EXISTS totp_secret text,
  ADD COLUMN IF NOT EXISTS totp_enabled_at timestamptz,
  ADD COLUMN IF NOT EXISTS two_factor_prompt_dismissed_at timestamptz;

CREATE TABLE IF NOT EXISTS login_otp_challenges (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  method       text NOT NULL CHECK (method IN ('email', 'totp')),
  code_hash    text NOT NULL DEFAULT '',
  attempts     int NOT NULL DEFAULT 0,
  expires_at   timestamptz NOT NULL,
  consumed_at  timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS login_otp_challenges_user_idx
  ON login_otp_challenges (user_id, created_at DESC);

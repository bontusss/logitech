-- One-time recovery codes for provider authenticator sign-in.

CREATE TABLE IF NOT EXISTS user_recovery_codes (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  code_hash  text NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS user_recovery_codes_hash_unique
  ON user_recovery_codes (user_id, code_hash);

CREATE INDEX IF NOT EXISTS user_recovery_codes_unused_idx
  ON user_recovery_codes (user_id) WHERE used_at IS NULL;

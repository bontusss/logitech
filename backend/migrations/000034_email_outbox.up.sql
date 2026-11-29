CREATE TABLE email_jobs (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind                 text NOT NULL,
  to_email             text NOT NULL,
  subject              text NOT NULL,
  body                 text NOT NULL,
  from_email           text NOT NULL,
  from_name            text NOT NULL,
  reply_to             text,
  status               text NOT NULL DEFAULT 'pending'
                       CHECK (status IN ('pending', 'processing', 'sent', 'delivered', 'failed')),
  attempts             smallint NOT NULL DEFAULT 0,
  max_attempts         smallint NOT NULL DEFAULT 6,
  next_attempt_at      timestamptz NOT NULL DEFAULT now(),
  lease_expires_at     timestamptz,
  idempotency_key      text NOT NULL UNIQUE,
  provider_message_id  text,
  last_error           text,
  sent_at              timestamptz,
  delivered_at         timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX email_jobs_due_idx ON email_jobs (status, next_attempt_at)
  WHERE status IN ('pending', 'processing');

CREATE INDEX email_jobs_created_idx ON email_jobs (created_at DESC);

CREATE INDEX email_jobs_status_idx ON email_jobs (status, created_at DESC);

CREATE INDEX email_jobs_provider_idx ON email_jobs (provider_message_id)
  WHERE provider_message_id IS NOT NULL;

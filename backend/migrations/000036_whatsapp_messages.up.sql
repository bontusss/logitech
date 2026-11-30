-- Outbound WhatsApp messages, keyed by the id the active provider returns.
-- Provider webhooks update delivery state on the matching row.
CREATE TABLE whatsapp_messages (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  provider            text NOT NULL CHECK (provider IN ('meta', 'waha')),
  provider_message_id text NOT NULL,
  recipient           text NOT NULL,
  template            text NOT NULL,
  status              text NOT NULL DEFAULT 'sent'
                      CHECK (status IN ('pending', 'sent', 'delivered', 'read', 'failed')),
  error_detail        text,
  sent_at             timestamptz NOT NULL DEFAULT now(),
  status_at           timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  UNIQUE (provider, provider_message_id)
);

CREATE INDEX whatsapp_messages_recipient_idx
  ON whatsapp_messages (recipient, created_at DESC);

CREATE INDEX whatsapp_messages_status_idx
  ON whatsapp_messages (provider, status, created_at DESC);

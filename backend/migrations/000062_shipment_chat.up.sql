-- Shipment-specific ephemeral chat. One conversation per shipment (delivery),
-- kept separate from BOL's general support chat. History stays with the
-- shipment record and is never deleted automatically.

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS shipment_chat_grace_hours integer NOT NULL DEFAULT 24
    CHECK (shipment_chat_grace_hours BETWEEN 0 AND 720);

CREATE TABLE shipment_conversations (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id   uuid NOT NULL UNIQUE REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id    uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  customer_id   uuid REFERENCES users (id) ON DELETE SET NULL,
  status        text NOT NULL DEFAULT 'open'
                CHECK (status IN ('open', 'grace', 'read_only')),
  closed_at     timestamptz,
  read_only_at  timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX shipment_conversations_company_idx ON shipment_conversations (company_id, updated_at DESC);
CREATE INDEX shipment_conversations_customer_idx ON shipment_conversations (customer_id, updated_at DESC);

CREATE TABLE shipment_messages (
  id                       uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id          uuid NOT NULL REFERENCES shipment_conversations (id) ON DELETE CASCADE,
  sender_user_id           uuid REFERENCES users (id) ON DELETE SET NULL,
  sender_driver_id         uuid REFERENCES driver_profiles (id) ON DELETE SET NULL,
  sender_role              text NOT NULL CHECK (sender_role IN ('customer', 'provider', 'driver', 'support')),
  body                     text NOT NULL DEFAULT '',
  attachment_url           text,
  attachment_name          text,
  attachment_content_type  text,
  attachment_size_bytes    bigint,
  created_at               timestamptz NOT NULL DEFAULT now(),
  CHECK (length(btrim(body)) > 0 OR attachment_url IS NOT NULL),
  CHECK (
    (sender_role = 'driver' AND sender_driver_id IS NOT NULL)
    OR (sender_role <> 'driver' AND sender_user_id IS NOT NULL)
  )
);

CREATE INDEX shipment_messages_conversation_created_idx
  ON shipment_messages (conversation_id, created_at, id);

CREATE TABLE shipment_message_reads (
  message_id  uuid NOT NULL REFERENCES shipment_messages (id) ON DELETE CASCADE,
  user_id     uuid REFERENCES users (id) ON DELETE CASCADE,
  driver_id   uuid REFERENCES driver_profiles (id) ON DELETE CASCADE,
  read_at     timestamptz NOT NULL DEFAULT now(),
  CHECK ((user_id IS NOT NULL) <> (driver_id IS NOT NULL))
);

CREATE UNIQUE INDEX shipment_message_reads_user_idx
  ON shipment_message_reads (message_id, user_id) WHERE user_id IS NOT NULL;
CREATE UNIQUE INDEX shipment_message_reads_driver_idx
  ON shipment_message_reads (message_id, driver_id) WHERE driver_id IS NOT NULL;

-- Create the conversation once a shipment is confirmed (provider accepted the
-- booking, or the shipment moved to an active state with a customer account).
CREATE OR REPLACE FUNCTION shipment_chat_ensure_conversation() RETURNS trigger AS $$
BEGIN
  IF NEW.customer_id IS NOT NULL
     AND (NEW.request_status IN ('awaiting_payment', 'confirmed')
          OR NEW.status IN ('assigned', 'picked_up', 'in_transit', 'out_for_delivery')) THEN
    INSERT INTO shipment_conversations (delivery_id, company_id, customer_id)
    VALUES (NEW.id, NEW.company_id, NEW.customer_id)
    ON CONFLICT (delivery_id) DO UPDATE
      SET customer_id = EXCLUDED.customer_id,
          updated_at = now()
    WHERE shipment_conversations.customer_id IS DISTINCT FROM EXCLUDED.customer_id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS deliveries_shipment_chat_open ON deliveries;
CREATE TRIGGER deliveries_shipment_chat_open
AFTER INSERT OR UPDATE OF request_status, status, customer_id ON deliveries
FOR EACH ROW EXECUTE FUNCTION shipment_chat_ensure_conversation();

-- Close the conversation when the shipment is delivered or cancelled. Messages
-- stay writable for the grace period, then the conversation becomes read-only.
CREATE OR REPLACE FUNCTION shipment_chat_sync_closed() RETURNS trigger AS $$
DECLARE
  grace_hours integer;
BEGIN
  IF NEW.status IN ('delivered', 'cancelled', 'delivery_failed', 'returned') THEN
    SELECT COALESCE(shipment_chat_grace_hours, 24) INTO grace_hours
      FROM platform_settings WHERE id = true;
    IF grace_hours IS NULL THEN
      grace_hours := 24;
    END IF;
    UPDATE shipment_conversations
    SET status = CASE
          WHEN read_only_at IS NOT NULL AND read_only_at <= now() THEN 'read_only'
          ELSE 'grace'
        END,
        closed_at = COALESCE(closed_at, now()),
        read_only_at = COALESCE(read_only_at, now() + make_interval(hours => grace_hours)),
        updated_at = now()
    WHERE delivery_id = NEW.id;
  ELSIF OLD.status IN ('delivered', 'cancelled', 'delivery_failed', 'returned')
        AND NEW.status NOT IN ('delivered', 'cancelled', 'delivery_failed', 'returned') THEN
    UPDATE shipment_conversations
    SET status = 'open', closed_at = NULL, read_only_at = NULL, updated_at = now()
    WHERE delivery_id = NEW.id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS deliveries_shipment_chat_close ON deliveries;
CREATE TRIGGER deliveries_shipment_chat_close
AFTER UPDATE OF status ON deliveries
FOR EACH ROW EXECUTE FUNCTION shipment_chat_sync_closed();

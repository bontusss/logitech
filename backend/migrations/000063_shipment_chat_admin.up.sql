-- Administrative controls and dispute resolution for shipment chat.
-- Staff can flag messages or conversations, and every staff action and view
-- is recorded in an audit trail. Messages are append-only evidence.

CREATE TABLE shipment_chat_flags (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  conversation_id   uuid NOT NULL REFERENCES shipment_conversations (id) ON DELETE CASCADE,
  delivery_id       uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  message_id        uuid REFERENCES shipment_messages (id) ON DELETE CASCADE,
  category          text NOT NULL DEFAULT 'other'
                    CHECK (category IN ('delivery_issue', 'cancellation', 'payment', 'complaint', 'abuse', 'other')),
  note              text NOT NULL DEFAULT '',
  status            text NOT NULL DEFAULT 'open'
                    CHECK (status IN ('open', 'resolved', 'dismissed')),
  flagged_by        uuid REFERENCES users (id) ON DELETE SET NULL,
  flagged_by_name   text NOT NULL DEFAULT '',
  flagged_by_role   text NOT NULL DEFAULT '',
  resolved_by       uuid REFERENCES users (id) ON DELETE SET NULL,
  resolved_by_name  text NOT NULL DEFAULT '',
  resolution_note   text NOT NULL DEFAULT '',
  resolved_at       timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX shipment_chat_flags_open_message_idx
  ON shipment_chat_flags (message_id) WHERE message_id IS NOT NULL AND status = 'open';
CREATE UNIQUE INDEX shipment_chat_flags_open_conversation_idx
  ON shipment_chat_flags (delivery_id) WHERE message_id IS NULL AND status = 'open';
CREATE INDEX shipment_chat_flags_delivery_idx
  ON shipment_chat_flags (delivery_id, created_at DESC);
CREATE INDEX shipment_chat_flags_status_idx
  ON shipment_chat_flags (status, created_at DESC);

CREATE TABLE shipment_chat_admin_events (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id       uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  conversation_id   uuid REFERENCES shipment_conversations (id) ON DELETE CASCADE,
  message_id        uuid REFERENCES shipment_messages (id) ON DELETE CASCADE,
  flag_id           uuid REFERENCES shipment_chat_flags (id) ON DELETE CASCADE,
  actor_user_id     uuid,
  actor_name        text NOT NULL DEFAULT '',
  actor_email       text NOT NULL DEFAULT '',
  actor_role        text NOT NULL DEFAULT '',
  action            text NOT NULL
                    CHECK (action IN (
                      'viewed', 'message_sent', 'flagged_message', 'flagged_conversation',
                      'flag_resolved', 'flag_dismissed', 'flag_reopened'
                    )),
  note              text NOT NULL DEFAULT '',
  metadata          jsonb NOT NULL DEFAULT '{}'::jsonb,
  ip                text NOT NULL DEFAULT '',
  user_agent        text NOT NULL DEFAULT '',
  created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX shipment_chat_admin_events_delivery_idx
  ON shipment_chat_admin_events (delivery_id, created_at DESC);
CREATE INDEX shipment_chat_admin_events_actor_idx
  ON shipment_chat_admin_events (actor_user_id, created_at DESC);

-- Dispute evidence must not change. Messages cannot be edited at all. A row may
-- only be deleted when its parent conversation is already gone (cascade from a
-- deleted shipment or account). The same rule applies to conversations.
CREATE OR REPLACE FUNCTION shipment_chat_messages_immutable() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'shipment messages are append-only and cannot be edited';
  END IF;
  IF TG_OP = 'DELETE' THEN
    IF EXISTS (SELECT 1 FROM shipment_conversations WHERE id = OLD.conversation_id) THEN
      RAISE EXCEPTION 'shipment messages cannot be deleted while the conversation exists';
    END IF;
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_messages_immutable ON shipment_messages;
CREATE TRIGGER shipment_messages_immutable
BEFORE UPDATE OR DELETE ON shipment_messages
FOR EACH ROW EXECUTE FUNCTION shipment_chat_messages_immutable();

CREATE OR REPLACE FUNCTION shipment_chat_conversations_protected() RETURNS trigger AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM deliveries WHERE id = OLD.delivery_id) THEN
    RAISE EXCEPTION 'shipment conversations cannot be deleted while the shipment exists';
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_conversations_protected ON shipment_conversations;
CREATE TRIGGER shipment_conversations_protected
BEFORE DELETE ON shipment_conversations
FOR EACH ROW EXECUTE FUNCTION shipment_chat_conversations_protected();

-- Read receipts are evidence too: no edits, and no deletes unless the message is
-- already gone.
CREATE OR REPLACE FUNCTION shipment_chat_reads_protected() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'shipment read receipts cannot be edited';
  END IF;
  IF TG_OP = 'DELETE' THEN
    IF EXISTS (SELECT 1 FROM shipment_messages WHERE id = OLD.message_id) THEN
      RAISE EXCEPTION 'shipment read receipts cannot be deleted while the message exists';
    END IF;
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_message_reads_protected ON shipment_message_reads;
CREATE TRIGGER shipment_message_reads_protected
BEFORE UPDATE OR DELETE ON shipment_message_reads
FOR EACH ROW EXECUTE FUNCTION shipment_chat_reads_protected();

-- Admin events are append-only audit records. They may only be removed by a
-- cascade when the shipment itself is gone.
CREATE OR REPLACE FUNCTION shipment_chat_admin_events_immutable() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'shipment chat admin events cannot be changed';
  END IF;
  IF TG_OP = 'DELETE' THEN
    IF EXISTS (SELECT 1 FROM deliveries WHERE id = OLD.delivery_id) THEN
      RAISE EXCEPTION 'shipment chat admin events cannot be deleted while the shipment exists';
    END IF;
  END IF;
  RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_chat_admin_events_immutable ON shipment_chat_admin_events;
CREATE TRIGGER shipment_chat_admin_events_immutable
BEFORE UPDATE OR DELETE ON shipment_chat_admin_events
FOR EACH ROW EXECUTE FUNCTION shipment_chat_admin_events_immutable();

-- Flags may change status, but their core evidence fields stay fixed.
CREATE OR REPLACE FUNCTION shipment_chat_flags_protected() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF NEW.conversation_id IS DISTINCT FROM OLD.conversation_id
       OR NEW.delivery_id IS DISTINCT FROM OLD.delivery_id
       OR NEW.message_id IS DISTINCT FROM OLD.message_id
       OR NEW.category IS DISTINCT FROM OLD.category
       OR NEW.note IS DISTINCT FROM OLD.note
       OR NEW.flagged_by IS DISTINCT FROM OLD.flagged_by
       OR NEW.flagged_by_name IS DISTINCT FROM OLD.flagged_by_name
       OR NEW.flagged_by_role IS DISTINCT FROM OLD.flagged_by_role
       OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
      RAISE EXCEPTION 'shipment chat flag details cannot be changed';
    END IF;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS shipment_chat_flags_protected ON shipment_chat_flags;
CREATE TRIGGER shipment_chat_flags_protected
BEFORE UPDATE ON shipment_chat_flags
FOR EACH ROW EXECUTE FUNCTION shipment_chat_flags_protected();

-- Admin access and actions also go to the global audit log when possible.

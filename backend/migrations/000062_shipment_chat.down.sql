DROP TRIGGER IF EXISTS deliveries_shipment_chat_close ON deliveries;
DROP FUNCTION IF EXISTS shipment_chat_sync_closed();
DROP TRIGGER IF EXISTS deliveries_shipment_chat_open ON deliveries;
DROP FUNCTION IF EXISTS shipment_chat_ensure_conversation();

DROP TABLE IF EXISTS shipment_message_reads;
DROP TABLE IF EXISTS shipment_messages;
DROP TABLE IF EXISTS shipment_conversations;

ALTER TABLE platform_settings
  DROP COLUMN IF EXISTS shipment_chat_grace_hours;

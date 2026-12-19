-- Phase 2 of partner carriers: one message per milestone per shipment.
-- The unique key is the dedupe guard for the final notification across legs.
CREATE TABLE IF NOT EXISTS shipment_notification_log (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  milestone text NOT NULL
    CHECK (milestone IN (
      'picked_up', 'handed_to_partner', 'arrived_destination',
      'out_for_delivery', 'ready_for_collection', 'delivered'
    )),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (delivery_id, milestone)
);

CREATE INDEX IF NOT EXISTS shipment_notification_log_delivery_idx
  ON shipment_notification_log (delivery_id);

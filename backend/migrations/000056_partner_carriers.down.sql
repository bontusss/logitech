-- Revert partner carriers phase 1 foundation. Existing deliveries keep their
-- data; only the new tables and columns are removed.

DROP INDEX IF EXISTS delivery_timeline_leg_idx;
ALTER TABLE delivery_timeline_events
  DROP COLUMN IF EXISTS tracking_url,
  DROP COLUMN IF EXISTS waybill_reference,
  DROP COLUMN IF EXISTS proof_file_id,
  DROP COLUMN IF EXISTS custodian_name,
  DROP COLUMN IF EXISTS source,
  DROP COLUMN IF EXISTS leg_id;

ALTER TABLE deliveries
  DROP COLUMN IF EXISTS current_leg_id,
  DROP COLUMN IF EXISTS pickup_point_snapshot,
  DROP COLUMN IF EXISTS final_delivery_mode,
  DROP COLUMN IF EXISTS is_multi_leg;

ALTER TABLE deliveries DROP CONSTRAINT IF EXISTS deliveries_status_check;
ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_status_check
  CHECK (status IN (
    'requested', 'created', 'assigned', 'picked_up', 'in_transit',
    'out_for_delivery', 'delivered', 'delivery_failed', 'returned', 'cancelled'
  ));

DROP TABLE IF EXISTS leg_handovers;
DROP TABLE IF EXISTS delivery_legs;
DROP TABLE IF EXISTS route_legs;
DROP TABLE IF EXISTS company_partners;

ALTER TABLE companies
  DROP COLUMN IF EXISTS partner_carriers_enabled;

ALTER TABLE platform_settings
  DROP COLUMN IF EXISTS partner_stale_grace_hours,
  DROP COLUMN IF EXISTS partner_carriers_enabled;

DELETE FROM role_permissions
WHERE permission_id IN (SELECT id FROM permissions WHERE key IN ('partners.view', 'partners.manage'));
DELETE FROM permissions WHERE key IN ('partners.view', 'partners.manage');

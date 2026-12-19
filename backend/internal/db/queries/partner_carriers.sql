-- Partner carriers directory, explicit multi-leg routes and shipment legs.

-- name: CreatePartner :one
INSERT INTO company_partners (
  company_id, name, partner_type, contact_person, contact_phone,
  cities_served, handover_address, handover_hours, notes, created_by
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetPartner :one
SELECT * FROM company_partners
WHERE id = $1 AND company_id = $2;

-- name: ListPartners :many
SELECT * FROM company_partners
WHERE company_id = $1
ORDER BY (status = 'active') DESC, name;

-- name: UpdatePartner :one
UPDATE company_partners
SET name = $3,
    partner_type = $4,
    contact_person = $5,
    contact_phone = $6,
    cities_served = $7,
    handover_address = $8,
    handover_hours = $9,
    notes = $10,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: SetPartnerStatus :one
UPDATE company_partners
SET status = $3, updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: ListPartnerNamesForCompany :many
SELECT id, name FROM company_partners WHERE company_id = $1;

-- name: ListRouteLegsByCompany :many
SELECT sqlc.embed(rl), COALESCE(p.name, '')::text AS partner_name
FROM route_legs rl
LEFT JOIN company_partners p ON p.id = rl.partner_id
WHERE rl.company_id = $1
ORDER BY rl.route_id, rl.sequence;

-- name: ListRouteLegsByRoute :many
SELECT sqlc.embed(rl), COALESCE(p.name, '')::text AS partner_name
FROM route_legs rl
LEFT JOIN company_partners p ON p.id = rl.partner_id
WHERE rl.company_id = $1 AND rl.route_id = $2
ORDER BY rl.sequence;

-- name: DeleteRouteLegsByRoute :exec
DELETE FROM route_legs WHERE route_id = $1 AND company_id = $2;

-- name: InsertRouteLeg :one
INSERT INTO route_legs (
  company_id, route_id, sequence, operator_type, partner_id,
  from_geo_zone_id, from_label, to_geo_zone_id, to_label,
  agreed_cost_minor, estimated_duration_hours, handover_buffer_hours,
  tracking_mode, pickup_address, pickup_hours
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
RETURNING *;

-- name: UpdateRouteEstimatedDeliveryHours :exec
UPDATE pricing_zone_rates
SET estimated_delivery_hours = $3, updated_at = now()
WHERE id = $1 AND company_id = $2;

-- name: InsertDeliveryLeg :one
INSERT INTO delivery_legs (
  delivery_id, company_id, sequence, operator_type, partner_id, operator_name,
  from_label, to_label, agreed_cost_minor, estimated_duration_hours,
  handover_buffer_hours, tracking_mode, pickup_address, pickup_hours
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
)
RETURNING *;

-- name: ListDeliveryLegs :many
SELECT * FROM delivery_legs
WHERE delivery_id = $1 AND company_id = $2
ORDER BY sequence;

-- name: GetDeliveryLeg :one
SELECT * FROM delivery_legs
WHERE id = $1 AND delivery_id = $2 AND company_id = $3;

-- name: ClearCurrentDeliveryLeg :exec
UPDATE delivery_legs
SET is_current = false, updated_at = now()
WHERE delivery_id = $1 AND company_id = $2 AND is_current;

-- name: MarkDeliveryLegCurrent :exec
UPDATE delivery_legs
SET is_current = true, updated_at = now()
WHERE id = $1 AND company_id = $2;

-- name: SetDeliveryCurrentLeg :exec
UPDATE deliveries
SET current_leg_id = $2, updated_at = now()
WHERE id = $1 AND company_id = $3;

-- name: MarkDeliveryMultiLeg :exec
UPDATE deliveries
SET is_multi_leg = $2, updated_at = now()
WHERE id = $1 AND company_id = $3;

-- name: StartDeliveryLeg :one
UPDATE delivery_legs
SET status = $3,
    started_at = COALESCE(started_at, now()),
    expected_by = COALESCE(expected_by, $4),
    reporting_stale_flagged_at = NULL,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: UpdateDeliveryLegStatus :one
UPDATE delivery_legs
SET status = $3,
    reporting_stale_flagged_at = NULL,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: CloseDeliveryLeg :one
UPDATE delivery_legs
SET is_current = false,
    completed_at = COALESCE(completed_at, now()),
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: GetServiceZoneGeoZone :one
SELECT geo_zone_id FROM service_zones
WHERE id = $1 AND company_id = $2;

-- name: CompleteDeliveryLeg :one
UPDATE delivery_legs
SET status = $3,
    completed_at = COALESCE(completed_at, now()),
    is_current = false,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: UpdateDeliveryLegOperator :one
UPDATE delivery_legs
SET operator_type = $3,
    partner_id = $4,
    operator_name = $5,
    agreed_cost_minor = $6,
    tracking_mode = $7,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: FlagStaleDeliveryLegs :many
UPDATE delivery_legs
SET reporting_stale_flagged_at = now(), updated_at = now()
WHERE is_current
  AND completed_at IS NULL
  AND reporting_stale_flagged_at IS NULL
  AND expected_by IS NOT NULL
  AND expected_by < now()
RETURNING *;

-- name: CreateLegHandover :one
INSERT INTO leg_handovers (
  delivery_id, company_id, from_leg_id, to_leg_id, from_operator_name,
  to_operator_name, handed_over_at, location, waybill_reference,
  partner_tracking_url, proof_file_id, recorded_by
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING *;

-- name: ListLegHandovers :many
SELECT * FROM leg_handovers
WHERE delivery_id = $1 AND company_id = $2
ORDER BY created_at;

-- name: InsertLegTimelineEvent :one
INSERT INTO delivery_timeline_events (
  delivery_id, company_id, leg_id, status, note, created_by,
  source, custodian_name, proof_file_id, waybill_reference, tracking_url
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING *;

-- name: PartnerCarriersEnabledForCompany :one
SELECT (
  COALESCE(c.partner_carriers_enabled, false)
  OR COALESCE((SELECT ps.partner_carriers_enabled FROM platform_settings ps WHERE ps.id = true), false)
)::boolean AS enabled
FROM companies c
WHERE c.id = $1;

-- name: GetPartnerCarrierDelivery :one
SELECT id, company_id, status, request_status, is_paid, is_multi_leg,
       final_delivery_mode, pickup_point_snapshot, current_leg_id, tracking_code
FROM deliveries
WHERE id = $1 AND company_id = $2;

-- name: UpdateCompanyDeliveryStatusOnly :exec
UPDATE deliveries
SET status = $3, updated_at = now()
WHERE id = $1 AND company_id = $2
  AND status NOT IN ('delivered', 'cancelled');

-- name: ClaimShipmentNotification :one
INSERT INTO shipment_notification_log (delivery_id, company_id, milestone)
VALUES ($1, $2, $3)
ON CONFLICT (delivery_id, milestone) DO NOTHING
RETURNING id;

-- name: SetDeliveryLegPreferences :exec
UPDATE deliveries
SET final_delivery_mode = $3,
    pickup_point_snapshot = $4::jsonb,
    updated_at = now()
WHERE id = $1 AND company_id = $2;

-- name: GetDeliveryFull :one
SELECT * FROM deliveries
WHERE id = $1;

-- name: GetPublicTimelineDelivery :one
SELECT id, company_id, status, request_status, is_multi_leg, final_delivery_mode,
       pickup_point_snapshot, current_leg_id, tracking_code, updated_at, delivered_at
FROM deliveries
WHERE tracking_code = $1;

-- name: ListTimelineEventsWithLeg :many
SELECT e.id, e.status, e.note, e.created_at, e.leg_id, e.source, e.custodian_name,
       e.waybill_reference, e.tracking_url,
       (e.proof_file_id IS NOT NULL)::boolean AS proof_attached,
       COALESCE(l.sequence, 0)::int AS leg_sequence
FROM delivery_timeline_events e
LEFT JOIN delivery_legs l ON l.id = e.leg_id
WHERE e.delivery_id = $1
ORDER BY e.created_at ASC, e.id ASC;

-- name: ReissueDeliveryCode :exec
UPDATE deliveries
SET delivery_code_hash = $3,
    delivery_code_cipher = $4,
    delivery_code_expires_at = now() + $5::interval,
    delivery_code_attempts = 0,
    delivery_code_sent_at = now(),
    delivery_code_used_at = NULL,
    updated_at = now()
WHERE id = $1 AND company_id = $2;

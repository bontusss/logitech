-- Settlement ledger -----------------------------------------------------------

-- name: GetPrimaryLegSettlement :one
SELECT * FROM leg_settlements
WHERE leg_id = $1 AND company_id = $2 AND NOT is_adjustment;

-- name: CreateLegSettlement :one
INSERT INTO leg_settlements (
  company_id, delivery_id, leg_id, partner_id, amount_minor, status,
  is_adjustment, note, marked_by, marked_at, paid_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
)
RETURNING *;

-- name: UpdateLegSettlement :one
UPDATE leg_settlements
SET amount_minor = $3,
    partner_id = $4,
    note = $5,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: SetLegSettlementStatus :one
UPDATE leg_settlements
SET status = $3,
    note = CASE WHEN $4::text = '' THEN note ELSE $4::text END,
    marked_by = $5,
    marked_at = now(),
    paid_at = CASE WHEN $3 = 'paid' THEN COALESCE($6, paid_at, now()) ELSE paid_at END,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- name: GetLegSettlement :one
SELECT * FROM leg_settlements
WHERE id = $1 AND company_id = $2;

-- name: ListLegSettlements :many
SELECT s.*, COALESCE(p.name, dl.operator_name, 'Partner')::text AS partner_name,
       d.tracking_code, dl.sequence AS leg_sequence,
       dl.from_label, dl.to_label
FROM leg_settlements s
JOIN delivery_legs dl ON dl.id = s.leg_id
LEFT JOIN company_partners p ON p.id = s.partner_id
JOIN deliveries d ON d.id = s.delivery_id
WHERE s.company_id = $1
  AND (sqlc.narg('partner_id')::uuid IS NULL OR s.partner_id = sqlc.narg('partner_id'))
  AND (sqlc.narg('status')::text IS NULL OR s.status = sqlc.narg('status'))
  AND (sqlc.narg('from')::timestamptz IS NULL OR s.created_at >= sqlc.narg('from'))
  AND (sqlc.narg('to')::timestamptz IS NULL OR s.created_at < sqlc.narg('to'))
ORDER BY s.created_at DESC, s.id DESC;

-- name: SettlementTotalsByPartner :many
SELECT s.partner_id,
       COALESCE(p.name, 'Partner')::text AS partner_name,
       COALESCE(SUM(s.amount_minor) FILTER (WHERE s.status = 'owed'), 0)::bigint AS owed_minor,
       COALESCE(SUM(s.amount_minor) FILTER (WHERE s.status = 'paid'), 0)::bigint AS paid_minor,
       COALESCE(SUM(s.amount_minor) FILTER (WHERE s.status = 'disputed'), 0)::bigint AS disputed_minor
FROM leg_settlements s
LEFT JOIN company_partners p ON p.id = s.partner_id
WHERE s.company_id = $1
GROUP BY s.partner_id, p.name
ORDER BY owed_minor DESC, partner_name;

-- Exceptions ------------------------------------------------------------------

-- name: CreateLegException :one
INSERT INTO leg_exceptions (
  company_id, delivery_id, leg_id, custodian_name, exception_type, note,
  photo_file_ids, fee_minor, reported_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetLegException :one
SELECT * FROM leg_exceptions
WHERE id = $1 AND company_id = $2;

-- name: ListLegExceptionsByDelivery :many
SELECT e.*, dl.sequence AS leg_sequence
FROM leg_exceptions e
JOIN delivery_legs dl ON dl.id = e.leg_id
WHERE e.delivery_id = $1 AND e.company_id = $2
ORDER BY e.created_at DESC;

-- name: ResolveLegException :one
UPDATE leg_exceptions
SET status = $3,
    note = CASE WHEN $4::text = '' THEN note ELSE $4::text END,
    resolved_by = CASE WHEN $3 = 'resolved' THEN $5::uuid ELSE NULL END,
    resolved_at = CASE WHEN $3 = 'resolved' THEN now() ELSE NULL END,
    updated_at = now()
WHERE id = $1 AND company_id = $2
RETURNING *;

-- Partner leg links -----------------------------------------------------------

-- name: UpsertPartnerLegLink :one
INSERT INTO partner_leg_links (
  company_id, delivery_id, leg_id, token_hash, expires_at, revoked_at, used_at,
  received_at, delivered_at
) VALUES ($1, $2, $3, $4, $5, NULL, NULL, NULL, NULL)
ON CONFLICT (leg_id) DO UPDATE
SET token_hash = EXCLUDED.token_hash,
    expires_at = EXCLUDED.expires_at,
    revoked_at = NULL,
    used_at = NULL,
    received_at = NULL,
    delivered_at = NULL,
    updated_at = now()
RETURNING *;

-- name: GetPartnerLegLinkByHash :one
SELECT * FROM partner_leg_links
WHERE token_hash = $1;

-- name: GetPartnerLegLinkByLeg :one
SELECT * FROM partner_leg_links
WHERE leg_id = $1 AND company_id = $2;

-- name: RevokePartnerLegLink :one
UPDATE partner_leg_links
SET revoked_at = now(), updated_at = now()
WHERE leg_id = $1 AND company_id = $2 AND revoked_at IS NULL
RETURNING *;

-- name: MarkPartnerLegLinkReceived :one
UPDATE partner_leg_links
SET received_at = COALESCE(received_at, now()), updated_at = now()
WHERE id = $1
RETURNING *;

-- name: MarkPartnerLegLinkUsed :one
UPDATE partner_leg_links
SET used_at = now(), delivered_at = now(), updated_at = now()
WHERE id = $1 AND used_at IS NULL
RETURNING *;

-- Stale escalation ------------------------------------------------------------

-- name: FlagEscalatedDeliveryLegs :many
UPDATE delivery_legs dl
SET reporting_escalated_at = now(), updated_at = now()
WHERE dl.is_current
  AND dl.completed_at IS NULL
  AND dl.reporting_stale_flagged_at IS NOT NULL
  AND dl.reporting_escalated_at IS NULL
  AND dl.reporting_stale_flagged_at <= now() - make_interval(
    hours => COALESCE((SELECT ps.partner_stale_grace_hours FROM platform_settings ps WHERE ps.id = true), 4)
  )
RETURNING dl.*, (SELECT d.tracking_code FROM deliveries d WHERE d.id = dl.delivery_id)::text AS tracking_code,
          (SELECT c.name FROM companies c WHERE c.id = dl.company_id)::text AS company_name;

-- name: ListEscalatedDeliveryLegs :many
SELECT dl.*, d.tracking_code, c.name AS company_name
FROM delivery_legs dl
JOIN deliveries d ON d.id = dl.delivery_id
JOIN companies c ON c.id = dl.company_id
WHERE dl.reporting_escalated_at IS NOT NULL
ORDER BY dl.reporting_escalated_at DESC;

-- Analytics -------------------------------------------------------------------

-- name: PartnerLegAnalytics :many
WITH delivery_margin AS (
  SELECT d.id AS delivery_id,
         d.delivery_price_minor,
         COALESCE((SELECT SUM(l2.agreed_cost_minor) FROM delivery_legs l2 WHERE l2.delivery_id = d.id), 0)::bigint AS total_leg_cost
  FROM deliveries d
  WHERE d.company_id = $1
),
partner_deliveries AS (
  SELECT DISTINCT dl.partner_id, dl.delivery_id
  FROM delivery_legs dl
  WHERE dl.company_id = $1 AND dl.partner_id IS NOT NULL
)
SELECT p.id AS partner_id,
       p.name AS partner_name,
       (SELECT COUNT(*) FROM delivery_legs dl WHERE dl.company_id = $1 AND dl.partner_id = p.id)::bigint AS legs_total,
       (SELECT COUNT(*) FROM delivery_legs dl WHERE dl.company_id = $1 AND dl.partner_id = p.id AND dl.completed_at IS NOT NULL)::bigint AS legs_completed,
       (SELECT COUNT(*) FROM delivery_legs dl WHERE dl.company_id = $1 AND dl.partner_id = p.id AND dl.completed_at IS NULL)::bigint AS legs_open,
       (SELECT COUNT(*) FROM delivery_legs dl WHERE dl.company_id = $1 AND dl.partner_id = p.id AND (dl.reporting_stale_flagged_at IS NOT NULL OR dl.reporting_escalated_at IS NOT NULL))::bigint AS legs_stale,
       (SELECT COALESCE(SUM(dl.agreed_cost_minor), 0) FROM delivery_legs dl WHERE dl.company_id = $1 AND dl.partner_id = p.id)::bigint AS partner_cost_minor,
       (SELECT COUNT(*) FROM leg_exceptions e JOIN delivery_legs dl ON dl.id = e.leg_id WHERE e.company_id = $1 AND dl.partner_id = p.id)::bigint AS exceptions_total,
       (SELECT COUNT(*) FROM leg_exceptions e JOIN delivery_legs dl ON dl.id = e.leg_id WHERE e.company_id = $1 AND dl.partner_id = p.id AND e.status = 'open')::bigint AS exceptions_open,
       COALESCE((SELECT SUM(dm.delivery_price_minor) FROM partner_deliveries pd JOIN delivery_margin dm ON dm.delivery_id = pd.delivery_id WHERE pd.partner_id = p.id), 0)::bigint AS attributed_revenue_minor,
       COALESCE((SELECT SUM(dm.delivery_price_minor - dm.total_leg_cost) FROM partner_deliveries pd JOIN delivery_margin dm ON dm.delivery_id = pd.delivery_id WHERE pd.partner_id = p.id), 0)::bigint AS attributed_margin_minor
FROM company_partners p
WHERE p.company_id = $1
ORDER BY legs_total DESC, p.name;

-- name: DeleteOwedLegSettlement :exec
DELETE FROM leg_settlements
WHERE leg_id = $1 AND company_id = $2 AND NOT is_adjustment AND status = 'owed';

-- name: GetDeliveryLegByID :one
SELECT * FROM delivery_legs
WHERE id = $1 AND company_id = $2;

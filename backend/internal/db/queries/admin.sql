-- name: ListCustomerAccounts :many
SELECT
  id, email, full_name, phone, status, email_verified_at, created_at, last_login_at
FROM users
WHERE account_type = 'customer' AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: ListProviderCompanies :many
SELECT
  c.id,
  c.name,
  c.business_email,
  c.phone,
  c.cac_business_name,
  c.state,
  c.city,
  c.status,
  c.onboarding_status,
  c.verified_at,
  c.created_at,
  c.founding_partner,
  c.founding_partner_until,
  u.id AS owner_id,
  u.full_name AS owner_name,
  u.email AS owner_email,
  u.email_verified_at AS owner_email_verified_at
FROM companies c
JOIN users u ON u.id = c.owner_user_id
WHERE c.deleted_at IS NULL
ORDER BY
  CASE c.status
    WHEN 'under_review' THEN 0
    WHEN 'pending' THEN 1
    WHEN 'rejected' THEN 2
    ELSE 3
  END,
  c.created_at DESC;

-- name: ListAdminBusinesses :many
SELECT
  c.id,
  c.name,
  c.slug,
  c.business_email,
  c.phone,
  c.cac_business_name,
  c.state,
  c.city,
  c.status,
  c.onboarding_status,
  c.verified_at,
  c.created_at,
  u.full_name AS owner_name,
  u.email AS owner_email,
  (SELECT count(*) FROM branches b
    WHERE b.company_id = c.id AND b.deleted_at IS NULL)::bigint AS branch_count,
  (SELECT count(*) FROM deliveries d
    WHERE d.company_id = c.id)::bigint AS booking_count
FROM companies c
JOIN users u ON u.id = c.owner_user_id
WHERE c.deleted_at IS NULL
  AND (sqlc.arg(search)::text = ''
    OR c.name ILIKE '%' || sqlc.arg(search) || '%'
    OR c.business_email::text ILIKE '%' || sqlc.arg(search) || '%'
    OR COALESCE(c.cac_business_name, '') ILIKE '%' || sqlc.arg(search) || '%'
    OR COALESCE(c.city, '') ILIKE '%' || sqlc.arg(search) || '%'
    OR COALESCE(c.state, '') ILIKE '%' || sqlc.arg(search) || '%'
    OR u.full_name ILIKE '%' || sqlc.arg(search) || '%'
    OR u.email::text ILIKE '%' || sqlc.arg(search) || '%')
  AND (sqlc.arg(status)::text = '' OR c.status = sqlc.arg(status))
ORDER BY
  CASE c.status
    WHEN 'under_review' THEN 0
    WHEN 'pending' THEN 1
    WHEN 'suspended' THEN 2
    WHEN 'rejected' THEN 3
    ELSE 4
  END,
  c.created_at DESC;

-- name: GetAdminBusinessDeliveryStats :one
SELECT
  count(*)::bigint AS booking_count,
  count(*) FILTER (WHERE status = 'delivered')::bigint AS delivered_count,
  count(*) FILTER (WHERE status IN ('assigned', 'picked_up', 'in_transit'))::bigint AS active_count,
  count(*) FILTER (
    WHERE request_status = 'pending' AND status NOT IN ('delivered', 'cancelled')
  )::bigint AS pending_count
FROM deliveries
WHERE company_id = sqlc.arg(company_id);

-- name: SetCompanyStatus :one
UPDATE companies
SET status = sqlc.arg(status),
    onboarding_status = sqlc.arg(onboarding_status),
    verified_at = CASE
      WHEN sqlc.arg(status)::text = 'verified' THEN COALESCE(verified_at, now())
      ELSE verified_at
    END,
    updated_at = now()
WHERE id = sqlc.arg(id) AND deleted_at IS NULL
RETURNING *;

-- name: ApproveCompany :one
UPDATE companies
SET status = 'verified',
    onboarding_status = 'complete',
    verified_at = COALESCE(verified_at, now()),
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: ListPlatformAdmins :many
SELECT id, email, full_name, platform_role, status, created_at, last_login_at
FROM users
WHERE account_type = 'platform' AND deleted_at IS NULL
ORDER BY created_at;

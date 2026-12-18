-- name: ListCompanyRouteServiceOptions :many
SELECT * FROM route_service_options
WHERE company_id = sqlc.arg(company_id)
ORDER BY route_id, speed;

-- name: ListServiceOptionsByRouteIDs :many
SELECT * FROM route_service_options
WHERE route_id = ANY(sqlc.arg(route_ids)::uuid[])
  AND status = 'active'
ORDER BY route_id, speed;

-- name: GetRouteServiceOptionBySpeed :one
SELECT * FROM route_service_options
WHERE route_id = sqlc.arg(route_id)
  AND speed = sqlc.arg(speed)
  AND status = 'active';

-- name: InsertRouteServiceOption :one
INSERT INTO route_service_options (
  company_id, route_id, speed, price_minor, delivery_hours, cutoff_time, status,
  surcharge_type, surcharge_value
) VALUES (
  sqlc.arg(company_id), sqlc.arg(route_id), sqlc.arg(speed), sqlc.arg(price_minor),
  sqlc.narg(delivery_hours), sqlc.narg(cutoff_time), sqlc.arg(status),
  sqlc.arg(surcharge_type), sqlc.arg(surcharge_value)
)
RETURNING *;

-- name: DeleteCompanyRouteServiceOptions :exec
DELETE FROM route_service_options
WHERE company_id = sqlc.arg(company_id) AND route_id = sqlc.arg(route_id);

-- name: CountRouteBookingsToday :one
SELECT COUNT(*)::bigint
FROM deliveries
WHERE company_id = sqlc.arg(company_id)
  AND selected_route_id = sqlc.arg(route_id)
  AND created_at >= date_trunc('day', now())
  AND status <> 'cancelled';

-- name: GetRouteServiceZonesForValidation :one
SELECT
  fz.geo_zone_id AS from_geo_zone_id,
  fg.state AS from_state,
  fg.lga AS from_lga,
  tz.geo_zone_id AS to_geo_zone_id,
  tg.state AS to_state,
  tg.lga AS to_lga
FROM service_zones fz
JOIN geo_zones fg ON fg.id = fz.geo_zone_id
JOIN service_zones tz ON tz.id = sqlc.arg(to_zone_id) AND tz.company_id = sqlc.arg(company_id)
JOIN geo_zones tg ON tg.id = tz.geo_zone_id
WHERE fz.id = sqlc.arg(from_zone_id) AND fz.company_id = sqlc.arg(company_id);

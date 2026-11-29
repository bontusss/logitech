-- name: GetPublicBookingRoute :one
SELECT
  r.id,
  r.origin_state,
  r.origin_city,
  r.destination_state,
  r.destination_city,
  r.distance_km,
  r.standard_price_per_km_minor,
  r.express_price_per_km_minor,
  r.same_day_price_per_km_minor,
  r.minimum_charge_minor,
  r.price_is_estimate,
  COALESCE(s.currency, 'NGN') AS currency
FROM company_booking_routes r
LEFT JOIN company_settings s ON s.company_id = r.company_id
WHERE r.company_id = $1
  AND r.id = $2
  AND r.status = 'active';

import type { MarketplaceSearchPayload } from '~/types/marketplace'

export function isAddressSearchPayload(payload: MarketplaceSearchPayload) {
  return Boolean(payload.origin_location_token && payload.destination_location_token)
}

// The address endpoint accepts only signed tokens and package fields. Zone IDs,
// coordinates, address text and mode are never sent there.
export function addressSearchRequestBody(payload: MarketplaceSearchPayload) {
  const body: Record<string, unknown> = {
    origin_location_token: payload.origin_location_token,
    destination_location_token: payload.destination_location_token,
    weight_kg: payload.weight_kg,
    category: payload.category || 'other',
    sort: payload.sort || 'cheapest',
    request_id: payload.request_id,
  }
  if (payload.length_cm && payload.width_cm && payload.height_cm) {
    body.length_cm = payload.length_cm
    body.width_cm = payload.width_cm
    body.height_cm = payload.height_cm
  }
  return body
}

// The unified search endpoint also accepts legacy zone IDs for the manual
// fallback. It never receives a mode from the new form.
export function marketplaceSearchRequestBody(payload: MarketplaceSearchPayload) {
  if (isAddressSearchPayload(payload)) return addressSearchRequestBody(payload)
  return {
    origin_zone_id: payload.origin_zone_id,
    destination_zone_id: payload.destination_zone_id,
    origin_area: payload.origin_area,
    destination_area: payload.destination_area,
    origin_address: payload.origin_address,
    destination_address: payload.destination_address,
    origin_latitude: payload.origin_latitude,
    origin_longitude: payload.origin_longitude,
    destination_latitude: payload.destination_latitude,
    destination_longitude: payload.destination_longitude,
    weight_kg: payload.weight_kg,
    length_cm: payload.length_cm,
    width_cm: payload.width_cm,
    height_cm: payload.height_cm,
    category: payload.category || 'other',
    sort: payload.sort || 'cheapest',
    request_id: payload.request_id,
  }
}

export type RequestStatus =
  | 'pending'
  | 'revised'
  | 'awaiting_payment'
  | 'confirmed'
  | 'accepted'
  | 'declined'
  | 'expired'
  | 'cancelled'

export type DeliveryStatus =
  | 'requested'
  | 'created'
  | 'assigned'
  | 'picked_up'
  | 'in_transit'
  | 'out_for_delivery'
  | 'delivered'
  | 'delivery_failed'
  | 'returned'
  | 'cancelled'

export interface CustomerBooking {
  id: string
  status: DeliveryStatus
  request_status: RequestStatus
  tracking_code: string | null
  tracking_url: string | null
  pickup_address: string
  dropoff_address: string
  package_category: string
  item_description: string
  weight_kg: number
  delivery_price_minor: number
  declared_value_minor: number
  price_is_estimate: boolean
  delivery_speed: 'standard' | 'express' | 'same_day'
  distance_km: number
  sender_name: string
  sender_phone: string
  receiver_name: string
  receiver_phone: string
  payer: 'sender' | 'receiver'
  is_paid: boolean
  paid_at: string | null
  payment_method: 'cash' | 'pos' | 'bank_transfer' | 'paystack' | null
  original_price_minor: number
  revised_price_minor: number | null
  quote_note: string | null
  declined_reason?: string | null
  provider_response_deadline: string | null
  payment_deadline: string | null
  payment_status: string
  receipt_number: string | null
  receipt_token: string | null
  receipt_issued_at: string | null
  delivery_verified_at: string | null
  delivery_code_expires_at: string | null
  delivery_code: string | null
  disputed_at: string | null
  refunded_at: string | null
  additional_instructions: string
  package_photo_url: string | null
  booking_source: 'dashboard' | 'booking_page'
  pickup_latitude: number
  pickup_longitude: number
  dropoff_latitude: number
  dropoff_longitude: number
  provider_id: string
  provider_slug: string
  provider_phone: string
  provider_name: string
  provider_logo_url: string | null
  currency: string
  can_cancel: boolean
  created_at: string
  updated_at: string
}

/** @deprecated Use CustomerSavedAddress for address-book entries. */
export interface CustomerRecentAddress {
  address: string
  role: 'pickup' | 'dropoff'
  provider: string
  lastUsedAt: string
}

export type CustomerAddressType = 'residential' | 'business' | 'warehouse' | 'other'

export interface CustomerSavedAddress {
  id: string
  label: string
  address_type: CustomerAddressType
  contact_name: string
  phone: string
  state: string
  city: string
  area: string
  street_address: string
  directions: string
  latitude: number | null
  longitude: number | null
  default_pickup: boolean
  default_delivery: boolean
  created_at: string
  updated_at: string
}

export interface CustomerAddressInput {
  label: string
  address_type: CustomerAddressType
  contact_name: string
  phone: string
  state: string
  city: string
  area: string
  street_address: string
  directions: string
  latitude: number | null
  longitude: number | null
  default_pickup: boolean
  default_delivery: boolean
}

export type RecurringFrequency = 'weekly' | 'biweekly' | 'monthly'

export interface CustomerRecurringShipment {
  id: string
  label: string
  frequency: RecurringFrequency
  search_payload: import('./marketplace').MarketplaceSearchPayload
  created_at: string
  updated_at: string
}

export interface CustomerFavouriteProvider {
  id: string
  name: string
  slug: string
  logo_url: string
  description: string
  rating: number
  route_count: number
  saved_at: string
}

export type CustomerIssueType = 'delayed' | 'missing' | 'damaged' | 'other'

export interface CustomerIssue {
  id: string
  delivery_id: string
  tracking_code: string | null
  pickup_address: string
  dropoff_address: string
  provider_name: string
  issue_type: CustomerIssueType
  description: string
  status: 'open' | 'resolved'
  created_at: string
}

export interface TrackingEvent {
  status: string
  note: string | null
  created_at: string
}

export interface ShipmentLeg {
  sequence: number
  from: string
  to: string
  operator: string
  operator_type?: string
  tracking_mode?: string
  status: string
  is_current: boolean
  started_at?: string | null
  expected_by?: string | null
  completed_at?: string | null
  stale?: boolean
  waybill_reference?: string | null
  tracking_url?: string | null
  handed_over_at?: string | null
}

export interface ShipmentEvent {
  status: string
  note: string | null
  created_at: string
  custodian?: string | null
  source?: string
  leg_sequence?: number
  waybill_reference?: string | null
  tracking_url?: string | null
  proof_attached?: boolean
}

export interface ShipmentTimeline {
  current_status: string
  request_status: RequestStatus
  is_multi_leg: boolean
  final_delivery_mode?: 'doorstep' | 'pickup_point' | null
  pickup_point?: { name: string; address: string; hours?: string; operator?: string } | null
  current_custodian: string
  last_update_at: string
  last_update_source: string
  estimated_delivery?: string | null
  stale: boolean
  legs: ShipmentLeg[]
  events: ShipmentEvent[]
}

export interface TrackingResult {
  tracking_code: string
  status: DeliveryStatus
  request_status: RequestStatus
  pickup_address: string
  dropoff_address: string
  updated_at: string
  timeline: TrackingEvent[]
  shipment?: ShipmentTimeline
}

export interface CustomerFinancialSummary {
  total_spent_minor: number
  active_shipments: number
  pending_payments_minor: number
  pending_payments_count: number
  completed_shipments: number
  pending_quotes: number
  refunds_minor: number
  refunds_count: number
  currency: string
}

export interface CustomerSpendingPoint {
  label: string
  spent_minor: number
  date?: string
  start?: string
  month?: string
}

export interface CustomerSpendingChart {
  daily: CustomerSpendingPoint[]
  weekly: CustomerSpendingPoint[]
  monthly: CustomerSpendingPoint[]
}

export interface CustomerTransaction {
  id: string
  type: 'payment' | 'refund'
  reference: string
  payment_reference: string
  booking_reference: string
  delivery_id: string
  amount_minor: number
  status: string
  occurred_at: string
  pickup_address: string
  dropoff_address: string
  provider: string
}

export interface CustomerFinancials {
  financial: CustomerFinancialSummary
  chart: CustomerSpendingChart
  transactions: CustomerTransaction[]
}

export interface CustomerBookingOverview {
  active: number
  pending: number
  delivered: number
  cancelled: number
  total: number
  paid_minor: number
  outstanding_minor: number
  billable_count: number
  paid_count: number
  unpaid_count: number
  currency: string
}

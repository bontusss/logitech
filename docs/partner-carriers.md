# Partner Carriers — Design Doc and Migration Plan

Status: **Phases 1, 2 and 3 built (see sections 9, 10 and 11).** Review decisions are in section 8.
Phases: 1 (foundation), 2 (customer flow), 3 (operations).

---

## 1. Goal in one paragraph

A provider can hand parcels to partner carriers (GIG, Galopin, a motor park, a destination courier) for some legs of a shipment. The customer still sees one provider, one price, one booking, one tracking ID and pays once. The provider stays accountable and enters or confirms partner progress in BOL. The customer sees one timeline across all legs and gets one final notification: ready for collection (with code) or delivered (with proof). No partner account, API, webhook or scraping is in scope.

---

## 2. What exists today (what we build on)

| Area | Where | Reuse / note |
|---|---|---|
| Routes | `pricing_zone_rates` (provider route, unique per direction), `route_service_options` (speed, price, delivery hours, cutoff) | The route stays the single sell-price container. |
| Pricing | `internal/service/pricing_engine.go` (`PriceBooking`), `zone_routes.go` (`BuildZoneRouteQuote`), pricing version snapshot rows | Not modified. Partner costs live outside the engine. |
| Search | `handlers_marketplace.go` `runMarketplaceSearch` → `BuildZoneRouteQuote`; quotes saved in `marketplace_quotes` with `rate_snapshot` + `price_breakdown` JSON | Add `is_multi_leg` + a legs snapshot to the JSON. No new matching path. |
| Booking | `createPublicBooking` (`handlers_booking_pages.go`) creates one `deliveries` row, one tracking code, one payment flow (`booking_payments`, Paystack) | Add preference fields and leg snapshot at creation. |
| Tracking | `deliveries.status` (coarse), `delivery_timeline_events` (free-text status), `publicTracking`, `/track/[code]` | Timeline table is extended additively; old views keep reading it. |
| Delivery proof | 6-digit delivery code (hashed + sealed), `proof_of_delivery_url`, `recipient_confirmed_name`, `verifyDeliveryByProvider/ByDriver`, admin exception | Reused for collection code and doorstep proof. |
| Notifications | `notifications` table + push, `mailer` (email), `whatsapp`, `handlers_delivery_notifications.go` `notifyDeliveryStatus` | Add a leg-aware notification function; reuse channels and preferences. |
| Files | `files` + presigned uploads, kind `delivery_proof` (private) | Add kinds `waybill_photo`, `handover_proof` (private). |
| Jobs | `httpapi/booking_jobs.go` runs on a ticker | Add the overdue-update check job here. |
| Feature flags | none generic; global switches live in `platform_settings` | Add one platform setting + company opt-in. |

Constraint that shapes the design: `deliveries` is the single customer-facing shipment. We do **not** create a delivery per leg.

---

## 3. Design

### 3.1 Data model (new tables and additive columns)

**A. `company_partners` — provider-private directory**

| Column | Notes |
|---|---|
| `id`, `company_id` → companies | Owner provider. Every query filters by `company_id`. |
| `name` | Required. |
| `partner_type` | `interstate_carrier`, `destination_courier`, `motor_park`, `own_fleet` |
| `contact_person`, `contact_phone` | Optional. |
| `cities_served text[]` | Optional. |
| `handover_address`, `handover_hours` (text or jsonb) | Drop-off location and opening hours. |
| `notes` | Internal only. |
| `verification_status` | Default `unverified`. No UI to change it in this scope. |
| `status` | `active` / `inactive`. Deactivation never touches booked shipments. |
| `created_by`, `created_at`, `updated_at` | |

**B. Collection point for the final leg (no separate table)**

When the customer chooses collection, the pickup point is a single address for the final leg:

- It is the final-leg partner's `handover_address` and `handover_hours` by default (edited in the partner directory).
- Or the provider can set a manual pickup address and hours on the final route leg (`route_legs.pickup_address`, `route_legs.pickup_hours`). When set, the manual address wins.
- A self final leg must have a manual pickup address on the leg (validated when the route legs are saved).

The chosen address and hours are copied into the booking snapshot (`pickup_point_snapshot`), so later partner or route edits never change a booked shipment. The customer does not pick between several points.

**C. `route_legs` — multi-leg definition on an existing route**

Rows exist only for multi-leg routes. A route with no `route_legs` rows is a normal single-leg route (behaviour unchanged).

| Column | Notes |
|---|---|
| `id`, `company_id`, `route_id` → `pricing_zone_rates` (cascade) | |
| `sequence` (1..n, unique per route) | Order of legs. |
| `from_geo_zone_id`, `from_label`, `to_geo_zone_id`, `to_label` | First leg starts at the route's from-zone; last leg ends at the route's to-zone; consecutive legs must connect. |
| `operator_type` | `self` or `partner`. |
| `partner_id` → `company_partners` (set null on delete; partner cannot be hard-deleted, only deactivated) | Must belong to the same company and be active when saved. |
| `agreed_cost_minor` | Partner cost. Never shown to customers. |
| `estimated_duration_hours`, `handover_buffer_hours` | Used for the route window. |
| `tracking_mode` | `reference_only` or `provider_reported`. |

Validation: at least 2 legs; no duplicate partner/self chain restriction beyond connectivity; route must be active and owned by the company. Route window for a multi-leg route = `sum(duration + buffer)` and is written into the route's existing `estimated_delivery_hours` (single source of truth for search display and service options).

Margin: for each service option, `margin = option price − sum(leg agreed cost)`. Shown only to the provider. Negative margin returns a warning field and a UI banner; it does not block saving. This is a provider-side net of partner cost only, not of BOL commission.

**D. `delivery_legs` — immutable shipment snapshot**

Created at booking from the route's `route_legs` (or from the selected quote snapshot), and by the backfill as one self leg for every existing delivery. Later edits to route, partner or leg operator never rewrite these rows.

| Column | Notes |
|---|---|
| `id`, `delivery_id`, `company_id`, `sequence` | |
| `operator_type`, `partner_id` (nullable, no cascade delete), `operator_name` | Name snapshotted. |
| `agreed_cost_minor` | Cost owed for this leg. |
| `estimated_duration_hours`, `handover_buffer_hours`, `expected_by` | `expected_by` is set when the leg starts (or at booking for leg 1). |
| `tracking_mode` | Copied at booking. |
| `status` | Standard status vocabulary (see 3.5). |
| `started_at`, `completed_at` | |
| `is_current` (partial unique index: one current leg per delivery) | One custodian at all times. |
| `reporting_stale_flagged_at`, `reporting_escalated_at` | Overdue flags. |

`deliveries` additive columns: `is_multi_leg boolean default false`, `current_leg_id uuid`, `final_delivery_mode text` (`doorstep` | `pickup_point`, null on legacy rows), `pickup_point_snapshot jsonb`, `collection_code_required boolean default false`. Payment, status and price columns are untouched.

**E. `leg_handovers` — custody transfer**

`id`, `delivery_id`, `from_leg_id`, `to_leg_id`, `from_operator_name`, `to_operator_name`, `handed_over_at` (default now), `location` (text or partner handover address), `waybill_reference`, `partner_tracking_url` (optional), `proof_file_id` (private file), `recorded_by`, `created_at`.
Rule: a leg cannot start until the previous handover row exists (enforced in the service layer inside one transaction).

**F. `delivery_timeline_events` — additive columns**

Add `leg_id uuid null`, `source text not null default 'provider'` (`provider` | `partner` | `system` | `customer`), `custodian_name text null`, `proof_file_id uuid null`, `waybill_reference text null`, `tracking_url text null`.
Existing readers select only `status, note, created_at` and keep working. Every leg update also writes one timeline row, so the old timeline stays a complete story.
We also widen `deliveries.status` CHECK with `arrived_at_hub`, `ready_for_collection`, `exception` (additive; old rows keep their values).

**G. Phase 3 tables**

- `leg_settlements`: `id`, `company_id`, `delivery_id`, `leg_id` (unique), `partner_id`, `amount_minor`, `status` (`owed` | `paid` | `disputed`), `note`, `marked_by`, `marked_at`. Created when a leg completes or is marked payable (provider can also create it manually before completion; see 3.9). No payout is made by BOL.
- `leg_exceptions`: `id`, `delivery_id`, `leg_id`, `custodian_name` (snapshot), `exception_type` (`delay` | `damage` | `loss` | `failed_delivery` | `return`), `note`, `photo_file_ids uuid[]`, `status` (`open` | `resolved`), `fee_minor` (for failed delivery, copied from the route's `failed_delivery_fee_minor`), `reported_by`, timestamps.
- `partner_leg_links`: `id`, `leg_id` (unique), `token_hash`, `expires_at`, `revoked_at`, `used_at`, `can_report` (`received`, `delivered`). One active link per leg.
- `shipment_notification_log`: `id`, `delivery_id`, `milestone` (`picked_up`, `handed_to_partner`, `arrived_destination`, `out_for_delivery`, `ready_for_collection`, `delivered`), unique `(delivery_id, milestone)` so the final notification (and each milestone) is sent once across all legs.

### 3.2 Partner directory (provider dashboard)

- CRUD under `company/partners`. List, create, edit, deactivate/reactivate. No delete endpoint (keeps snapshots and ledger references valid).
- Every response and query is scoped by the provider's `company_id`. Partners are never returned by public or marketplace endpoints.
- New permission keys: `partners.view`, `partners.manage` (mapped to existing role check helper, same pattern as `bookings.manage`). Owner/admin get them by default; seeded migration inserts them.
- Label "Unverified" is rendered from `verification_status`, never from a free text field.
- Pickup points are managed inside the partner form (name, address, hours, active).

### 3.3 Routes and pricing

- Provider UI: on a zone route, a toggle "Multi-leg route". When on, the provider adds legs in order. The first leg's origin and last leg's destination are fixed to the route's zones. Each leg picks `Own fleet` or one of the provider's active partners, with cost, duration and buffer. The sell price and service options stay where they are today (route base price + `route_service_options`).
- API returns for the provider: legs plus `total_leg_cost_minor`, `margin_by_service_option`, and `warnings: ["negative_margin"]`. Customer-facing responses never contain costs, margins or partner contact details.
- Quote building: `BuildZoneRouteQuote` is called unchanged for pricing, cutoff and availability. If the route has legs, a small decorator adds `is_multi_leg: true` and `legs: [{sequence, operator_display, from, to}]` (display name only: "Partner carrier" or the public trade name — see visibility in 3.8) to the quote and to `rate_snapshot`. No auto-chaining; a provider must configure the lane explicitly.
- The route's delivery window is the computed sum; the provider cannot type a conflicting window for a multi-leg route.
- Cutoff, weight, size, cap, restricted items and revalidation at checkout use the existing code path. Revalidation recomputes the price; if the price changed the existing revision flow applies.

### 3.4 Booking preferences (customer)

- Handover: existing `rider_pickup` / `hub_dropoff` choice, unchanged.
- Final delivery (new, multi-leg routes only): `doorstep` or `pickup_point`.
  - `pickup_point`: the parcel is collected at the final leg's collection address (partner handover address, or the manual pickup address set on the final leg; see 3.1 B).
  - Snapshot that address (`name`, `address`, `hours`, `operator`) into `deliveries.pickup_point_snapshot` at booking.
- One booking row, one tracking code, one Paystack payment as today. The booking request gains two optional fields; older clients keep working (defaults: doorstep).
- `final_delivery_mode` is fixed at booking. Changing it later is out of scope.

### 3.5 Legs, handovers and tracking (provider-managed)

- Status vocabulary (shared by `delivery_legs.status` and timeline events): `created`, `assigned`, `picked_up`, `in_transit`, `arrived_at_hub`, `out_for_delivery`, `ready_for_collection`, `delivered`, `exception`, plus the existing terminal-ish ones (`delivery_failed`, `returned`, `cancelled`) for exceptions. Mapping to `deliveries.status` (kept coarse for old views): `arrived_at_hub` → `in_transit`; `ready_for_collection` → `out_for_delivery` on the delivery row? No — the delivery row gets `ready_for_collection` (new allowed value) so new UIs and notifications key off it; old UI shows the status label fallback.
- Start leg 1: provider records pickup (or driver marks picked up as today). Sets `current_leg_id`, `started_at`, `expected_by = started_at + duration + buffer`.
- Handover: provider records from-leg → to-leg with time, location, waybill/reference, optional tracking URL, and proof (photo upload or waybill number — proof is required per your decision). In one transaction: close handover, mark the next leg current, set its `expected_by`, write a timeline event with `source=provider` and new custodian.
- **Leg operator edit after booking** (your decision: yes): allowed only for a leg that has not started. The provider picks another active partner (or self), enters the new agreed cost, and the change writes a timeline event ("carrier changed") and updates the snapshot row. Previous handovers stay untouched. Customer notification is not sent automatically for an operator change (only tracking shows the new custodian).
- Tracking modes per leg:
  - `reference_only`: customer sees partner name, waybill number, and a link to the partner's tracking site if one was entered. No fake progress.
  - `provider_reported`: provider enters status updates with standard statuses. Shown as reported by the provider.
- Optional partner link (Phase 3, last): one-time, expiring token per leg (hash stored, 7-day default, revoked on use). The page shows only the leg, its cities, and the reference. No customer name, phone, full address or price. Buttons: "Received" (starts leg) and "Delivered" (completes leg) with a photo or the waybill code. Updates are labelled `partner-reported` and the provider gets notified. If it does not fit cleanly in Phase 3, it ships last or not at all.
- Overdue updates: a job runs every 10 minutes. A current leg past `expected_by` with no update gets `reporting_stale_flagged_at`, a "No recent update" flag in every view, and an in-app/email alert to the provider company. After a grace period (default 4h, configurable) with still no update, it sets `reporting_escalated_at` and alerts BOL admins. Stale data is displayed with an explicit warning ("Last update Xh ago, later than expected"), never as current.
- Never hide history: timeline is append-only. Corrections are new events.

### 3.6 Customer experience

- Unified timeline endpoint (additive to public tracking and customer booking detail): `{current_status, current_custodian, last_update_at, last_update_source, estimated_delivery, stale, legs: [...], events: [...]}`.
- Customer view per event: status, time, custodian, source ("Reported by provider" / "Reported by partner" / "System"), partner reference and link when `reference_only`. No costs, no margins, no internal notes.
- Notifications (SMS/email/in-app where channels exist today; SMS via the existing WhatsApp/SMS sender abstraction — see open question):
  1. Picked up
  2. Handed to partner (first partner handover; one message, names the carrier and tracking reference)
  3. Arrived in destination city (first `arrived_at_hub` at the destination leg)
  4. Out for delivery
  5. Final, exactly one of: "Ready for collection" with point name, address, hours and collection code; or "Delivered" with proof summary (photo/signature/verified by).
  Deduplicated by `shipment_notification_log` so the final notification fires once even if legs emit similar statuses.
- Delivery confirmation:
  - Doorstep: existing 6-digit code shown by receiver, and/or proof photo/signature recorded by the delivering operator; verification completes the delivery as today (`completeVerifiedDelivery`).
  - Collection: `ready_for_collection` issues the collection code to the customer; the collection point verifies the code in BOL (same hashed code + attempt limits as today) to release the parcel and mark delivered. A photo of the receiver or signature is optional for collection.
- Public tracking page shows the multi-leg timeline for multi-leg shipments; for single-leg shipments output is byte-for-byte the same shape as today plus optional empty fields.

### 3.7 Settlement (Phase 3)

- `leg_settlements` is a manual ledger: one row per partner-operated leg (self legs are not recorded). Amount = `delivery_legs.agreed_cost_minor` snapshot.
- Created automatically when a partner leg is completed (status `owed`), or provider can add earlier. Provider marks `paid` (with date and note) or `disputed` (with note). Changing operator before the leg starts updates or replaces an `owed` record and never touches `paid` ones (a new adjustment row is added instead).
- Provider dashboard: filter by partner, status, date; totals owed per partner. Customer payment flow is unchanged; BOL does not pay partners.

### 3.8 Exceptions and liability (Phase 3)

- Exception logged against `leg_id` and the custodian at that time: type, note, photos. Types: `delay`, `damage`, `loss`, `failed_delivery`, `return`.
- Failed delivery: the primary provider handles the customer and the route's existing `failed_delivery_fee_minor` applies. The fee is shown on the exception; whether it is charged to the partner is recorded as a note/dispute on the settlement row, not automatic.
- Loss mid-leg cost bearer (decided): the provider bears the customer-facing cost. The partner leg cost defaults to `disputed` in the ledger. The provider can mark it `owed` if it decides to pay. The exception is recorded against the leg and custodian.

### 3.9 Visibility rules

| Data | Customer | Provider staff | Partner via link |
|---|---|---|---|
| Sell price, margin, leg costs | Sell price only | All | No |
| Partner directory contact details | No | Yes | Only their own contact row is not shown |
| Partner name on quote/timeline | Trade name only after booking? See below | Yes | Their own name |
| Customer name, phone, full address | Own data | Yes | No — leg cities and waybill only |
| Collection address and hours | Yes (final leg collection point) | Yes | No |

Quote visibility of partner names: show only the provider and "multi-leg" tag in search results (keeps the "one provider" promise); after booking the customer sees the carrier names in the timeline. Needs your confirmation (see 8).

### 3.10 Feature flag and backward compatibility

- `platform_settings.partner_carriers_enabled boolean default false` plus `companies.partner_carriers_enabled boolean default false` (admin/owner rollout). All new endpoints, multi-leg route saving, search decoration, booking preference fields, timeline additions and notification branches check `enabled && company opt-in`.
- Flag off: every current code path runs as today; new columns are null/default; new tables are empty or ignored.
- Backfill (in the migration, idempotent, runs regardless of flag): every existing `deliveries` row gets one `delivery_legs` row (`sequence=1`, `operator_type='self'`, `operator_name` = provider name, `agreed_cost_minor=0`, `tracking_mode='provider_reported'`, `status` mapped from `deliveries.status`, `is_current = status NOT IN ('delivered','cancelled','returned','delivery_failed')`, `started_at = COALESCE(accepted_at, created_at)`, `completed_at = delivered_at`). Legacy rows keep `is_multi_leg=false`, `final_delivery_mode=null`. The service treats "no legs" as one self leg too, so a flag-off period cannot leave a delivery without legs.
- Existing APIs only gain fields. `publicTracking` keeps its current keys and values; new keys are added under a `shipment` object. `delivery_timeline_events` old selects are unchanged.
- Rollback: down migrations drop only new tables/columns; no data from existing tables is removed.

---

## 4. API endpoints (all new, under existing auth)

All company routes live under `/api/v1/companies/me`. Provider (company token, new permissions unless noted):
- `GET/POST /partners`, `PUT /partners/:id`, `PATCH /partners/:id/status` (`partners.view` / `partners.manage`)
- `GET/PUT /zone-routes/:id/legs` (`rates.view` / `rates.update`; replace legs as a set; validates connectivity; returns margin + warnings)
- `GET /deliveries/:id/legs` (`shipments.view`), `PATCH /deliveries/:id/legs/:legId/operator` (before start), `POST /deliveries/:id/legs/:legId/status` (provider status updates), `POST /deliveries/:id/legs/:legId/handover` (`shipments.update`)
- Phase 3: `POST /deliveries/:id/legs/:legId/link` (create/rotate), `DELETE .../link`; `GET /settlements/legs`, `PATCH /settlements/legs/:id`; `POST /deliveries/:id/exceptions`, `PATCH .../exceptions/:id`

Customer / public:
- Existing `POST /public/book/:slug/bookings` gains `final_delivery_mode`, `pickup_point_id` (additive).
- Existing `GET /public/tracking/:code` gains `shipment` object (timeline, legs summary, current custodian, stale flag).
- `GET /public/book/:slug/routes/:routeId/pickup-points`? Covered by public booking page payload: add `final_delivery_options` (doorstep/pickup points for the final leg).
- Existing customer booking detail gains the same additive fields.

Partner link (no account):
- `GET /public/partner-leg/:token` (view leg), `POST /public/partner-leg/:token/received`, `POST /public/partner-leg/:token/delivered` (multipart photo or waybill code). Rate-limited, token hashed and single-use on final submit.

Admin:
- `GET /admin/partner-carriers/stale` (escalated legs, phase 3), existing platform settings toggle.

New service files: `internal/service/partner_carriers.go` (validation, window and margin math, leg status rules), `internal/service/partner_leg_tracking.go` (timeline assembly, notification selection). Jobs in `booking_jobs.go`.

---

## 5. Migration plan

Next numbers start at `000056`. Every migration has a matching `.down.sql`.

| # | File | Phase | Contents |
|---|---|---|---|
| 1 | `000056_partner_carriers_foundation` | 1 | `company_partners`, `route_legs`; `delivery_legs`, `leg_handovers`; additive columns on `deliveries` and `delivery_timeline_events`; widen `deliveries.status` CHECK; permissions `partners.view/manage` + role mapping; `platform_settings.partner_carriers_enabled`, `companies.partner_carriers_enabled`, `platform_settings.partner_stale_grace_hours`; backfill `delivery_legs` for existing deliveries. No change to old routes or quotes. |
| 2 | `000057_partner_carrier_booking_tracking` | 2 | `shipment_notification_log`; indexes for current leg, stale scan (`delivery_legs (is_current) WHERE is_current AND reporting_stale_flagged_at IS NULL`), timeline by leg. No column changes expected; booking/timeline/notification logic is code only. |
| 3 | `000058_partner_carrier_operations` | 3 | `leg_settlements`, `leg_exceptions`, `partner_leg_links`; storage kinds `waybill_photo`, `handover_proof` (code-level enum, no DB change). |

Order and safety:
1. Migrations are additive and nullable/defaulted; they can be applied with the old binary running. Old code ignores new columns.
2. Backfill runs once in 000056; `ON CONFLICT DO NOTHING` on `delivery_legs (delivery_id, sequence)` so reruns are safe.
3. Enable flag for internal test companies, run the acceptance tests, then open to providers.
4. sqlc queries added in new files; generated code regenerated with `sqlc generate`; existing query signatures untouched.
5. Down migrations drop the new tables/columns and restore the old status CHECK; they cannot restore backfilled state, which is fine because old code never reads the new tables.

Test plan per phase:
- Phase 1: service unit tests for leg validation (connectivity, min legs, operator/partner ownership), window sum, margin, negative-margin warning, handover ordering ("previous handover required"), status transitions, stale calculation; API tests for partner isolation between two companies, deactivate/edit after booking leaves the delivery snapshot unchanged, backfill idempotency.
- Phase 2: search includes a configured multi-leg route with the tag and excludes unconfigured chains; quote snapshot keeps old legs after route edit; booking with doorstep and with pickup point; notification dedupe; public tracking old shape for a legacy booking; new timeline shape for multi-leg.
- Phase 3: ledger state changes and paid-record protection; stale job flags and escalates once; exception fee copy from route; partner link token expiry, single use, and response redaction.

---

## 6. Phase breakdown

**Phase 1** — migrations 000056; partners CRUD (collection address = partner handover address, or a manual address on the final leg); route legs API + provider UI (partners page, route leg editor with margin); `delivery_legs` snapshot on booking (created but not yet used by search/UI); provider leg management (start, handover, provider_reported status updates, operator edit before start); timeline writes with source/custodian; old tracking still works. Acceptance tests: negative-margin warning, partner edited/deactivated after booking, old single-leg booking end to end, partner sees no customer details (model level in this phase).

**Phase 2** — migration 000057; multi-leg quote decoration and search tag; booking preferences (doorstep / pickup point) and pickup point listing; customer unified timeline (public + dashboard); notifications with final-message dedupe; collection code and verification; doorstep proof. Acceptance tests: Aba → Lagos via GIG doorstep, same route collection, missed handover / silent partner flag (flag + provider alert; escalation may land in Phase 3).

**Phase 3** — migration 000058; settlement ledger UI and API; stale escalation to admin job; exceptions and failed-delivery fee; partner link (last); analytics (legs volume, margin, stale count per partner). Open decision on loss liability must be settled before pricing/settlement of loss exceptions; schema does not depend on it.

---

## 7. Acceptance test mapping

| Acceptance test | Covered by |
|---|---|
| Aba → Lagos via GIG, Lagos doorstep: one price, one payment, one tracking ID, full timeline | Phase 2 search + booking + timeline |
| Same route, collection point: notified with code, verification | Phase 2 pickup point, ready_for_collection notification, collection code |
| Missed handover / silent partner: "no recent update" flag + provider alert | Phase 1 flag field, Phase 2 provider alert, Phase 3 admin escalation |
| Negative-margin route: warning shown | Phase 1 route editor + API warnings |
| Partner edited/deactivated after booking: shipment unchanged | `delivery_legs` snapshot + partner isolation test (Phase 1) |
| Old single-leg booking works end to end | Flag-off path + backfill + existing tests rerun (Phase 1 and 2) |
| Partner never sees customer details or margin | Partner link response redaction test (Phase 3); provider-only margin fields (Phase 1) |

---

## 8. Review decisions (confirmed)

1. **Loss mid-leg:** the provider bears the customer cost. The partner leg cost defaults to `disputed` in the ledger; the provider can mark it `owed`.
2. **Partner name before booking:** hidden in search. Customers see the provider and a "multi-leg" tag. Carrier names appear in the timeline after booking.
3. **Channels:** email, WhatsApp and in-app only. No SMS provider is added.
4. **Replacing partner legs on an active route:** allowed at any time. Booked shipments keep their snapshot.
5. **Collection point on the final leg:** the final-leg partner's handover address, or a manual pickup address set on the final leg. A self final leg needs a manual address.
6. **Stale thresholds:** flag at the leg's expected time, alert the provider at once, escalate to admin after 4 hours (configurable) with no update.

---

## 9. Phase 1 — what is built

**Migration `000056_partner_carriers`** (up/down tested)
- Tables: `company_partners`, `route_legs`, `delivery_legs`, `leg_handovers`.
- Additive columns: `deliveries.is_multi_leg`, `final_delivery_mode`, `pickup_point_snapshot`, `current_leg_id`; `delivery_timeline_events.leg_id`, `source`, `custodian_name`, `proof_file_id`, `waybill_reference`, `tracking_url`.
- Status CHECK extended with `arrived_at_hub`, `ready_for_collection`, `exception`.
- Permissions `partners.view`, `partners.manage` granted to owner/company_admin (and view to branch manager, operations staff, customer service).
- Flags: `platform_settings.partner_carriers_enabled` (default false), `companies.partner_carriers_enabled` (default false), `platform_settings.partner_stale_grace_hours` (default 4, used in Phase 3).
- Backfill: one self leg per existing delivery, idempotent.

**Backend**
- `internal/service/partner_carriers.go`: leg chain validation, route window, margin + `negative_margin` warning, status rules, expected time, stale check, collection point resolver. Covered by unit tests.
- `internal/httpapi/handlers_partner_carriers.go`: partner directory, route legs (GET/PUT), delivery legs (GET), leg status update, handover record, operator change before start, leg snapshot helper, final-delivery completion hook, stale-leg job (`flagStalePartnerLegs`, runs in the existing booking jobs ticker and sends an in-app alert per company member).
- Booking creation (booking page and dashboard delivery form) writes the leg snapshot. The final leg is completed only through the existing receiver-code verification, which also closes the current leg.
- All new endpoints and UI calls are behind the feature gate. With the flag off, old behaviour is unchanged.

**Frontend**
- `dashboard/company/partners.vue`: partner directory (add, edit, deactivate/activate, "Unverified" badge, search). Navigation entry "Partners" under Setup.
- `dashboard/company/rates.vue`: "Multi-leg route" section in the route editor (legs with operator, cost, duration, buffer, tracking mode, final-leg pickup address, live total cost / window / base margin, negative-margin warning, server margin rows and warning).
- `components/PartnerLegsPanel.vue` + "Legs" button on each delivery in `dashboard/deliveries.vue`: leg list, current custodian, stale flag, status update, handover record with waybill number or uploaded proof photo, carrier change before the leg starts.

**How to enable (Phase 1)**
1. Run migrations: `make m_up`.
2. Platform-wide: `UPDATE platform_settings SET partner_carriers_enabled = true;`
3. Or one company: `UPDATE companies SET partner_carriers_enabled = true WHERE id = '<company uuid>';`

**Covered acceptance checks (automated)**
- Negative-margin route returns the warning and still saves.
- Partner edited or deactivated after booking, and route legs edited after booking, leave the shipment's legs and costs unchanged.
- Handover requires a waybill number or proof photo; a non-current leg cannot update or be handed over; handover order is enforced.
- Operator change before start works and is rejected for inactive or foreign partners.
- Old single-leg booking still works; new normal deliveries get one self leg; public tracking keeps its old keys.
- Overdue current leg shows `no_recent_update`.
- Partner data is private per company; another company gets 404.

**Not in Phase 1 (next phases)**
- Search tag "multi-leg" and quote leg snapshot (Phase 2).
- Customer choice doorstep vs collection, collection address snapshot on booking, customer timeline, notifications with final-message dedupe, collection code flow (Phase 2).
- Admin escalation job, settlement ledger, exceptions, partner link, analytics (Phase 3).

**Tests run**
- `go test ./...` with `TEST_DATABASE_URL` (includes new integration tests in `internal/httpapi/partner_carriers_integration_test.go`).
- `npx nuxt typecheck` (no errors in new or changed files; two existing errors remain in `app/pages/book/[slug].vue`).
- `npx nuxt build` succeeds.
- UI was not clicked through in a browser.


---

## 10. Phase 2 — what is built

**Migration `000057_partner_carriers_phase2`** (up/down tested)
- `shipment_notification_log` with unique `(delivery_id, milestone)` so each customer milestone is sent once per shipment.
- No changes to existing tables. `schema.sql` and sqlc are updated.

**Search and quote**
- A quote for a route with two or more legs gets `is_multi_leg: true` and `legs` (sequence, from city, to city). No carrier names, costs or margins appear in search.
- The leg list is saved in the quote's rate snapshot. Quote lookup, selection and saved quotes read it back, so a later route edit does not change an old quote.
- The multi-leg tag shows on marketplace result cards.
- Feature gate: a route counts as multi-leg only when partner carriers are on for the company.

**Booking page**
- `GET /public/book/:slug/zone-routes` adds `is_multi_leg`, `legs` and `collection_point` (name "Pickup point", address, hours) for multi-leg routes. The carrier name is hidden before booking.
- `POST /public/book/:slug/bookings` accepts optional `final_delivery_mode` (`doorstep` or `pickup_point`, default `doorstep`). Old clients keep working.
- Collection is rejected with `collection_point_unavailable` when the route has no collection point (final partner has no handover address and no manual pickup address was set).
- At booking, `deliveries.final_delivery_mode` and `pickup_point_snapshot` (`name`, `address`, `hours`, `operator`) are saved. The drop-off address is set to the collection address.
- Booking page UI: multi-leg tag and city pairs on route cards; in the address step the customer picks doorstep delivery or collection at the pickup point. Collection hides the drop-off address field and shows the pickup point.

**Customer timeline**
- Public tracking (`GET /public/tracking/:code`) keeps all old keys and adds `shipment`: `current_status`, `request_status`, `is_multi_leg`, `final_delivery_mode`, `pickup_point`, `current_custodian`, `last_update_at`, `last_update_source`, `estimated_delivery`, `stale`, `legs` and `events`.
- Customer booking detail (`GET /customer/bookings/:id`) adds the same `shipment` object.
- Legs carry carrier name, cities, status, current flag, expected time, stale flag, waybill and carrier tracking link (reference-only lines). Events carry status, note, time, custodian, source (`provider`, `partner`, `system`, `customer`), leg number, waybill link and a proof flag. No costs or margins.
- Shared `ShipmentTimeline.vue` component shows the custodian, stale warning ("No recent update. Last update Xh ago, later than expected"), pickup point, carrier legs and one event list. It is used on `/track/[code]` and the customer dashboard track page. Single-leg shipments keep the old view as a fallback.

**Notifications and collection code**
- Milestones sent once per shipment: `picked_up`, `handed_to_partner`, `arrived_destination`, `out_for_delivery`, `ready_for_collection`, `delivered`.
- Channels: in-app, email and WhatsApp, using the existing preference category `deliveries`. No SMS provider.
- `handed_to_partner` names the carrier and gives the waybill and tracking link.
- `ready_for_collection` issues a fresh collection code (same hashed code and attempt limit as the doorstep code), replaces the code on the delivery row, and sends the pickup point name, address, hours and code. Repeating the status does not replace the code or send a second message.
- `delivered` carries the proof summary (receiver name and proof recorded). The old booking delivered message still goes to the provider, but the customer gets only the new one for multi-leg shipments. Old single-leg deliveries keep the old behaviour.
- Email and WhatsApp have labels for `handed_to_partner`, `arrived_destination` and `ready_for_collection`.

**Automated coverage**
- `internal/httpapi/partner_carriers_phase2_integration_test.go`:
  - Quote has the multi-leg tag and city pairs, hides carrier names, and keeps its snapshot after a route edit.
  - Public route payload shows the pickup point without the carrier name.
  - Collection booking saves the mode and pickup point snapshot; collection on a route without a point returns 422.
  - Public tracking keeps old keys and adds `shipment`; customer booking detail includes it; no costs in output.
  - Milestones appear once each; repeated `ready_for_collection` keeps the same code; collection code verifies delivery; delivered message includes receiver and proof; a second verification sends nothing.
- Full `go test ./...` with `TEST_DATABASE_URL` passes.

**Not in Phase 2**
- Admin escalation job, settlement ledger, exceptions, optional partner link, analytics (Phase 3).
- SMS provider.
- Customer selection among several pickup points (only one point per final leg).

**Checks**
- `npx nuxt typecheck`: no errors in Phase 2 files. Four older errors remain in `app/pages/book/[slug].vue` (`formatCurrency` and `currency` on `PublicRoute`).
- `npx nuxt build` succeeds.
- UI was not clicked through in a browser.

---

## 11. Phase 3 — what is built

Status: **built**.

**Migration 000058** (`000058_partner_carrier_operations.up.sql` / `.down.sql`)
- `leg_settlements`: partner leg ledger rows. Columns include `leg_id`, `delivery_id`, `partner_id`, `amount_minor`, `status` (`owed`, `paid`, `disputed`), `is_adjustment`, `note`, `marked_by`, `marked_at`, `paid_at`. A partial unique index keeps one primary row per leg (`WHERE NOT is_adjustment`).
- `leg_exceptions`: `leg_id`, `delivery_id`, `custodian_name`, `exception_type` (`delay`, `damage`, `loss`, `failed_delivery`, `return`), `note`, `photo_file_ids`, `status` (`open`, `resolved`), `fee_minor`, `reported_by`, `resolved_by`, `resolved_at`.
- `partner_leg_links`: token hash (raw token is shown once), `expires_at`, `can_report` actions, `received_at`, `used_at`, `revoked_at`.
- `delivery_legs` gets `reporting_stale_flagged_at` and `reporting_escalated_at`.

**Settlement ledger**
- A partner leg gets an `owed` primary row when it starts (`handover` close) or is completed (`completeVerifiedDelivery`). Self legs never get a row. Rows are created only once per leg.
- Creating a `loss` exception on a partner leg sets the leg status to `exception` (if not completed), sets delivery status to `exception` when the leg is current, writes a timeline event with source provider and the leg custodian, and sets the primary ledger row to `disputed` unless it is already `paid`. A later manual change to `owed` is allowed.
- Posting a settlement on a leg with a paid or disputed primary row returns `settlement_locked`.
- A `paid` row cannot be changed (`paid_settlement_locked`). The UI hides the actions for paid rows.
- Provider edits the leg operator before the leg starts. An `owed` row is updated to the new partner and cost (or removed when the new operator is self). A paid or disputed row stays as is; if the new operator is a partner, a new adjustment row (`is_adjustment = true`) is added with the new cost.
- `failed_delivery` copies `deliveries.failed_delivery_fee_minor` (set from the route fee at booking) into `fee_minor`.

**Exceptions API**
- `GET /api/v1/companies/me/deliveries/:id/exceptions`
- `POST /api/v1/companies/me/deliveries/:id/exceptions` with `leg_id`, `exception_type`, `note`, `photo_file_ids`.
- `PATCH /api/v1/companies/me/deliveries/:id/exceptions/:exceptionId` with `status` (`open`, `resolved`) and optional `note`.

**Settlement API**
- `GET /api/v1/companies/me/settlements/legs` with filters `partner_id`, `status`, `from`, `to`. Returns rows and `totals_by_partner` (`owed_minor`, `paid_minor`, `disputed_minor`).
- `POST /api/v1/companies/me/settlements/legs` for a manual row on a partner leg.
- `PATCH /api/v1/companies/me/settlements/legs/:id` with `status`, optional `note` and `paid_at`.

**Partner link (optional)**
- `POST /api/v1/companies/me/deliveries/:id/legs/:legId/link` creates or rotates the link. The raw token is returned once in `url` (`/partner-leg/:token`). Links last 7 days (`partnerLegLinkTTL`) and are single use.
- `DELETE /api/v1/companies/me/deliveries/:id/legs/:legId/link` revokes the link.
- Public routes (no login):
  - `GET /api/v1/public/partner-leg/:token`
  - `POST /api/v1/public/partner-leg/:token/received`
  - `POST /api/v1/public/partner-leg/:token/delivered` with `waybill_reference`, optional `delivery_code` and `recipient_name`.
- The public view is redacted. It shows only the reference, leg number, cities, operator name, leg status, timestamps and waybill reference. It never shows customer name, phone, addresses, prices, costs or margins.
- A leg must be current. `received` starts the leg as partner-reported and notifies the provider ("Partner update on leg 2").
- A non-final `delivered` needs a waybill. It closes the leg, creates the handover to the next leg (waybill is the proof), creates the `owed` ledger row, marks the link used and notifies the provider.
- A final `delivered` needs the receiver's 6-digit delivery code. It runs the normal verified delivery with source `partner_link`, creates the `owed` ledger row, marks the link used and notifies the provider.
- Revoked, used and expired links return 410 (`link_revoked`, `link_used`, `link_expired`).
- Limitation: the public link has no photo upload. The waybill reference is the proof. Provider-side handovers still accept photos and files.

**Stale escalation**
- The booking job already flags partner legs with no update at the expected time and alerts the provider at once.
- After `platform_settings.partner_stale_grace_hours` (default 4 hours), the job sets `reporting_escalated_at` and sends a "Partner leg overdue" alert once to active platform users with a `platform_role`.
- `GET /api/v1/admin/partner-carriers/stale` lists escalated legs for platform admins.

**Analytics**
- `GET /api/v1/companies/me/partner-carriers/analytics` returns one row per partner:
  - `legs_total`, `legs_completed`, `legs_open`, `legs_stale`
  - `partner_cost_minor` (sum of ledger amounts)
  - `exceptions_total`, `exceptions_open`
  - `attributed_revenue_minor`: sum of delivery price for shipments that have at least one leg with this partner.
  - `attributed_margin_minor`: for those same shipments, delivery price minus all leg costs of the shipment.
- `totals` sums the rows.

**Permissions and gate**
- All Phase 3 company routes check the partner carriers feature gate.
- `GET` routes need `partners.view`. `POST`, `PATCH` and `DELETE` routes need `partners.manage`.
- Admin stale list needs a platform user with a `platform_role`.

**UI**
- `frontend/app/pages/dashboard/company/settlements.vue`: totals per partner, ledger filters (partner, status, dates), Mark paid / disputed / owed actions, and the analytics table with totals. Nav entry "Settlements" under Setup (permission `partners.view`).
- `frontend/app/components/PartnerLegsOps.vue` inside `PartnerLegsPanel`: exceptions list, log form with optional photo, resolve/reopen, and partner link create / rotate / copy / revoke per partner leg.
- `frontend/app/pages/partner-leg/[token].vue`: public mobile-friendly page. Shows leg cities, reference and status. Buttons: Parcel received, Parcel delivered (waybill, optional delivery code and receiver name). Shows expired, revoked or used messages.

**Automated coverage**
- `internal/httpapi/partner_carriers_phase3_integration_test.go` and `partner_carriers_phase3_link_test.go`:
  - Paid/disputed rules, loss sets disputed, owed update, failed delivery fee copy, exception resolve, public timeline event, analytics.
  - Partner link create/rotate/revoke, redaction, received notification, non-final delivered handover and ledger row, link used/expired/revoked errors, final delivered with delivery code.
  - Stale flag and provider alert, admin escalation after grace hours, admin stale list, no duplicate alerts.
- Full `go test ./...` with `TEST_DATABASE_URL` passes.

**Not in Phase 3**
- Public photo upload on the partner link.
- Partner-facing account or portal.
- SMS provider.

**Checks**
- `npx nuxt typecheck`: no errors in Phase 3 files. Four older errors remain in `app/pages/book/[slug].vue` (`formatCurrency` and `currency` on `PublicRoute`).
- `npx nuxt build` succeeds.
- UI was not clicked through in a browser.

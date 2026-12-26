# Address-first marketplace search: options model — design note

Status: **Implemented.** Decisions picked during build are listed in section 7 and summarized at the top of each affected section. See the final "Implementation notes" section.
Goal: make address-first search the only marketplace search. One search returns every provider that can handle the lane, with all handover methods and service levels as options. Customers narrow with filters after the search.

---

## 1. What exists now (inspection findings)

### Search form
- `ShippingRateSearch.vue` holds the old manual form (mode toggle, State / LGA / Area via `SearchLocationPicker.vue`). It shows `AddressFirstSearch.vue` only when `publicConfig.address_search.enabled` is true.
- `AddressFirstSearch.vue` still has the pickup/drop-off mode step and sends `service_mode`. It sends both signed tokens and zone IDs, plus `pickup_required` / `delivery_required`.
- `HeroSection.vue` and `pages/dashboard/customer/providers.vue` both choose the endpoint: `/marketplace/address/search` when tokens exist, else `/marketplace/search`.
- `LiveRateComparison.vue` shows flat quotes, sorts client-side, and cuts to the first 3. The "How we find you a company" panel copy is in this file.

### Flag and settings
- `ADDRESS_SEARCH_ENABLED` (default `false`) in `config.go`.
- `platform_settings.address_search_rollout_percent`, edited at `/admin/settings/search.vue`, linked from `layouts/admin.vue`.
- `/public/config` returns `address_search` with `enabled`, `rollout_percent`, `bucket`, `override`.
- Per-user override today is only the URL query `?address_search=1|0` plus a stable hash bucket (user id or `bol_address_guest` cookie). There is no per-user column in the database.
- Geocoder provider setting (`ADDRESS_SEARCH_PROVIDER`, `location_provider_settings`, fallback chain) is separate and stays.

### Search API and matching
- `POST /marketplace/search` requires `destination_zone_id`, requires origin zone for pickup, defaults mode to `pickup`, and is single-mode.
- `POST /marketplace/address/search` requires both tokens and `service_mode` (defaults `pickup`). It runs the same `runMarketplaceSearch`.
- `runMarketplaceSearch`:
  - Calls `ListMarketplaceZoneRoutesForLane` once for one service mode. It expands origin ancestors and (drop-off only) origin descendants, destination ancestors.
  - Keeps the most specific route per provider by `origin_specificity + destination_specificity`.
  - Loads `route_service_options` for each route, marks `instant` unavailable outside same-city, calls `BuildZoneRouteQuote`.
  - `BuildZoneRouteQuote` returns one quote per route/provider, picks default service option (standard if available, else cheapest), prices each option by overriding `BasePriceMinor` and keeping service level `standard`. It does **not** apply `route_service_options.surcharge_type` / `surcharge_value` through the pricing engine's service-level surcharge path.
  - Drop-off is one branch per route (`pricing_zone_rates.dropoff_branch_id`), not a facility list per zone.
  - Writes one `marketplace_quotes` row for every returned quote during the search.
  - Search does not check daily capacity; the booking handler checks `capacity_per_day` with `CountRouteBookingsToday`.
- `SortMarketplaceQuotes` sorts a flat quote list by cheapest / fastest / delivery / rating / recommended / pickup.
- `GET /public/marketplace/coverage` takes `service_mode`, `origin_zone_id`, `destination_zone_id`, `weight_kg`. One mode only. No address-token input.

### Booking handoff
- `LiveRateComparison.vue` sends `/book/{slug}?origin_zone_id=...&destination_zone_id=...&service_mode=...&speed=...&service_option_id=...` plus labels, weight, category.
- `providers.vue` sends a longer set, including pickup/drop-off address and coordinates.
- Booking page reads these query params into `prefill`. Booking POST revalidates route, speed, service mode and (for multi-leg) delivery mode.
- `route_service_options.speed` allows `standard`, `same_day`, `instant`. There is no `express` speed in that table. `express` exists only on legacy intercity booking rates.
- Single-leg routes have no doorstep / collection-point field. Multi-leg routes have `collection_point` and `final_delivery_mode` (`doorstep` | `pickup_point`).

### Data gaps for the new model
- `branches` has `name`, `address`, `city`, `state`, `operating_hours`, `status`, but **no `geo_zone_id`**. Facilities are linked only to a route via `dropoff_branch_id`. "Facilities in origin zone or ancestors" needs a mapping decision (see section 7).
- `route_service_options` has price, delivery window and cutoff, plus surcharge fields. `BuildZoneRouteQuote` currently uses the option price as the base, so surcharges must be wired carefully to avoid double counting.
- `delivery_type` only exists for multi-leg routes today.

---

## 2. Flag removal and kill switch

Remove:
- `ADDRESS_SEARCH_ENABLED` from config, `.env.example`, README.
- `address_search_rollout_percent` from `platform_settings`, API, `usePlatformSettings`, and `migrations/000070` (new migration drops the column; do not edit old migrations).
- `/admin/settings/search` page, admin nav entry, rollout handler code (`handlers_address_rollout.go`), and rollout tests.
- `?address_search` query override and guest bucket cookie.
- After the new form ships: `ShippingRateSearch.vue` old form, `AddressFirstSearch.vue` (rewritten as the single form), and mode-only pieces.

Keep:
- Geocoder provider setting and fallback chain.
- `/public/config` `address_search` block, but only `provider`, `attribution`, and the kill-switch flag. No `enabled` rollout fields.

Kill switch (emergency only):
- Env var: `MARKETPLACE_ADDRESS_INPUT_DISABLED` (default `false`).
- When `true`, `/public/config` reports `address_input: "manual"`. The form shows the manual State / LGA / Area picker as the primary input.
- Document it in `.env.example` and README as an emergency control for a geocoder outage, not a rollout flag.
- Server keeps accepting both address-token and manual-zone searches in all cases.

---

## 3. Search API and matching

### Endpoint
- `POST /api/v1/marketplace/search` no longer requires `mode`. It accepts:
  - `origin_location_token`, `destination_location_token` (new primary path), or
  - legacy `origin_zone_id`, `destination_zone_id` (manual fallback and old clients).
- If an old client sends `service_mode=pickup|dropoff`, keep it as a **pre-filter** on returned options. It never limits matching.
- Server ignores client-supplied zone IDs when tokens are present.
- Tokens still resolve to zones server-side through the existing geocoder adapter.
- `POST /marketplace/address/search` becomes an alias of the same handler (or is retired after clients switch; keep for one release for compatibility).

### One-pass matching for both handovers
- Run the lane query once for the resolved origin and destination zones without a service-mode filter.
- Keep existing recursive ancestor/descendant logic and most-specific-route-wins per provider. Exact zone route beats LGA route.
- A provider appears only when at least one configured route supports the lane. State match alone never counts.
- Route must be active, provider verified and listed. Existing rules stay.

### Provider options
Response shape:
```
{
  search_id,
  providers: [{
    provider_id, provider_name, provider_logo, provider_slug, booking_slug,
    provider_rating, is_multi_leg, legs,
    options: [{
      option_reference,
      provider_id, route_id,
      handover_method: "rider_pickup" | "hub_dropoff",
      service_level: "standard" | "same_day" | "instant",
      delivery_type: "doorstep" | "collection_point" | null,
      total_price_minor, currency,
      breakdown: [...],
      pickup_window_hours, delivery_window_hours,
      estimated_pickup, estimated_delivery,
      price_confirmation_type,
      is_multi_leg,
      facilities: [{ id, name, address, hours }]   // hub_dropoff only
      available, unavailable_reason,
      cutoff_time,
      expires_at
    }]
  }],
  meta: { ... failures, partial, sort, expires_at, request_id, location }
}
```
- Combinations are generated per route for every available handover (route `pickup_available`, `dropoff_available` + facility) and every route service option.
- Pricing calls the existing engine with the real `handover_method` and `service_level`. Pickup fee applies to `rider_pickup`. Hub discount applies to `hub_dropoff`. Service surcharge comes from the service option once, not double counted with base price. (Confirm pricing detail below.)
- Drop-off option exists only if the provider has a real facility in the resolved origin zone or an ancestor. Facility must be active, not deleted, belong to the provider. Operating area alone is not a facility. A provider with no facility can still appear with pickup options.
- Keep: category, weight, dimension checks, cutoffs, instant same-city only, daily booking cap (add cap check to search so unavailable options carry a reason; booking still enforces), failure codes, `partial` response, 15-minute expiry, 4-second timeout.
- Multi-leg routes get `is_multi_leg: true` on their options when that feature exists.

### Default option and sorting
- Default per provider: `standard` + cheapest available handover.
- `cheapest` sorts on the default option price. `fastest` and `pickup` sort on the best matching option and show that option's price.
- `recommended` keeps the current score (confirmed price, response time, speed, price). `rating` keeps current order.

### Quote storage
- Search returns options with `option_reference`; it does **not** write `marketplace_quotes` rows.
- Store the option snapshot server-side in a new temporary table `marketplace_search_options` (reference, search_id, provider/route/handover/speed/facility, price snapshot, package snapshot, location snapshot, expires_at).
- On selection (`POST /marketplace/quotes` with `option_reference`, keep `quote_reference` working for old clients), write the full `marketplace_quotes` row and copy `location_snapshot`.
- Add a retention job: delete unselected option rows after the 15-minute expiry (and a hard cap, e.g. 24 hours, for orphan rows). Search logs keep the zero-result and lane demand signal.

### Coverage preview and demand
- `GET /public/marketplace/coverage` gains a token-based variant (or new `POST /marketplace/coverage`) using the same addresses-in, options-out model. Keep the zone-ID query as the manual fallback.
- Coverage returns providers with available handover/service badges and options, not a single mode.
- Log every zero-result search and the resolved lane (origin/destination zone IDs, state/LGA) in `marketplace_search_logs`. Demand summary stays internal.

---

## 4. Results and filters UI

- One card per provider: name, rating, selected option price and windows, handover badges (Pickup, Drop-off), service badges (Standard, Same-day, Express), "see options" expander.
- Options list: each option with handover, service level, delivery type (if any), price, availability reason.
- Filters are client-side on the returned set, and mirrored in URL query params for sharing:
  - Handover: Pickup, Drop-off
  - Service: Standard, Same-day, Express
  - Delivery: Doorstep, Collection point (only when route data has it)
  - Price range, provider, multi-leg, confirmed price only
  - Optional: rating, fastest delivery window
- Changing a filter re-selects each provider's best matching option and updates the card price. Providers with no matching option are hidden. Filter values show counts. When everything is hidden, name the filter that caused it and offer to clear it.
- Selecting a drop-off option shows the facility list for that zone/provider. Booking validates the chosen facility belongs to the provider and origin zone.
- Sorting keeps cheapest, recommended, fastest, pickup, rating and works with filters.
- Service labels live in one place, e.g. `frontend/app/utils/serviceLabels.ts`: `Express = instant + same_day`, `Standard = standard`. Labels can change in one file.
- Update the "How we find you a company" copy: enter pickup and delivery address, see every company that goes there with pickup and drop-off choices, filter and compare, book.

### Form
- Fields: pickup address, delivery address, weight, package type, optional dimensions.
- Remove the "They pick it up from me / drop-off" selector and State / LGA / Area as main fields.
- Keep Phase 2 behaviour: 3 characters, 300 ms debounce, abort in-flight, selected suggestion required, send only `suggestion_id`, provider and session token; server resolves zones; ignore client zone IDs; drop stale responses by request ID.
- Show server confirmation under each address, e.g. "Aba North, Abia".
- Statuses: resolved shows the line; ambiguous shows map pin + "We read this as [area]. Is that right?"; unsupported shows "No companies cover this area yet" with suggestions; unresolved asks for another address or a pin.
- Fallbacks: "Can't find your address? Drop a pin"; last resort "Choose state and area instead" reuses `SearchLocationPicker` inside the address field.

---

## 5. Booking handoff

- Selecting a provider option sends `option_reference` (or `quote_reference` after selection), `handover_method`, `service_level`, and `facility_id` for drop-off to `/book/{slug}`.
- Existing booking payload/query fields stay additive. Booking handler revalidates zone, route, handover, service option, cutoff and facility.
- Booking POST accepts new additive fields: `handover_method`, `service_level`, `facility_id`, `quote_reference`. Old payloads keep working.

---

## 6. Backward compatibility

- Provider zones, routes, prices and facilities unchanged. Existing bookings and quotes unchanged.
- Manual state/LGA path remains as fallback and yields the same providers and prices for the same zones.
- Old search callers sending `service_mode` get pre-filtered results. Old quote selection by `quote_reference` still works.

---

## 7. Decisions that need your input

1. **Facility-to-zone mapping.** `branches` has no `geo_zone_id`. Options: (a) add nullable `branches.geo_zone_id` with backfill from city/state; (b) match facility city/state to zone LGA/state at query time; (c) treat the route's `dropoff_branch_id` as the only facility (no multi-facility list). My pick: (a) plus match-time fallback, because the requirement asks for facilities in the origin zone and its ancestors. This is the largest schema decision.
2. **Pricing service surcharge.** `route_service_options` has `price_minor` plus surcharge fields, and `BuildZoneRouteQuote` currently uses `price_minor` as base with service level `standard`. Should option price = option `price_minor` (already includes the speed price) with no extra surcharge, or option `price_minor` as base plus surcharge? My pick: one price source — option `price_minor` as the base for that service level, pass the matching service level to the engine with zero extra surcharge, so pickup fee, hub discount, weight and size rules still apply and there is no double count.
3. **Express label mapping.** Confirm Express = `instant` + `same_day` as one filter value, while API `service_level` stays `instant` / `same_day` / `standard` and no `express` speed is added to `route_service_options`.
4. **Delivery filter.** Single-leg routes have no doorstep / collection-point data. Confirm we show the Delivery filter only when a returned option has `delivery_type`, which today means multi-leg routes only.
5. **Temporary option storage.** Confirm a new `marketplace_search_options` table plus retention job, versus signed stateless option tokens. My pick: table, because selection must write the full quote row with snapshots and the retention job is requested.
6. **Kill switch name.** `MARKETPLACE_ADDRESS_INPUT_DISABLED` env var (no admin UI). Confirm or give a preferred name.
7. **Coverage endpoint shape.** New token-based `POST /marketplace/coverage` alongside the old zone-ID GET, or extend the GET with tokens? My pick: new POST, keep GET for manual fallback.
8. **Retiring `/marketplace/address/search`.** Keep it as an alias of the unified `/marketplace/search` for one release, or remove immediately once the frontend switches? My pick: alias for one release.


---

## Implementation notes

- Migration `000071_marketplace_search_options` drops `platform_settings.address_search_rollout_percent`, adds nullable `branches.geo_zone_id` with backfill (also inferred on branch create/update), and creates `marketplace_search_options` for unselected options.
- `POST /api/v1/marketplace/search` is the single search endpoint. It accepts signed location tokens or legacy zone IDs, resolves zones on the server, and treats an old `service_mode` value as a pre-filter only. `POST /api/v1/marketplace/address/search` remains as an alias that delegates to it.
- Each provider appears once in `providers[]` with an `options[]` list (handover method, service level, delivery type when multi-leg, price, windows, facilities, availability reason). `quotes[]` still carries one representative option per provider for older clients.
- `POST /api/v1/marketplace/coverage` accepts address tokens or zone IDs and returns providers and options. The old `GET /api/v1/public/marketplace/coverage` stays for existing callers.
- Options are stored in `marketplace_search_options` during search and removed when selected (the selected option is written to `marketplace_quotes`). `cleanupExpiredMarketplaceOptions` runs with the booking jobs and deletes expired temp rows.
- Booking accepts additive fields `handover_method`, `service_level`, `facility_id`, and `quote_reference`. Existing revalidation stays in place and `facility_id` must belong to the provider's facility/route hub.
- Express is a UI label for `instant` + `same_day`, kept in `frontend/app/utils/serviceLabels.ts`; no new `express` speed exists in pricing.
- Filters (handover, service, delivery, price range, provider, multi-leg, confirmed price, optional rating and fastest window) run client-side in `LiveRateComparison.vue` and sync to URL query params. Counts and the "filter removes every result" message are computed from the same response.
- The kill switch is `MARKETPLACE_ADDRESS_INPUT_DISABLED=true`. `/public/config` then returns `address_search.address_input = "manual"` and the manual State/LGA/Area form is primary. This is an emergency control, not a rollout flag.

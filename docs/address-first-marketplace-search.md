# Address-First Marketplace Search — Design Doc and Migration Plan

Status: **Superseded for rollout and input mode by `docs/marketplace-search-options-design.md`.** Rollout flags and the admin search setting were removed; address search is the only primary input, with the env kill switch `MARKETPLACE_ADDRESS_INPUT_DISABLED` for emergencies. Sections below that describe rollout percentages or admin rollout controls are historical.
Scope: landing page and shared marketplace search, backend resolver, geocoder adapters, admin setting, fallback flows, analytics, rollout.
Review 1: launch is Geoapify-only. The Google adapter stays in code behind a disabled flag and hidden in admin until legal sign-off. The full decisions are in section 8.

---

## 1. Goal

Customers enter two addresses instead of choosing a state, LGA and neighbourhood. The address service returns coordinates and suggestions only. BOL's own zone data (`geo_zones` and provider routes) stays the source of truth for every logistics decision.

The address provider can be switched between Geoapify (default) and Google from the admin dashboard. A provider appears only when a configured route and service coverage support the shipment.

Non-goals:
- No redesign of provider zones, route configuration or the pricing engine.
- No new matching rules. Existing lane query and specificity rules stay.
- No change to saved quotes, bookings, shipments or prices.
- No country other than Nigeria.

Review gates: after this doc, after Phase 1, after Phase 2, after Phase 3.

---

## 2. What exists today

### 2.1 Search flow

| Step | Where | Behaviour |
|---|---|---|
| Form | `frontend/app/components/ShippingRateSearch.vue`, `SearchLocationPicker.vue` | Customer picks mode (pickup/drop-off), state, LGA, optional neighbourhood. Zones come from `GET /api/v1/public/zones`. |
| Submit | `POST /api/v1/marketplace/search` | Sends `origin_zone_id`, `destination_zone_id`, optional labels, address text and lat/lng. Address and pin are metadata only. |
| Validation | `handlers_marketplace.go` `marketplaceSearch` | Parses zone IDs, loads `geo_zones` rows for state/LGA labels, starts a 4-second timeout. |
| Match | `runMarketplaceSearch` | Calls `ListMarketplaceZoneRoutesForLane`, keeps the most specific route per provider, reads service options, calls `BuildZoneRouteQuote`. |
| Quote | `service/zone_routes.go` + `pricing_engine.go` | `CalculateZoneRoutePriceForPackage` calls `PriceBooking`. Quote expiry is 15 minutes. |
| Save | `marketplace_search_logs`, `marketplace_quotes` | Search log stores zone labels and metadata. Each quote stores price breakdown, rate snapshot and package snapshot. |
| Coverage | `GET /api/v1/public/marketplace/coverage` | Shows providers for a lane, plus non-bookable suggestions with indicative ranges when there is no direct lane. |

Other callers of the same search: `HeroSection.vue`, `LiveRateComparison.vue`, `pages/dashboard/customer/providers.vue`, `pages/book/[slug].vue`.

### 2.2 Zone, route and boundary data

| Item | Current state |
|---|---|
| Zone table | `geo_zones`: `id uuid`, `country_code`, `state text`, `lga text`, `name text`, `parent_id`, `status`. |
| Hierarchy | LGA rows have `parent_id = NULL`. Neighbourhood rows have `parent_id = LGA geo_zone.id`. Unique index on `(parent_id, lower(name))`. |
| Seed data | Migration `000025` inserts 774 LGA rows for 36 states and FCT. Abia has 17 rows. |
| State identity | `geo_zones` has no state ID. State is free text. The older `states`, `cities`, `areas` tables exist but the marketplace does not use them. |
| Neighbourhood data | No seed rows in migrations. Rows are created on demand by `resolveAreaZone` when a provider first adds a neighbourhood. "Ariaria" and "Ehi Road" are not in the repo migrations and may only exist in the live database. |
| Boundaries | `geo_zones` has no coordinates, polygons or bounding boxes. There is no PostGIS extension or geometry column in the repo. |
| Source/version | No source, version, licence or checksum columns. |
| Provider zones | `service_zones` references `geo_zones`; providers configure service zones and `pricing_zone_rates` between them. |
| Branch | `pricing_zone_rates.dropoff_branch_id` references `branches` with the same `company_id`. |

### 2.3 Lane query and drop-off gap

`ListMarketplaceZoneRoutesForLane` is the matching engine:
- It expands origin ancestors and, for drop-off only, origin descendants.
- It expands destination ancestors.
- It filters on active route, verified and listed company, and pickup/drop-off flag.
- It returns origin/destination specificity. `runMarketplaceSearch` keeps the highest `origin_specificity + destination_specificity` per provider, so a neighbourhood route beats an LGA route for the same provider.

This supports the required hierarchy: a neighbourhood pin matches the neighbourhood route and its parent LGA route; an LGA pin matches only LGA routes in pickup mode.

Drop-off gap: the query joins the branch with `LEFT JOIN` and filters only `r.dropoff_available = true`. A route with no `dropoff_branch_id`, or a branch that is inactive or deleted, can still appear, with empty branch name and address. The task requires a real facility. This is an additive filter in the same query, not a redesign.

### 2.4 Pricing and snapshots

- `PriceBooking` in `pricing_engine.go` owns all price rules.
- `BuildZoneRouteQuote` snapshots weight limits, size tiers, COD, volumetric weight and breakdown into each quote.
- `marketplace_quotes` stores `rate_snapshot`, `price_breakdown`, `package_snapshot`, labels and hub fields.
- `deliveries` stores `origin_geo_zone_id`, `destination_geo_zone_id`, `saved_route_id`, pickup/drop-off addresses and coordinates.
- These stay unchanged. New location fields are additive JSON only.

### 2.5 Existing Geoapify integration

| Where | Use |
|---|---|
| `frontend/app/utils/maps/geoapify.ts` | Browser adapter: map style, autocomplete, geocode, reverse geocode, routing. Calls Geoapify directly. |
| `publicConfig` (`handlers_booking_pages.go`) | Returns `map.provider`, `map.api_key` (`GEOAPIFY_API_KEY`), `map.style` to every visitor. |
| `useMapProvider.ts` | Loads public config for MapLibre maps. |
| `backend/internal/config/config.go` | `MAP_PROVIDER`, `GEOAPIFY_API_KEY`, `GEOAPIFY_MAP_STYLE`. |

There is no server adapter, no cost cap, no rate control, no health state, no resolution cache and no key separation. The current browser key is shared by map tiles, autocomplete, geocoding and routing.

Provider rules checked for this design:
- Geoapify Free: 3,000 credits per day, up to 5 requests per second, 1 request = 1 credit for autocomplete, geocoding and reverse geocoding. Free plan requires Geoapify and OpenStreetMap attribution. Daily quota is shared by all free projects in the account.
- Google Places API (New): Autocomplete (New) plus Place Details (New) with a session token; field mask is required; billing uses the highest SKU in the mask. Google permits storing Place ID indefinitely and lat/lng for up to 30 days. Google also forbids using Places lat/lng as input for point-in-polygon analysis. This is a conflict with the requested Google adapter; see section 8.

### 2.6 Admin settings and feature flags

- `platform_settings` is one row. It holds commission, partner carriers, Turnstile, booking account, chat grace, sections toggles.
- `GET /api/v1/admin/settings` and `PUT /api/v1/admin/settings` use `handlers` in `platform_settings.go`. PUT requires commission fields, so it fits the Commission page, not provider settings.
- Admin group uses `requirePlatformAdmin`. `requireAdminWrite` blocks support from writes. Writes call `service.Audit` and land in `audit_logs`.
- Admin settings pages live in `frontend/app/pages/admin/settings/`; navigation is in `layouts/admin.vue`.
- No generic feature flag exists. Existing switches are boolean columns in `platform_settings` and handler checks. Percentage rollout does not exist.

### 2.7 Boundary data audit (baseline)

| Question | Answer |
|---|---|
| What exists for LGAs? | Names only. 774 rows in `geo_zones` with UUID IDs. No polygon, no point, no bbox. |
| What exists for neighbourhoods? | Names only, created at runtime by providers. No seeded neighbourhoods. No shapes. |
| What exists for states? | Free-text state names in `geo_zones`, 37 distinct labels. No state ID for zones. |
| How many supported LGAs have polygons? | 0 of 774. |
| Which neighbourhoods are missing shapes? | All. The list of neighbourhoods in use needs a live DB query in Phase 1. |
| Abia | 17 LGA rows exist. No polygons. |

After import, Phase 1 produces `docs/geo-boundary-report.md` with:
- Source, version, licence, checksum and import date.
- Per state: LGA rows, polygons imported, unmatched or missing.
- Supported LGAs first (LGAs with at least one active listed provider route).
- Abia table with all 17 LGAs and polygon status.
- Neighbourhoods used by provider zones: shape type (polygon, point+radius, none).

---

## 3. Design

### 3.1 Principles

1. Geocoders give input and convenience only. Coordinates go through the BOL resolver. State, LGA and neighbourhood always come from BOL data.
2. Coordinates win. Geocoder address hints can break a tie or flag a mismatch. They never override a polygon result.
3. Never assign an uncertain zone silently. Ambiguous results need customer confirmation.
4. Matching and pricing stay as they are. The resolver only supplies zone IDs to the existing lane query.
5. Resolution is testable with no geocoder. Boundary data, resolver and lane matching are separate from provider calls.
6. Provider content stays inside its adapter. Only normalized objects and BOL-owned resolution data leave the adapter layer.

### 3.2 Resolver contract (Phase 1)

Input:

```
ResolveInput {
  lat, lng            float64
  hints               optional normalized address hints:
                      country_code, state, lga, locality, neighbourhood
  service_mode        pickup | dropoff (for coverage classification)
  side                origin | destination (for coverage classification)
}
```

Output:

```
ResolvedLocation {
  state_id              uuid
  lga_id                uuid | null
  neighbourhood_zone_id uuid | null
  resolved_zone_ids     []uuid   // most specific first; geo_zone ancestors only
  status                resolved | ambiguous | unsupported | unresolved
  confidence            float64  // 0..1
  method                string   // e.g. lga_polygon, neighbourhood_polygon,
                                 // neighbourhood_point_radius, lga_edge_hint_tiebreak,
                                 // geocoder_hint_disagrees, outside_nigeria, no_lga_polygon
  confirmed             bool     // true after customer confirms an ambiguous result
  candidates            []Candidate // only for ambiguous: zone id, label, reason
  flags                 []string // e.g. hint_lga_mismatch, lga_edge, overlapping_neighbourhoods
}
```

`resolved_zone_ids` holds `geo_zones` IDs only: `[neighbourhood_id, lga_id]` when a neighbourhood resolves, else `[lga_id]`. The state is not a `geo_zones` row; it is carried by `state_id`.

Status rules, in order:

| Status | Rule |
|---|---|
| `unresolved` | Point is outside Nigeria; or inside a supported state outline but outside every imported LGA polygon (boundary gap); or state mapping is missing. |
| `resolved` | Point is inside exactly one LGA in a supported state, further than 300 m from every LGA edge, hints do not disagree, and no overlapping neighbourhood shapes. A neighbourhood is set only when the point is inside its polygon, or inside its point+radius shape and unambiguous. A point+radius shape never resolves on its own when it overlaps another neighbourhood shape. |
| `ambiguous` | Point is within 300 m of an LGA edge; or inside overlapping neighbourhood shapes (including circles); or a hint names a different LGA/state/neighbourhood than the coordinates give; or more than one LGA polygon contains the point. Coordinates still decide the candidate. Hint may pick which candidate to show first. |
| `unsupported` | Point is inside Nigeria and outside every supported-state polygon (so no BOL provider state covers it), with `lga_id = null`; or the point is placed in an LGA where no active listed provider route covers that zone on the requested side and mode. An operating state or an ancestor LGA is not enough if no route matches the zone rules. |

`unsupported` needs provider coverage, so the pure geometry step returns `resolved`, `ambiguous` or `unresolved`. A separate `ClassifyCoverage` step adds `unsupported`. Both are in the resolver service and need no geocoder. The lane query stays the only matching source.

Edge tolerance: 300 m. Measure distance from the point to the nearest polygon edge. Use a local projection around the point to keep the calculation stable. The same tolerance applies to point+radius neighbourhood edges.

Confirmation: an ambiguous result returns a signed `location_token` with its candidates. The customer confirms a candidate or moves the pin. `POST /marketplace/address/confirm` accepts only the signed token and a candidate ID from that token. Search accepts only `resolved` or confirmed `ambiguous` locations. Unconfirmed ambiguous locations are rejected for search.

### 3.3 Data model additions (Phase 1)

All additions are additive. Existing provider zone and route tables keep their shape.

**`geo_states`** — canonical state identity.
Columns: `id uuid`, `code text unique`, `name text unique`, `country_code text default 'NG'`, timestamps. Seed from the 37 distinct `geo_zones.state` values, with official codes. The existing legacy `states` table stays untouched.

**`geo_zones.state_id`** — nullable FK to `geo_states`, backfilled by state name. Provider screens keep using `geo_zones.state` text. This gives the resolver a real `state_id` without changing route config.

**`geo_boundary_datasets`** — one row per import.
Columns: `id`, `kind` (`country`, `lga`, `neighbourhood`), `source` (`ocha_hdx`, `gadm`, `bol`), `version`, `licence`, `checksum`, `imported_at`, `notes`.

**`geo_country_boundaries`** — one row for `NG` with GeoJSON polygon and bbox. It is used only to tell inside Nigeria from outside.

**`geo_state_boundaries`** — one row per supported state (a state with at least one active listed provider route). It is used to tell an unsupported state from a boundary gap inside a supported state. Columns: `state_id uuid primary key references geo_states`, `dataset_id`, `geometry jsonb`, bbox columns, `simplified boolean`, `imported_at`.

**`geo_lga_boundaries`** — one row per LGA in a supported state only.
Columns: `geo_zone_id uuid primary key references geo_zones`, `dataset_id`, `official_state`, `official_lga`, `geometry jsonb` (GeoJSON MultiPolygon), `min_lat`, `min_lng`, `max_lat`, `max_lng`, `simplified boolean`, `imported_at`. Re-run the import when a new state gets its first provider route.

**`geo_neighbourhood_shapes`** — one row per neighbourhood zone.
Columns: `geo_zone_id uuid primary key references geo_zones`, `dataset_id` nullable, `shape_kind` (`polygon` | `circle`), `geometry jsonb` nullable, `center_lat`, `center_lng` nullable, `radius_m` nullable, `source` (`bol_polygon`, `bol_point_radius`), `confidence` numeric, `updated_by`, timestamps. Check constraint forces polygon fields for `polygon` and centre/radius for `circle`.

**`geo_neighbourhood_shape_suggestions`** — provider-submitted shapes for admin review. Columns: `id`, `company_id` (provider), `geo_zone_id` (existing neighbourhood, LGA, or proposed name under an LGA), `shape_kind`, `geometry` or centre/radius, `note`, `status` (`pending` | `approved` | `rejected`), `reviewed_by`, `reviewed_at`, `created_at`. Only an approved suggestion writes to `geo_neighbourhood_shapes` and bumps the boundary version. Pending or rejected suggestions never affect resolution.

**`geo_boundary_version`** — one row, `version bigint`, `updated_at`. The import command and any shape edit bump it in the same transaction. Cache reads compare this version.

**`location_resolution_cache`** — Phase 1 coordinate cache.
Columns: `cache_key text primary key` (`coord:<lat rounded>:<lng rounded>`), `boundary_version bigint`, `result jsonb` (BOL resolution only), `expires_at` (30 days), `created_at`. Invalidate by version check; a background job deletes expired rows. Provider-keyed cache entries are added in Phase 2 with `provider` and `provider_place_id` columns and a unique key on both.

Geometry storage: GeoJSON in `jsonb` with bbox columns, point-in-polygon and edge distance in Go. No PostGIS dependency. A bounding-box prefilter runs before polygon tests. Only supported states are imported, so the data set is small. The resolver sits behind a `BoundaryRepository` interface, so a later move to PostGIS is a swap, not a rewrite. Reconsider PostGIS if many more states are added or admins need to draw polygons with spatial queries.

### 3.4 Boundary import and mapping (Phase 1)

1. Load Nigeria ADM0 and the ADM1/ADM2 for supported states from OCHA/HDX (primary). Use geoBoundaries `gbOpen` as the fallback for LGAs the primary source misses, and record the source per row. Do not use GADM: its licence restricts commercial use. GeoBoundaries `gbOpen` is CC BY 4.0 and allows commercial use with attribution (verified on geoboundaries.org and its licence file). OCHA/HDX datasets have per-dataset licences; the import must read and record the licence field, and the report must list it. Attribution text for any geoBoundaries row goes in the report and the Privacy/credits page.
2. Match each ADM2 row to an existing `geo_zones` LGA row by state and normalized LGA name. Maintain an explicit alias table in the import code for known differences (for example `Osisioma Ngwa` vs `Osisioma`, `Umu Nneochi`, names with apostrophes or slashes). Never auto-assign an unmatched LGA by fuzzy score; leave it unmatched and put it in the report.
3. Do not invent or rename LGA rows to force a match. If the dataset has an LGA BOL lacks, report it. If BOL has an LGA the dataset lacks, report it and leave it without a polygon. A point in a supported state but outside every imported LGA polygon returns `unresolved` (boundary gap); the UI falls back to pin/manual. A point outside every supported-state outline returns `unsupported`.
4. Store source, version, licence, checksum and import time. Simplify only to a tolerance well below 300 m (target 10 m) and keep that fact in the dataset row.
5. Neighbourhood shapes: start with neighbourhood zones that appear in active provider routes. For each, add a BOL-maintained polygon where available; otherwise use centre point + radius and mark confidence lower. No shape means the resolver can resolve only the LGA, never the neighbourhood.
6. Run a validation query after import: every `geo_lga_boundaries` row must join to a `geo_zones` LGA; report duplicate official names, invalid geometry, missing state mapping, and polygons that overlap more than 300 m into a neighbour.
7. Import is a Go command under `backend/cmd/geoimport`, not a SQL migration, because the GeoJSON is large. Migrations create tables; the command loads data and can be re-run safely.

---

### 3.5 Geocoder adapter (Phase 2)

One interface in `backend/internal/geocoder`:
```
type Provider interface {
  Name() string
  Autocomplete(ctx, query string, session Session, bias Bias) ([]Suggestion, error)
  Details(ctx, suggestionID string, session Session) (Place, error)
  Reverse(ctx, lat, lng float64) (Place, error)
  Health(ctx) Health
}
```

Normalized objects:

```
Suggestion { suggestion_id, primary_text, secondary_text }
Place {
  provider, provider_place_id, formatted_address, lat, lng, name
  components_hint { country_code, state, lga, locality, neighbourhood, postal_code }
}
Health { status: ok | degraded, reason, checked_at }
```

Rules:
- No provider-specific field leaves an adapter. Search code uses only normalized objects.
- All adapters filter and flag to country `NG`. A place with a non-NG country code returns `unresolved` with flag `outside_nigeria`; it is not shown as a selectable result.
- Bias comes from the server: the bounding box of states with active listed provider routes (cached a few minutes). It never excludes other Nigerian places.
- Expose `suggestion_id` to the browser only as a server-signed opaque token. The token contains provider, provider place ID, address session ID and expiry, signed with a server secret. The browser cannot change the place ID.
- `Details` accepts only the server-verified token, not raw provider text.

**GeoapifyAdapter (default)**
- Reuses the request shape and response mapping of the existing `frontend/app/utils/maps/geoapify.ts` (autocomplete, geocode/search, reverse). It is ported to Go behind the interface; the map provider stays for tiles and routing. Behaviour and field mapping stay the same.
- Autocomplete: `GET /v1/geocode/autocomplete`, `text`, `filter=countrycode:ng`, `bias` toward supported states, `lang=en`, limit 5.
- Details: return the suggestion payload cached server-side in the address session for a short time (no extra credit). On a cache miss call Geoapify place details or geocode by `place_id`. The response mapping is the same as the existing browser adapter.
- Reverse: `GET /v1/geocode/reverse` with lat/lon, `lang=en`. Reverse is used only to make a readable pin label. Zone resolution never needs reverse: the pin coordinates go straight to the BOL resolver. If reverse fails or times out, show the coordinates and the resolved zone name.
- Daily credit cap: local counter, default `GEOAPIFY_DAILY_CREDIT_CAP=2400` (about 80% of the free 3,000). The cap covers autocomplete, details, reverse and health-check calls. The counter is a lower bound because Geoapify counts all APIs in the account, including map tiles and routing on the browser key.
- Reset time: Geoapify's public docs and pricing FAQ say credits are counted "per 24 hours" into "Daily API usage" but do not publish the exact reset hour or time zone. The local counter uses the UTC day as an operational boundary. On a 429 or cap error, mark the provider `degraded`; auto-switch reverts on the first successful provider call after the day boundary (a health probe), not on an assumed clock time. Confirm the exact reset time in the Geoapify account dashboard or with Geoapify support before enabling auto-switch.
- Rate limit: token bucket at 5 requests per second for the whole server (configurable). On limit or 429 return a degraded error so the fallback chain runs.
- Attribution: when Geoapify is the active provider, show Geoapify and OpenStreetMap attribution near the address field. The UI needs it on the Free plan.

**GoogleAdapter (built, disabled at launch)**
- The adapter stays in the code behind a disabled flag (`GOOGLE_PROVIDER_ENABLED=false` by default). It is hidden in admin settings until legal sign-off. The admin API rejects `google` as active or fallback while the flag is off. The provider switch code remains built and tested with fixtures.
- Autocomplete (New): `POST https://places.googleapis.com/v1/places:autocomplete` with `input`, `sessionToken`, `includedRegionCodes: ["ng"]`, `locationBias` around supported states, and a field mask for suggestion place ID, main text and secondary text.
- Place Details (New): `GET https://places.googleapis.com/v1/places/{placeId}` with the same `sessionToken` and field mask `id,formattedAddress,location,addressComponents,displayName` only. `sessionToken` groups autocomplete and details into one session. A new token starts after details.
- Reverse: not used. Pin-drop reverse always uses Geoapify and never depends on the active forward provider. The Google adapter's `Reverse` stays disabled until legal sign-off.
- Launch rule: Google is not selectable. If it is enabled later, it needs legal sign-off, a Google map for Google sessions, and the required Google attribution. Do not show Google Places content on the MapLibre/Geoapify map.
- Terms: store only Place ID, lat/lng (max 30 days) and BOL's own resolved data. Never cache `formattedAddress`, `displayName`, address components or suggestion text. The legal question about point-in-polygon with Places coordinates remains open for any future Google launch.

### 3.6 Sessions, validation and abuse control

Address session:
- `POST /marketplace/address/autocomplete` is the first call. On the first call without a session, the server creates an address session using the effective active provider and sets an HttpOnly cookie, or returns a `session_token` for signed-in users.
- Session binds to one provider and one provider session token (Google UUID v4, or a server token for Geoapify). Default lifetime 30 minutes.
- When the admin switches provider, existing sessions keep their bound provider. New sessions use the new active provider. Details calls check `session.provider == requested provider`; a mismatch is rejected with 409. The client sends `provider` so this check is possible; the server never trusts it over the session binding.
- Client input for autocomplete: `query`, `session_token` (optional), `provider` (optional on first call). Min 3 characters after trim, max 120. Server never accepts coordinates or zone IDs here.
- Client input for details: **only** `suggestion_id`, `provider`, `session_token`. The server fetches details through the active adapter for that session, resolves the zone, and ignores all zone IDs the client may send. If any zone ID field is present in the request, reject with 400 to make the contract explicit.
- Client input for reverse (pin drop): `latitude`, `longitude`, `provider`, `session_token`. This is the only public call that takes coordinates, because the pin is the input.

Controls:
- Client: 300 ms debounce, minimum 3 characters, `AbortController` cancels an older in-flight request when the next starts, and a request ID on every search. A response is applied only if its request ID is the latest.
- Server: existing `ratelimit.Limiter` (Redis or local fallback). Limits: per IP and per session for guests, per user for signed-in customers. Suggested starting values: autocomplete 10 per minute per session, 60 per minute per IP; details/reverse 20 per minute per session, 60 per minute per IP; address search 30 per minute (same as today). Limits are config values.
- Provider global guard: Geoapify 5 requests per second token bucket and daily credit counter. Google gets request counting and an optional daily request cap; Google Cloud quotas remain the billing guard.
- Require a selected suggestion: no free-text search. Search accepts signed location tokens only.

Keys (confirmed):
- Server keys live in environment or secret storage only, never in DB and never returned by admin APIs.
- `GEOAPIFY_API_KEY` becomes the server-only search key. Add `GEOAPIFY_MAP_API_KEY` for browser map tiles/style, with the Geoapify key restricted to BOL domains/referrers. Until the map key is set, the deploy step keeps the current public map behaviour to avoid a map outage, then removes search use from the browser key.
- `GEOAPIFY_DAILY_CREDIT_CAP=2400` covers search-side calls: autocomplete, details, reverse and health checks. Map tiles and routing stay on the browser key under the same account quota.
- `GOOGLE_MAPS_SERVER_KEY`: not required at launch. When the Google flag is enabled later, use an IP-restricted and API-restricted server key (Places API (New)). If a Google map is used for Google sessions, use a separate referrer-restricted browser key. No Google key is shown or required while Google is disabled.
- Key presence, not the key value, is shown in the admin status panel.

### 3.7 Caching, timeouts and fallback chain

Cache:
- Provider-keyed cache: key `(provider, provider_place_id)`, value is BOL data only: `state_id`, `lga_id`, `neighbourhood_zone_id`, `resolved_zone_ids`, `status`, `method`, `confidence`, `boundary_version`, `expires_at`. TTL 30 days. No formatted address, display name, suggestion text or address components.
- Coordinate cache: key is rounded coordinates (4 decimal places, about 11 m). Same BOL-only value. TTL 30 days.
- Cache never crosses providers. A Google-keyed entry is never read for Geoapify, and the reverse.
- Boundary update: every cache row stores `boundary_version`. A read with an older version is a miss and is recomputed. Cache is keyed by provider, so no cross-provider reuse.
- Google coordinate cache is kept at or below 30 days. Google Place ID may be stored longer, but the product TTL is 30 days, so the cache expires and details are fetched again.
- Geoapify keys may cache BOL data. Geoapify suggestion payloads stay only in the session cache (minutes), not the 30-day cache.

Timeouts:
- Provider call: 1.5 s (autocomplete, details, reverse).
- Resolution: 500 ms. In-memory boundary lookup should be much faster; a timeout marks the step failed.
- Overall search: existing 4 s in `marketplaceSearch`.

Fallback chain, in order:
1. Configured fallback provider, if one is set and enabled. This starts a new session on the fallback provider and repeats the query. A fallback provider never accepts the failed provider's suggestion ID, because suggestion IDs and session tokens are provider-specific. At launch Google is disabled, so no provider fallback exists; the fallback list is empty until a second provider is enabled.
2. Drop a pin on the map. Resolve the pin coordinates against the BOL polygons first. Geoapify reverse geocoding only makes the address label; if it fails, show the coordinates and resolved zone name.
3. Manual state/LGA/neighbourhood picker (existing form). No customer is blocked.

Failure cases that trigger the chain: timeout, network error, 429, daily cap reached, `degraded` health, provider returns no suggestions for the query, or details fails.

Auto-switch on cap (optional, default off; available only when an enabled fallback provider exists): when on and the active provider reaches its daily cap, new sessions use the fallback provider as the effective provider. The saved active setting never changes. The switch is logged, the admin is notified (in-app notification and email to platform admins), and the admin status panel shows `auto-switched` with the reset time. Revert is automatic and temporary: the first successful provider health check after the daily reset returns new sessions to the saved active provider, and another notification is sent. For Geoapify, the exact reset hour is not published in its public docs (see 3.5), so the revert uses the first successful health probe after the UTC day boundary, not a fixed clock hour. Confirm the reset time with Geoapify before enabling auto-switch.

### 3.8 Search orchestration (no matching change)

New endpoint `POST /api/v1/marketplace/address/search`. It takes `origin_location_token`, `destination_location_token`, package fields, `service_mode`, `pickup_required`, `delivery_required`, `sort` and `request_id`. It does not accept zone IDs, coordinates or address text. Extra fields named like zone IDs are rejected.

Steps:
1. Verify signed location tokens and expiry. Tokens must be `resolved`, or confirmed `ambiguous`, and marked for the correct side (origin/destination).
2. Load BOL resolution for each token (from the token or cache). Ignore any provider place label for matching.
3. Call `ListMarketplaceZoneRoutesForLane` with the most specific resolved zone ID for each side. This is the first ID in `resolved_zone_ids`. The existing recursive query already adds ancestors for pickup and destination, and adds origin descendants for drop-off. Calling once per ancestor would widen drop-off eligibility, so only the most specific ID is passed. The full `resolved_zone_ids` list is kept for display, cache and audit.
4. Keep the existing specificity filter, service option logic and `BuildZoneRouteQuote` unchanged. Quote expiry, ranking, eligibility rules, restrictions and price snapshot stay as they are.
5. Save search and quotes with additive location snapshots. Search log records `search_path = 'address'`, `request_id`, provider per side, resolved zone IDs and status.
6. Return the same quote shape as today, with additive `meta.location` and `meta.request_id`.

The manual path stays `POST /api/v1/marketplace/search` and keeps its contract. Both handlers share `runMarketplaceSearch`; only location lookup before it differs.

Drop-off facility filter: add a boolean argument `require_dropoff_facility` to the lane query (or a new query with the same body). When true and mode is `dropoff`, require `r.dropoff_branch_id IS NOT NULL`, an active, non-deleted branch with `hub.company_id = c.id`. The selected quote shows that branch name and address. Grouping and ranking stay as today; the facility comes from the winning route. Apply this to both paths, because the current manual path also shows drop-off without a facility. This is the one eligibility correction. Existing route rows and config do not change.

Unsupported and no-lane cases are different:
- `unsupported`: no provider covers the resolved location on its side for the mode. Show the unsupported message and coverage preview. Do not run lane search with no provider on one side.
- Both sides supported but no direct lane: existing behaviour. Show the existing provider suggestions for each covered end, marked indicative and non-bookable.

### 3.9 Admin setting and switching (Phase 3)

New one-row table `location_provider_settings`:
`id boolean primary key default true`, `active_provider text not null default 'geoapify' check in ('geoapify','google')`, `fallback_provider text null check in ('geoapify','google')`, `auto_switch_on_cap boolean not null default false`, `updated_at`, `updated_by`. Check constraint: fallback is null or different from active. No keys in this table.

Rollout columns on `platform_settings`: `address_search_rollout_percent smallint not null default 0 check between 0 and 100`. 0 is off, 100 is on. Manual form is always available as fallback and control group.

Admin page: `Admin > Settings > Location provider` at `/admin/settings/location`. Existing settings nav in `layouts/admin.vue`; existing page patterns from `settings/booking.vue`.

Content (launch state):
- Active provider: Geoapify only while `GOOGLE_PROVIDER_ENABLED=false`. The switch stays built; Google appears only after the flag is turned on in a later release with legal sign-off.
- Fallback provider: None at launch. The control exists and lists only enabled providers. It cannot equal active. With Google disabled, fallback is pin-drop then manual picker.
- Auto-switch on Geoapify cap checkbox: shown only when an enabled fallback provider exists. At launch it is hidden or disabled with a note that no fallback provider is enabled.
- Save button. Server rejects a switch to a provider with no key configured, or to a disabled provider. UI shows a warning and disables Save in that case.
- Status panel per provider: API key configured (yes/no), last health check, errors in the last 24 hours, usage today (Geoapify credits against cap, Google requests). Usage text says the local counter is a lower bound for Geoapify because the account quota is shared with maps. Never show key values.
- Test connection button: runs `Ariaria Market, Aba` through the selected provider (autocomplete, details, resolve) and shows normalized result and resolved zone. Works before saving. Does not change settings.
- Support role: read-only, same as other settings pages. Server checks admin write.

APIs:
- `GET /api/v1/admin/settings/location-provider` returns settings, key-present flags, status, usage, rollout percent and `enabled_providers` (launch: `["geoapify"]`).
- `PUT /api/v1/admin/settings/location-provider` saves active, fallback and auto-switch. Audits action `admin.location_provider_updated` with actor, time, IP, user agent, old and new values. Rejects missing key for the target active provider with 422 `provider_key_missing`, and rejects a disabled provider with 422 `provider_disabled`.
- `POST /api/v1/admin/settings/location-provider/test` runs the sample through a named provider and returns normalized result + resolver result. Does not save.
- `GET /api/v1/admin/settings/location-provider/analytics` returns Phase 3 analytics split by provider (or a general admin analytics endpoint).
- Existing `GET/PUT /admin/settings` stays for commission and other settings.

Switching rules:
- New session reads the active provider at session creation. In-flight sessions keep their bound provider and finish there, unless that provider fails; then the fallback chain runs.
- Saved quotes and bookings keep their own location snapshot and provider fields. A switch never edits them.
- Cache is keyed by provider, so results never cross providers.
- Audit log writes old and new values. Auto-switch events are logged with `admin.location_provider_auto_switched` and actor `system`; revert events with `admin.location_provider_auto_reverted`. Admins get an in-app notification and email on both events. The saved active setting never changes during auto-switch.

### 3.10 Search UI (address-first path)

Landing page and shared search use a new address-first form behind the rollout flag. The manual form stays as a link: `Enter address manually`.

Flow per address (origin and destination):
1. Text field with 300 ms debounce and minimum 3 characters. Suggestion list shows `primary_text` and `secondary_text`. Show provider attribution.
2. On select, call details. Show a loading row while the server resolves.
3. Result by status:
   - `resolved`: compact summary `Neighbourhood, LGA, State` and optional map pin preview. Customer can continue.
   - `ambiguous`: show a map with a draggable pin and the prompt `We read this as [LGA / neighbourhood]. Is that right?` Actions: `Yes, that's right` (confirm) or move pin (server re-resolves). Confirm is required before search.
   - `unsupported`: show `We don't have providers covering this area yet`. Show coverage preview and lane-end suggestions as non-bookable indicative ranges. Log the search as a demand signal. Do not show quotes.
   - `unresolved`: show `We couldn't place that address. Try a different address or drop a pin on the map.` Offer pin drop and manual picker.
4. Fallback UI: pin drop on the MapLibre map. The pin coordinates resolve against BOL polygons first. Geoapify reverse geocoding only produces the label; if it fails, show the coordinates and the resolved zone name. Then manual state/LGA/neighbourhood picker.
5. Search button sends signed location tokens and package details to `/marketplace/address/search`. Show quotes in the existing result components with no change to pricing or ranking UI.
6. Stale response guard: each search has a `request_id`. A response whose ID is not the latest is ignored. Autocomplete also aborts older requests.

Consent wording near the form: `We use your address to find pick-up and drop-off areas. For guest searches, we keep location details for 90 days, then delete them or make them approximate.` Link to Privacy Policy. Final legal copy needs approval.

Map: reuse MapLibre and existing map components (`MapPinAdjuster`, `useMapProvider`) for the ambiguous and pin-drop views. The provider search calls go through BOL. The map tiles stay on the existing Geoapify map style. Geoapify-only at launch means no mixed-provider map. If Google is enabled later, Google sessions must use a Google map with Google attribution; do not show Google Places content on the MapLibre map.

Accessibility: keyboard-operable suggestion list with `role=listbox` / `role=option`; status messages announced with `role=status`; the pin has a keyboard-accessible move option or the manual picker remains reachable.

### 3.11 Analytics and privacy

New table `address_search_events` (Phase 2/3), one row per meaningful step:
`id`, `request_id`, `session_hash`, `customer_id nullable`, `provider`, `event` (`autocomplete`, `suggestion_selected`, `resolved`, `ambiguous`, `unsupported`, `unresolved`, `pin_drop`, `manual_fallback`, `provider_error`, `provider_timeout`, `search_completed`), `rank_selected`, `suggestion_count`, `status`, `method`, `latency_ms`, `error_code`, `fallback_step`, `result_count`, `created_at`.

Metrics split by provider:
- Suggestion hit rate (sessions with a selected suggestion / sessions with autocomplete).
- Selected-in-top-3 rate.
- Resolution status counts and rates (resolved, ambiguous, unsupported, unresolved).
- Ambiguous and unresolved rates.
- Pin-drop and manual-fallback usage.
- Provider errors and timeouts.
- Latency (p50/p95 for autocomplete, details, resolve).
- Searches ending with zero providers, split by unsupported vs no direct lane.

A new admin report compares providers on real traffic. Demand signals: unsupported searches are counted by state/LGA/zone (zone IDs only where known; state/LGA label allowed) so admins can see uncovered areas.

Privacy:
- No raw guest address text in analytics events. Events hold zone IDs, status, provider and latency.
- Guest search logs: apply the 90-day rule by anonymising, not deleting the search row. Clear address strings and query text, round coordinates to 2 decimal places (about 1 km), and keep zone IDs, status, provider, method and counts. Applies to `marketplace_search_logs.search_metadata` and `address_search_guest_locations` (or equivalent temporary exact-location table).
- Unselected guest quote snapshots: delete them after 90 days. A scheduled job uses the existing booking job ticker. Delete quote rows that are guest-only, not selected, and not tied to a booking, including their `package_snapshot` address/coordinate data. Keep aggregate counters.
- Quotes tied to a booking are not touched by the 90-day job. They are part of the booking record and follow the business, dispute and legal retention period. The same applies to signed-in customer booking data.
- Check the Nigeria Data Protection Act 2023 with counsel before launch. State each retention period in the Privacy Policy: guest search log anonymisation at 90 days, unselected guest quote deletion at 90 days, and booking-linked records for the business/legal period.
- Share only the zone and the address details one leg needs with a provider or partner. Do not send geocoder place IDs, hints, raw autocomplete text or provider keys.
- Provider caches hold BOL data only, as described in 3.7.
- Guest data consent wording sits near the form and links to Privacy Policy. Update `privacy.vue` to name the active address provider (Geoapify at launch), the 90-day guest rules, and the booking-record retention rule. Final copy needs legal approval.

### 3.12 Rollout and backward compatibility

- `platform_settings.address_search_rollout_percent`: 0, 10, 50, 100. Admin can set any whole number 0-100. UI presets 0/10/50/100.
- Bucket: deterministic hash of `user_id` for signed-in customers, else a guest cookie value (existing `bol_marketplace_guest` or a new `bol_address_guest` cookie). The same visitor stays in the same bucket. The bucket is computed server-side and returned in public config or the first address endpoint. No client-side random choice.
- Control group: visitors outside the bucket see the manual form. Every address-first visitor can still open the manual form as fallback. This keeps a control group for comparison.
- Old and new paths both use `ListMarketplaceZoneRoutesForLane`, `BuildZoneRouteQuote`, the pricing engine and quote snapshots. For a comparison period, log matched provider sets from both paths for the same lane and package in `address_search_events` (or a comparison table) and show differences in admin analytics. This is read-only; it does not change matching.
- Saved addresses, recurring shipments and prefilled `MarketplaceSearchPayload` keep zone IDs. They keep working through the manual path. If an address-first customer saves a location, store the resolved zone IDs plus lat/lng; on reuse, re-resolve from coordinates through the resolver. Old payloads need no forced rewrite.
- Booking payload additions are additive: `location_snapshot` on `marketplace_quotes` and `deliveries`, with old rows defaulted to `{"mode":"manual","legacy":true}` by migration. Quote and booking readers treat a missing or legacy snapshot as manual. Existing API fields keep their shape.
- Ship behind the flag: Phase 1 has no UI. Phase 2 ships flag off. Then 10%, 50%, 100%. Keep the manual form after 100%.

---

## 4. Migration plan

Latest migration in the repo is `000066`. New migrations are additive. Boundary GeoJSON is loaded by a command, not a migration.

### Phase 1 — boundary data and internal resolver

Migrations:
- `000067_geo_boundaries.up.sql`: `geo_states`; `geo_zones.state_id`; `geo_boundary_datasets`; `geo_country_boundaries`; `geo_state_boundaries` (supported states only); `geo_lga_boundaries` (supported states only); `geo_neighbourhood_shapes`; `geo_neighbourhood_shape_suggestions`; `geo_boundary_version`; `location_resolution_cache`; indexes on bbox and `expires_at`. Down migration drops only these new objects and the `state_id` column.
- Seed `geo_states` from 37 distinct `geo_zones.state` values with official codes; backfill `geo_zones.state_id`. Normalise text drift (for example `Abia State` to `Abia`) by explicit mapping, then keep state text for provider screens. No route or zone row is renamed.

Code and data:
- `backend/internal/geo`: boundary repository interface with JSONB + Go implementation, bbox prefilter, point-in-polygon, edge distance, resolver, coverage classifier, cache.
- `backend/cmd/geoimport`: OCHA/HDX primary, geoBoundaries `gbOpen` fallback, alias map, source/version/licence/checksum record, validation, report. Computes supported states from active listed provider routes and imports only those states. A new supported state requires a re-run.
- Shape editing: admin tool to set a neighbourhood polygon or centre+radius (default 400 m, editable 150 m to 1,000 m). Providers can suggest a new neighbourhood shape for admin approval; a suggestion does not change resolution until approved. No provider UI change to zones or routes.
- `docs/geo-boundary-report.md` generated from the import and live DB.

Tests:
- Resolver unit tests with synthetic Nigeria/LGA/neighbourhood geometry, no geocoder and no network.
- Boundary import test with a small fixture (two states, four LGAs): counts, aliases, unmatched report, checksum.
- Cache tests: 30-day TTL, provider key isolation (added when provider cache exists), invalidation after boundary version bump.
- Lane query integration tests for neighbourhood route vs LGA route and LGA route serving a neighbourhood pin.

Gate: boundary report and resolver contract reviewed before Phase 2.

### Phase 2 — geocoder adapter and search UI

Migrations:
- `000068_address_search_sessions.up.sql`: `address_search_sessions` (id, handle hash, provider, provider_session_token, expires_at, degraded, created_at, last_used_at); `provider_usage_daily` (provider, day, requests, errors, timeouts, cap_hit, updated_at, unique provider+day); `provider_health_checks` (provider, checked_at, status, reason, latency_ms). Add provider/place key columns to `location_resolution_cache` if not included in Phase 1.
- `000069_address_search_payloads.up.sql`: `address_search_events`; `address_search_guest_locations`; additive columns on `marketplace_search_logs` (`request_id`, `search_path`, `origin_geo_zone_id`, `destination_geo_zone_id`, `location_provider`, `fallback_used`); `location_snapshot jsonb not null default '{"mode":"manual","legacy":true}'` on `marketplace_quotes` and `deliveries` with existing rows set to the legacy value. Indexes on `request_id`, provider+created_at, guest expiry.

Code:
- `backend/internal/geocoder`: `Provider` interface, normalized types, signed suggestion tokens, Geoapify adapter (port of existing mapping, including reverse for labels), Google adapter (Places New autocomplete/details, behind `GOOGLE_PROVIDER_ENABLED=false`, reverse disabled), health.
- `backend/internal/httpapi/handlers_address_search.go`: autocomplete, details, reverse, confirm, address search. Public routes in `api.go` with rate limits and optional auth.
- Provider cost guard: daily counter, Geoapify 2,400 cap and 5 rps bucket, 429/cap degraded state, temporary auto-switch with health-probe revert, optional per-provider request cap for Google when enabled.
- `runMarketplaceSearch` refactor: extract the lane/quote body so both search handlers call it. No matching or pricing changes.
- Lane query: `require_dropoff_facility` filter.
- Frontend: address autocomplete component, status cards, map pin confirm and fallback, request ID guard, attribution, consent text, manual fallback link. Use in `ShippingRateSearch.vue` and landing search wrappers. Extend `types/marketplace.ts` additively.
- Config: `GEOAPIFY_DAILY_CREDIT_CAP=2400`, `GEOAPIFY_API_KEY` (server), `GEOAPIFY_MAP_API_KEY` (browser, domain-restricted), `GOOGLE_PROVIDER_ENABLED=false`, optional `GOOGLE_DAILY_REQUEST_CAP` when enabled, `ADDRESS_SEARCH_TOKEN_SECRET` (or existing secret), rate limit env values; keys as in 3.6.
- `public/config` adds address rollout state and attribution/provider label, never keys.

Tests: see section 6.

Gate: demo with flag on a staging or preview bucket; provider cost and latency reviewed before Phase 3.

### Phase 3 — admin setting, fallbacks and analytics

Migrations:
- `000070_location_provider_settings.up.sql`: one-row `location_provider_settings`; `platform_settings.address_search_rollout_percent` default 0; check constraints. Down migration removes only these.

Code:
- Admin APIs and `/admin/settings/location.vue`, nav entry, status panel, test connection, save guard and audit.
- Fallback chain in address endpoints: enabled fallback provider (none at launch), pin, manual. Auto-switch logic on daily cap: temporary, automatic revert after reset, admin notification on switch and revert, saved active never changed.
- Analytics aggregation and admin report; demand-signal view; old-vs-new provider comparison.
- Admin UI hides Google while the flag is off; API rejects disabled providers.
- Privacy retention job in the existing booking job ticker: anonymise guest search logs at 90 days, delete unselected guest quote snapshots at 90 days, skip booking-linked records. Update Privacy page and state retention periods.
- Rollout control in admin settings (0/10/50/100).

Gate: staged 10% rollout with metrics review, then 50%, then 100%.

---

## 5. API changes (summary)

| Endpoint | Phase | Auth | Input | Output |
|---|---|---|---|---|
| `POST /api/v1/marketplace/address/autocomplete` | 2 | optional auth, rate limit | `query`, `session_token?`, `provider?` | `session_token`, `provider`, `suggestions[]`, `request_id` |
| `POST /api/v1/marketplace/address/details` | 2 | optional auth, rate limit | **only** `suggestion_id`, `provider`, `session_token` | `location_token`, display fields, resolved location, `requires_confirmation`, `coverage` |
| `POST /api/v1/marketplace/address/reverse` | 2 | optional auth, rate limit | `latitude`, `longitude`, `provider`, `session_token` | same as details |
| `POST /api/v1/marketplace/address/confirm` | 2 | optional auth, rate limit | `location_token`, `candidate_id` | confirmed `location_token` + resolved location |
| `POST /api/v1/marketplace/address/search` | 2 | optional auth, rate limit | signed location tokens, package, mode, flags, `sort`, `request_id` | existing quote response shape + `meta.request_id`, `meta.location` |
| `GET /api/v1/public/config` | 2 | public | none | additive `address_search` block: enabled for this visitor, provider label, attribution text; no keys |
| `GET /api/v1/admin/settings/location-provider` | 3 | platform admin | none | settings, key-present flags, status, usage, rollout |
| `PUT /api/v1/admin/settings/location-provider` | 3 | platform admin write | `active_provider`, `fallback_provider`, `auto_switch_on_cap` | saved settings; 422 when target key missing or provider disabled; audited |
| `POST /api/v1/admin/settings/location-provider/test` | 3 | platform admin | `provider` | normalized sample result + resolved zone |
| `GET /api/v1/admin/settings/location-provider/analytics` | 3 | platform admin | `from`, `to` | provider-split analytics and demand signals |

Unchanged endpoints: `POST /marketplace/search` (manual), coverage, providers, quote fetch/select, admin settings for other pages.

---

## 6. Test plan

Adapter contract tests (no live calls):
- Geoapify and Google adapters return the same normalized shape for autocomplete and details from recorded fixtures. Reverse contract is tested for Geoapify; Google reverse is disabled at launch.
- Non-NG results are filtered or flagged.
- Tampered suggestion token is rejected. Place ID / zone ID in client request cannot change resolution.
- Google details request uses the exact field mask and sends the session token. New token after details. The adapter is unreachable while `GOOGLE_PROVIDER_ENABLED=false`.
- Geoapify 429, daily cap and rate limit map to a degraded error; Google timeout and quota errors do the same when enabled.
- Geoapify cap counts autocomplete, details, reverse and health calls; reverse failure still returns coordinates and the resolved zone label.

Resolver tests (no geocoder, synthetic boundary fixtures):
- Clear address resolves to the correct state, LGA and neighbourhood with each provider fixture.
- Provider omits the LGA; coordinates resolve it.
- Provider returns the wrong LGA; coordinates win, result is flagged and ambiguous.
- Pin on or near an LGA edge (inside 300 m) is ambiguous.
- Address outside Nigeria is unresolved. Address in a supported state but outside imported LGA polygons (boundary gap) is unresolved. Address in Nigeria outside all supported-state polygons is unsupported.
- Neighbourhood route overrides the LGA route; LGA route serves a neighbourhood pin.
- Overlapping neighbourhood shapes are ambiguous until confirmed. A point+radius shape that overlaps another circle never resolves on its own.
- Point+radius radius is clamped to 150 m to 1,000 m; default is 400 m.

API and integration tests:
- Details accepts only `suggestion_id`, `provider`, `session_token`; zone IDs sent by the client are rejected or ignored.
- Details with a provider name different from the session binding is rejected; in-flight session finishes on the old provider.
- Admin switches provider: new sessions use it; old sessions still use the old one; saved quotes unchanged. At launch Google is hidden and rejected as active or fallback while the flag is off.
- Switch blocked when target provider has no key; non-admin cannot change the setting; change is audited with old and new values.
- Active timeout, error, rate limit 429 and Geoapify daily cap: fallback chain works. With Google disabled and no fallback provider, pin and manual fallback work.
- Auto-switch on cap when enabled (only with an enabled fallback provider); no switch when disabled; saved active setting unchanged; admin notified on switch and revert; automatic revert after health probe succeeds after reset.
- Two quick searches with a changed address: older response is dropped (request ID guard).
- Pickup vs drop-off eligibility. Drop-off requires an active facility owned by the provider; operating area alone does not count. Provider with multiple routes/facilities shows the facility of the winning route. Provider whose state matches but has no route does not appear.
- Existing weight, package type, category restriction, pricing, ranking, quote expiry and 4-second timeout behaviour stays unchanged (reuse existing tests).
- Cache is keyed by provider and invalidated after a boundary version update; cross-provider read is impossible.
- Manual search path keeps its contract; legacy quote/booking payloads read as manual.
- Guest retention job: anonymises guest search logs older than 90 days; deletes unselected guest quote snapshots older than 90 days; leaves booking-linked quotes and newer rows untouched.

Frontend checks (smallest useful checks, not broad suites):
- Component test or typecheck for debounce, min length, abort, stale response guard.
- A visual check of the page is listed as a user check after build.

---

## 7. Risks and compliance notes

1. **Google Places terms.** Google's Places API policies restrict use of Places content, including use of coordinates for point-in-polygon and display with a non-Google map. This is why Google is disabled at launch. The adapter stays behind `GOOGLE_PROVIDER_ENABLED=false`. Any future launch needs legal sign-off, a Google map for Google sessions, and review of the coordinate use. Geoapify-only is the launch position.
2. **Geoapify quota sharing.** Map tiles, routing, search, reverse and health checks share one account daily quota. The search-side cap is 2,400 credits (80% of 3,000), leaving 600 for the rest. Monitor the provider dashboard; the local counter is a lower bound.
3. **Geoapify reset time.** Public docs say "per 24 hours" but do not publish the reset hour or time zone. Auto-switch revert uses a health probe after the UTC day boundary. Confirm the exact reset with Geoapify before enabling auto-switch.
4. **Browser map key.** `GEOAPIFY_API_KEY` is currently public. Split it into a server search key and a domain-restricted browser map key before search calls move server-side. Map tiles still need a browser key.
5. **Boundary quality.** Import matching depends on LGA names. Aliases need review, and any unmatched LGA must be reported, not guessed. Neighbourhood point+radius shapes are approximate and must have lower confidence.
6. **Old manual drop-off rule.** Adding the facility requirement changes results for the old path too. This is intended, but it must be called out in release notes and tested against existing routes.

---

## 8. Decisions from review 1

| # | Decision | Result |
|---|---|---|
| 1 | **Google** | Launch with Geoapify only. Keep the Google adapter in code behind a flag, hidden in admin settings until legal sign-off. The provider switch stays built, but only Geoapify is selectable at launch. If Google is enabled later, Google sessions must use a Google map with Google attribution; do not mix Google content with the MapLibre map. |
| 2 | **State identity** | Add `geo_states` with state IDs. Migrate existing `geo_zones.state` text to `state_id`; normalise variants such as `Abia State`. 36 states plus FCT. |
| 3 | **Geometry** | GeoJSON in JSONB, bbox prefilter and Go geometry, no PostGIS. Import polygons only for states where providers operate. Keep the resolver behind an interface so PostGIS is a later swap. Reconsider if coverage grows to many states or admins need spatial drawing tools. |
| 4 | **Boundary source** | OCHA/HDX primary. geoBoundaries `gbOpen` fallback, not GADM. GeoBoundaries `gbOpen` is CC BY 4.0 with attribution; OCHA licence is checked per dataset. Record source, version, licence and checksum. |
| 5 | **Geoapify keys and cap** | Separate server search key and domain-restricted browser map key. Search-side cap 2,400 credits/day (80% of 3,000) for autocomplete, details, reverse and health checks. |
| 6 | **Auto-switch** | Temporary until the daily reset; automatic revert; notify admin on switch and revert; never change the saved provider silently. Geoapify does not publish the exact reset hour; confirm it, and use a post-boundary health probe for revert. |
| 7 | **Drop-off facility** | Apply to both the address-first path and the manual path. |
| 8 | **Neighbourhood shapes** | BOL admin team maintains shapes. Providers may suggest new ones for admin approval. Default point+radius 400 m, editable 150 m to 1,000 m. Overlapping circles are ambiguous and never resolve on their own. |
| 9 | **Guest retention** | 90 days: anonymise guest search logs; delete unselected guest quote snapshots. Do not touch quotes tied to a booking; they follow the booking, dispute and legal retention period. Check the Nigeria Data Protection Act 2023 with counsel and state all periods in the Privacy Policy. |
| 10 | **Reverse geocoding** | Use Geoapify reverse only for the readable label. Pin coordinates resolve directly against BOL polygons. If Geoapify is down, show coordinates and the resolved zone name. |
| 11 | **Google on map** | No mixing. If Google is enabled later, Google sessions need a Google map and required attribution. |

### Open items before Phase 3 (not blocking Phase 1)

1. Confirm the exact Geoapify daily reset time with Geoapify (dashboard or support). Auto-switch stays off until then.
2. Get counsel review of the Nigeria Data Protection Act 2023 and approve the Privacy Policy retention wording.
3. OCHA/HDX licence is recorded at import as `CC BY-IGO` (OCHA Nigeria / HDX). Keep that attribution on public pages and add geoBoundaries `CC BY 4.0` attribution if the fallback is used.
4. Legal sign-off and Google map work before the Google flag can be turned on.
5. Final consent copy for the address form.

---

## 9. Deliverables by phase

Phase 1 (after doc approval):
- Migrations 000067, boundary import tool, `geo_states` and shape tables.
- Resolver service and cache with tests that need no geocoder.
- `docs/geo-boundary-report.md`: supported LGAs, Abia table, unmatched LGAs, neighbourhood shape gaps, source/version/licence.

Phase 2:
- Migrations 000068, 000069.
- Geocoder interface, Geoapify adapter and the Google adapter behind `GOOGLE_PROVIDER_ENABLED=false`, signed suggestion and location tokens, sessions, cost guards, cache, fallback chain.
- New public address endpoints and shared search refactor; drop-off facility filter. Reverse labels use Geoapify only.
- Address-first search UI with map confirm, pin drop, manual fallback, request ID guard, consent text and attribution.
- Contract, resolver, API, integration and frontend checks from section 6.

Phase 3:
- Migration 000070.
- Admin Location provider page (Google hidden while disabled), settings APIs, status panel, test connection, audit, rollout control.
- Analytics report, demand signals, old-vs-new comparison, temporary auto-switch with notifications and revert, guest retention job and Privacy page update.
- Documentation update in README / `.env.example` / `.env` notes for new keys and switches.

Review 1 decisions are applied. Phase 1 is implemented: migration 000067, `internal/geo`, `cmd/geoimport`, and `docs/geo-boundary-report.md`. Stop for Phase 1 review before Phase 2. Open items in section 8 block Phase 3 only where noted.

---

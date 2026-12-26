# BOL — based on logistics

Multi-tenant logistics platform: a public marketplace landing page, a company operations
workspace, and the backend foundation for authentication, company onboarding and company
management.

The platform implements **authentication, onboarding and company management**: profiles, branches,
staff invitations and acceptance, granular roles and permissions, branding, subdomains and
company-branded PWA metadata. Providers can create drivers with private, passwordless portal links
and record deliveries with contacts, addresses, declared value, price, payment details and optional
driver assignment. Live driver GPS, delivery progress updates, proof of delivery, dispatch-board
workflows, manifests, the rate engine and the public marketplace API are not built yet.

## Stack

| Layer | Technology |
| --- | --- |
| Frontend | Nuxt 4, Vue 3 Composition API, TypeScript, Tailwind CSS v4, Lucide |
| Backend | Go, Gin, pgx, sqlc, golang-migrate |
| Data | PostgreSQL 16, Redis 7 |
| Local infra | Docker Compose |

```
.
├── frontend/                  # Nuxt landing page + auth/company workspace
│   ├── app/components         # landing sections, workspace forms and dialogs
│   ├── app/composables        # useApi, useAuth, useCompany, useWorkspace
│   ├── app/layouts            # default, auth, app
│   ├── app/pages              # /, auth, onboarding, dashboard/company…
│   ├── app/plugins            # client branding/PWA metadata
│   └── app/middleware         # authenticated workspace guard
├── backend/
│   ├── cmd/server             # Gin API
│   ├── cmd/migrate            # golang-migrate wrapper (make m_up/m_down)
│   ├── internal/auth          # Argon2id, access JWT, opaque tokens
│   ├── internal/config        # environment configuration
│   ├── internal/db/queries    # sqlc source queries
│   ├── internal/db/sqlc       # generated, type-safe query layer
│   ├── internal/httpapi       # routes, middleware, handlers
│   ├── internal/service       # sessions, registration, invitation acceptance
│   ├── internal/ratelimit     # Redis limiter with in-process fallback
│   ├── internal/mailer        # Plunk mailer and branded HTML email templates
│   ├── internal/emailoutbox   # durable email queue, worker, retries and leases
│   └── migrations             # golang-migrate up/down migrations
└── Makefile
```

## Local setup

Requirements: Go 1.26+, Node 20+, Docker.

```bash
cp .env.example .env

make s_up          # start Postgres (5432) and Redis (6380)
make m_up          # apply migrations
make run-be        # API on http://localhost:8080
make run-fe        # Nuxt on http://localhost:3000
```

`make run-fe` loads the repository-root `.env`, including `NUXT_PUBLIC_API_BASE`, so
frontend requests go to the local API at `http://localhost:8080` during development.

Health check: `curl http://localhost:8080/health`.

Create the integration-test database once:

```bash
docker exec app_postgres createdb -U app appdb_test
```

## Environment

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | PostgreSQL connection string |
| `REDIS_URL` | Redis URL (host port **6380** by default to avoid collisions) |
| `APP_ENV` | Set to `production` for production deployments |
| `JWT_SECRET` | HS256 signing key, minimum 32 characters; required in production |
| `ACCESS_TOKEN_TTL` | Access token lifetime (default `15m`) |
| `REFRESH_TOKEN_TTL` | Refresh family lifetime (default `720h`) |
| `APP_URL` | Frontend origin used in email links and CORS defaults |
| `CORS_ORIGINS` | Comma-separated allowed browser origins |
| `COOKIE_SECURE` | Set true behind HTTPS (forced in production) |
| `SUPER_ADMIN_EMAIL` | Bootstrap platform super administrator email; created at startup if absent |
| `SUPER_ADMIN_PASSWORD` | Bootstrap super administrator password; change before deploying |
| `PLUNK_SECRET_KEY` | Server-side Plunk secret key used for transactional email and workflow events |
| `PLUNK_FROM_EMAIL` | Auth sender address on a verified Plunk sending domain (default `noreply@bolapp.ng`) |
| `PLUNK_WELCOME_FROM_EMAIL` | Welcome workflow sender (default `nnana@bolapp.ng`) |
| `PLUNK_SUPPORT_FROM_EMAIL` | Operational sender and reply-to address (default `support@bolapp.ng`) |
| `PLUNK_WEBHOOK_SECRET` | Optional shared secret for the Plunk webhook (`Authorization: Bearer <secret>`) |
| `EMAIL_RETRY_LIMIT` | Delivery retries after the first failure (default 5; schedule 30s, 1m, 5m, 15m, 1h) |
| `EMAIL_FAILURE_ALERT_THRESHOLD` | Failed emails in one hour that trigger an alert to platform admins (default 5; 0 disables) |
| `TURNSTILE_SECRET` | Cloudflare Turnstile secret; when set, protected forms are gated on Siteverify |
| `TURNSTILE_HOSTNAMES` | Optional comma-separated hostnames accepted by Siteverify (defaults to `APP_URL`'s host; supports `*.example.com`) |
| `NUXT_PUBLIC_TURNSTILE_SITE_KEY` | Browser Turnstile site key (public; defaults to the project widget) |
| `VAPID_PUBLIC_KEY` | Web Push public key (generate with `go run ./cmd/vapidgen`); empty disables PWA push. See [docs/notifications.md](docs/notifications.md) |
| `VAPID_PRIVATE_KEY` | Web Push private key; keep server-side and out of source control |
| `VAPID_SUBJECT` | VAPID contact for push services, `mailto:` address or URL (default `mailto:support@bolapp.ng`) |
| `PLUNK_PUBLIC_KEY` | Optional; only needed for browser-side Plunk event tracking |
| `WHATSAPP_PROVIDER` | Active WhatsApp backend: `meta` (Cloud API, default) or `waha` (self-hosted). See [docs/whatsapp.md](docs/whatsapp.md) |
| `WHATSAPP_RETRY_LIMIT` | Extra send attempts after the first failure (default 2, exponential backoff) |
| `WHATSAPP_RETRY_BASE_DELAY` | Base delay between attempts (default `1s`, doubles each attempt) |
| `WHATSAPP_ACCESS_TOKEN` | Meta Cloud API access token (`WHATSAPP_PROVIDER=meta`) |
| `WHATSAPP_PHONE_NUMBER_ID` | Meta business phone-number ID (`WHATSAPP_PROVIDER=meta`) |
| `WHATSAPP_GRAPH_API_VERSION` | Graph API version (default `v23.0`) |
| `WHATSAPP_OTP_TEMPLATE` | Approved authentication template name for the verification code |
| `WHATSAPP_TEMPLATE_BOOKING` | Approved booking-confirmation template name (empty skips it on Meta) |
| `WHATSAPP_TEMPLATE_DELIVERY` | Approved delivery-update template name (empty skips it on Meta) |
| `WHATSAPP_TEMPLATE_LANGUAGE` | Template language code (default `en_US`) |
| `WHATSAPP_META_VERIFY_TOKEN` | Meta webhook GET handshake token |
| `WHATSAPP_META_APP_SECRET` | Meta app secret used to verify `X-Hub-Signature-256` webhooks |
| `WHATSAPP_WAHA_BASE_URL` | WAHA origin such as `http://localhost:3000` (`WHATSAPP_PROVIDER=waha`) |
| `WHATSAPP_WAHA_API_KEY` | WAHA API key sent as `X-Api-Key` |
| `WHATSAPP_WAHA_SESSION` | WAHA session name (default `default`) |
| `WHATSAPP_WAHA_WEBHOOK_SECRET` | Verifies WAHA webhooks through `X-Webhook-Hmac` (HMAC-SHA512) or `X-Webhook-Secret` |
| `API_PUBLIC_URL` | Public API origin used for OAuth redirects and webhooks |
| `R2_ACCOUNT_ID` | Cloudflare account id for R2 object storage |
| `R2_ACCESS_KEY_ID` | R2 API token access key id (Object Read & Write) |
| `R2_SECRET_ACCESS_KEY` | R2 API token secret |
| `R2_BUCKET` | Bucket that stores uploads (default `bol-assets`) |
| `R2_ENDPOINT` | Optional S3 endpoint; defaults to `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` |
| `R2_PUBLIC_BASE_URL` | Public asset domain, e.g. `https://assets.bolapp.ng` |
| `R2_PRESIGN_TTL` | Lifetime of presigned upload/download URLs (default `15m`) |
| `APP_DOMAIN` | Tenant base domain used for host/subdomain resolution |
| `NUXT_PUBLIC_API_BASE` | API base used by the Nuxt client |
| `NUXT_PUBLIC_APP_DOMAIN` | Frontend copy of the tenant base domain |
| `NUXT_PUBLIC_DEMO_URL` | Booking CTA destination |
| `NUXT_PUBLIC_WHATSAPP_URL` | Full `https://wa.me/<number>` chat URL |
| `GEOAPIFY_API_KEY` | Geoapify server key for address autocomplete, details, reverse lookup and health checks |
| `GEOAPIFY_MAP_API_KEY` | Geoapify browser key for MapLibre map tiles and style, restricted to BOL domains; falls back to `GEOAPIFY_API_KEY` when empty |
| `GEOAPIFY_MAP_STYLE` | Geoapify map style for MapLibre (default `osm-bright`) |
| `GEOAPIFY_DAILY_CREDIT_CAP` | Daily server-side Geoapify credit guard for search calls (default `2400`) |
| `GEOAPIFY_RPS` | Requests per second for the server-side Geoapify key (default `5`) |
| `MARKETPLACE_ADDRESS_INPUT_DISABLED` | Emergency kill switch. When `true`, the manual State / LGA / Area picker becomes the primary marketplace search input (default `false`) |
| `ADDRESS_SEARCH_PROVIDER` | Active address search provider; `geoapify` at launch (default `geoapify`) |
| `ADDRESS_SEARCH_TOKEN_SECRET` | Optional HMAC secret for signed address tokens, at least 32 characters; defaults to `JWT_SECRET` |
| `ADDRESS_SEARCH_SESSION_TTL` | Lifetime of an address search session (default `30m`) |
| `GOOGLE_PROVIDER_ENABLED` | Enables the Google Places adapter; keep `false` until legal sign-off (default `false`) |
| `GOOGLE_MAPS_SERVER_KEY` | Google Places server key, used only when `GOOGLE_PROVIDER_ENABLED=true` |
| `GOOGLE_DAILY_REQUEST_CAP` | Optional daily request cap for the Google adapter; `0` means no local cap |
| `MAP_PROVIDER` | Browser map provider id (default `geoapify`) |


Maps render with MapLibre GL JS and Geoapify vector styles. Public booking pages use Geoapify
autocomplete/reverse geocoding for verified location pins, and the provider adapter also exposes
Geoapify routing for distance and route geometry. Marketplace address search uses the server-side
`GEOAPIFY_API_KEY` only; the browser gets the domain-restricted `GEOAPIFY_MAP_API_KEY` in public
config. Google Places stays behind `GOOGLE_PROVIDER_ENABLED=false` until legal sign-off.
Company logos, banners, favicons, company photos and optional booking-page package photos are
uploaded directly from the browser to Cloudflare R2 using short-lived presigned PUT URLs, then
confirmed by the API. Public assets are served from `R2_PUBLIC_BASE_URL`; private documents
(delivery proof, manifests, invoices) only get presigned GET links. Uploads are unavailable until
the `R2_*` values are set, and customers can always book without a package photo.

The bucket needs a CORS rule allowing `PUT` and `GET` from the site origin, for example:

```json
[
  {
    "AllowedOrigins": ["https://bolapp.ng", "http://localhost:3000"],
    "AllowedMethods": ["GET", "PUT", "HEAD"],
    "AllowedHeaders": ["*"],
    "ExposeHeaders": ["ETag"],
    "MaxAgeSeconds": 3600
  }
]
```

To copy assets that still live on Cloudinary into R2 and rewrite the database rows, run the
idempotent migration from `backend/`:

```bash
cd backend
go run ./cmd/r2-migrate -dry-run   # list what would move
go run ./cmd/r2-migrate           # upload and update references
```

`JWT_SECRET` falls back to a documented development value only when
`APP_ENV != production`; production startup fails without it.

## Container deployment

The root `Dockerfile` generates the Nuxt site, embeds its static output in the Go server, and
serves both the frontend and `/api/v1` from one web service. Deploy it as a Render Web Service
using the repository's Dockerfile; the server listens on Render's `PORT` environment variable.
For this same-origin deployment, set `APP_ENV=production`, `APP_URL` to the public HTTPS
frontend URL, and `CORS_ORIGINS` to that URL (without a trailing slash). The frontend defaults
to the relative `/api/v1` path. If the API is hosted on a different origin, set
`NUXT_PUBLIC_API_BASE` to its public API URL in the frontend build environment; this value is embedded when the static
frontend is generated, so changing only the runtime environment requires a rebuild/redeploy.
The map configuration is fetched from the API at runtime, so configure `GEOAPIFY_API_KEY`,
`GEOAPIFY_MAP_STYLE` and (optionally) `MAP_PROVIDER` on the API service; changing them does not
require rebuilding the static frontend. Map providers live behind
`frontend/app/utils/maps/`, so adding TomTom or another provider is a new adapter rather than a
UI rewrite.

### Transactional email and WhatsApp verification

The API sends verification, password-reset, invitation, welcome and provider-onboarding
emails through Plunk. The branded HTML lives in
`backend/internal/mailer/templates/` (shared layout plus one file per email) and is compiled
into the binary, so changing copy or layout is a code change rather than a dashboard edit.
Every message uses the product brand colours (navy `#0b1f44`, orange `#ff7a00`) and the
white BOL logo served from `APP_URL/brand/logo-white.png`.

Senders are split by purpose; the domain of each must be verified in Plunk:

| Mail | From | Reply-to |
| --- | --- | --- |
| Verification, password reset | `noreply@bolapp.ng` (`PLUNK_FROM_EMAIL`) | support |
| Invitations, approvals, driver welcome, onboarding reminders, booking/delivery notifications | `support@bolapp.ng` (`PLUNK_SUPPORT_FROM_EMAIL`) | support |
| Welcome emails | `nnana@bolapp.ng`, name **Nnana from BOL** (`PLUNK_WELCOME_FROM_EMAIL`) | nnana |

Welcome and provider-onboarding emails are owned by Plunk workflows; the API only tracks
events. Registration tracks `bol_customer_registered` / `bol_provider_registered` (with
`firstName`, `fullName`, `companyName`), and the welcome workflow waits 30 minutes before
sending the matching template.

Provider company creation also tracks `bol_provider_onboarding_started` and tags the contact
`onboardingStatus: incomplete`. That workflow waits 24 hours, sends the first reminder, then
waits up to 48 hours for `bol_provider_onboarding_complete`. Submitting the company for
review (or an admin approving it) tracks that event and sets `onboardingStatus: complete`,
which ends the wait; the
second reminder (72 hours after registration) only goes out if the event never arrives. If
the profile is submitted before the 24-hour reminder, the workflow exits without sending
anything.

Provision the templates and workflows once per Plunk project after deploying:

```bash
cd backend
PLUNK_SECRET_KEY=sk_... APP_URL=https://bolapp.ng go run ./cmd/plunk-setup
```

The command upserts the four templates and creates three enabled workflows (two welcomes,
one onboarding reminder sequence). Existing workflows are left untouched, so further edits
can be made in the Plunk dashboard. If `PLUNK_SECRET_KEY` is not set, development logs the
events instead of sending them.

Direct sends survive restarts through a PostgreSQL outbox (`email_jobs`, migration
`000034_email_outbox`). The API renders the message and commits it to the queue; a background
worker in the API process delivers it to Plunk with an `Idempotency-Key` for the job, so a crash
between Plunk accepting a message and the job being marked sent cannot duplicate the email.
Jobs are leased for two minutes (abandoned leases are recovered), and failures retry after
30 seconds, 1 minute, 5 minutes, 15 minutes and 1 hour (`EMAIL_RETRY_LIMIT`, default 5 extra
attempts). Statuses move `pending` → `processing` → `sent` → `delivered`; permanent bounces
and complaints mark a job `failed`. Plunk workflows still own the welcome and onboarding
reminder sequences described above.

The API checks every five minutes for failed emails in the last hour. Once
`EMAIL_FAILURE_ALERT_THRESHOLD` (default 5) is reached, it queues a delivery-alert email to
every platform admin through the same outbox, at most once per hour, and logs a warning. The
admin email page shows a banner while the threshold is exceeded. Set the variable to 0 to
disable alerting.

Plunk workflow webhooks (`POST /api/v1/webhooks/plunk`) keep delivery, bounce and complaint
state in sync. Add that URL to the Plunk webhook step and set `PLUNK_WEBHOOK_SECRET` to require
`Authorization: Bearer <secret>` (leave it empty to accept unsigned webhooks). Platform admins
can review queue health, search jobs, retry failed or stuck sends, resend sent/delivered
emails and see sender/retry settings at `/admin/emails`, backed by `GET /admin/emails`,
`GET /admin/emails/stats`, `GET /admin/emails/settings` and `POST /admin/emails/retry/:id`.
Requeued emails get a fresh idempotency key, so a resend is delivered rather than deduplicated;
an in-flight email whose worker lease is still active cannot be retried until the lease expires.

Booking and delivery notifications are queued in the outbox and only sent to customers with a
linked account (anonymous booking-page requests are confirmed when the booking is claimed):

- A booking confirmation by email and WhatsApp when a signed-in customer books, and when an
  anonymous booking is claimed, plus an alert to the provider's business email for every new
  booking request.
- A delivery update by email and WhatsApp when the provider moves a delivery to `assigned`,
  `picked_up`, `in_transit`, `delivered` or `cancelled` (accepting or declining a booking
  request also notifies the customer).
- A review request instead of a delivery update when the status becomes `delivered`, linking
  to the provider's public page where the customer can leave a rating.

WhatsApp messages go through the provider-agnostic layer in `backend/internal/whatsapp`:
verification codes, booking confirmations and delivery updates all call the same interface, and
`WHATSAPP_PROVIDER` selects Meta (the default) or WAHA. Provider setup, template mapping and
how to switch are documented in [docs/whatsapp.md](docs/whatsapp.md).

With `WHATSAPP_PROVIDER=meta`, create an approved authentication message template named to
match `WHATSAPP_OTP_TEMPLATE`, with one body parameter for the six-digit code (for example,
`Your BOL verification code is {{1}}. It expires in 10 minutes.`). Configure its language, a
token with `whatsapp_business_messaging` permission, and the business phone-number ID. The
provider enters their phone in international E.164 format during onboarding. Codes expire
after 10 minutes, can be resent after one minute, and are limited to five per hour. Meta offers
a test number for development, but production messages may be billable; check Meta's current
country-specific pricing and messaging requirements.

## Bot protection (Cloudflare Turnstile)

Login, customer and company registration, forgot-password requests, public booking
submissions and public reviews render a Turnstile widget. The browser sends the token in the
`X-Turnstile-Token` header and the Go API redeems it at Siteverify before the existing handler
runs. Tokens are single-use; the widget resets after a failed attempt.

Set `TURNSTILE_SECRET` from the existing Turnstile widget to enforce verification. Accepted
hostnames default to the host in `APP_URL` and can be overridden with `TURNSTILE_HOSTNAMES`
(`*.example.com` is supported for provider subdomains). Leaving the secret empty disables
verification, which keeps local development working. The site key is public and configurable
with `NUXT_PUBLIC_TURNSTILE_SITE_KEY`.

## Authentication flow

1. **Registration**
   - `POST /auth/register` creates a marketplace customer.
   - `POST /companies` creates the owner user, company, membership, settings and branding in a
     single PostgreSQL transaction.
2. **Passwords** are hashed with Argon2id (64 MiB, 3 iterations, 2 lanes) and stored as PHC strings.
3. **Access tokens** are short-lived HS256 JWTs with `sub`, `jti`, `iss`, `iat` and `exp`, returned
   in the response and set as an HttpOnly `bol_access` cookie.
4. **Refresh tokens** are 256-bit opaque values stored only as SHA-256 hashes. Rotation revokes the
   previous token; reuse revokes the whole family.
5. **Logout** revokes the refresh family, denylists the access-token `jti` in Redis for its
   remaining lifetime, and clears both cookies.
6. **Email verification / password reset** use single-use opaque tokens stored as hashes.
   Plunk delivers verification links and reset links; only development exposes verification tokens
   in the API response.
7. **Invitation tokens** are 256-bit opaque values stored hashed, expire after seven days and are
   claimed atomically so a link can only be accepted once.

## Tenant isolation

- Every company-owned row carries `company_id`.
- The client may select a company with `X-Company-Id`, but the middleware resolves it through the
  authenticated user's **active `company_members` row**. A supplied id alone grants nothing.
- Queries are scoped by `company_id` in SQL; handlers never accept a tenant id as proof of access.
- Branch managers see only branches in `branch_members`. Owners and company administrators see all
  company branches.
- Platform administrators hold an explicit `platform_role` (`super_admin`, `admin`, `support`).
  Support accounts are read-only for company mutations.
- Removing or suspending a member revokes their refresh tokens and branch assignments.
- The owner cannot be removed, demoted or suspended through company endpoints.

## Database schema

```
users ─────┐
           │ owner_user_id
           ▼
        companies ──1:1── company_settings
           │        ├──1:1── company_branding
           │        └──1:1── company_subdomains
           │
           ├──< branches ──< branch_members >── company_members
           │
           ├──< company_members >── users
           │         │
           │         └──< member_roles >── roles ──< role_permissions >── permissions
           │
           └──< company_invitations ──< invitation_branches >── branches

users ──< email_verifications
      ──< password_resets
      ──< refresh_tokens
      ──< audit_logs
```

- **companies** — profile, description, cover image, operating hours, verification and onboarding
  status, owner.
- **company_branding** — logo, favicon, cover, colours, public name/description and PWA short name.
- **company_subdomains** — one unique, reserved-word-checked subdomain per company.
- **branches** — per-company unique code, address, contact, manager, hours and active/inactive
  status. Branches are never deleted through the API; they are deactivated.
- **branch_members** — staff-to-branch assignments used for branch-manager access.
- **company_invitations** — hashed token, role, expiry, revocation and acceptance metadata.
- **invitation_branches** — branch access granted when an invitation is accepted.
- **roles / permissions** — system templates plus company-scoped custom roles, with granular keys.

Primary keys are UUIDs. All mutable tables carry `created_at`/`updated_at`; tenant tables use
soft deletion where history matters.

## API (v1)

All routes are under `/api/v1`. Authentication accepts `Authorization: Bearer <access_token>` or
the HttpOnly access cookie. Company routes accept `X-Company-Id`.

### Public

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/auth/register` | customer registration, rate limited |
| POST | `/auth/login` | sign in, rate limited |
| POST | `/auth/refresh` | rotate refresh token |
| POST | `/auth/logout` | revoke session |
| POST | `/auth/forgot-password` | request reset link |
| POST | `/auth/reset-password` | reset password |
| POST | `/auth/verify-email` | verify email |
| POST | `/companies` | company onboarding |
| GET | `/invitations/:token` | invitation preview |
| POST | `/invitations/:token/accept` | accept invitation (session optional) |
| GET | `/public/branding` | host/query resolved public branding |
| GET | `/public/companies/:subdomain` | public company profile |
| GET | `/public/marketplace/coverage` | providers and route options for a pickup/drop-off lane; no prices until package details are supplied |
| POST | `/marketplace/search` | unified search: signed address tokens or legacy zone IDs, returns one entry per provider with handover/service options and representative quotes |
| POST | `/marketplace/coverage` | address-token coverage preview that returns providers and options before package details |
| GET | `/public/manifest` | company-branded PWA manifest |

### Platform administration

Platform routes require a signed-in account whose `account_type` is `platform`. `admin` and
`super_admin` can approve, suspend and reactivate businesses and change branch status; `support`
is read-only. Creating admin accounts is restricted to `super_admin`.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/admin/overview` | customers, provider companies, admin accounts and platform analytics; accepts optional `from` and `to` dates (`YYYY-MM-DD`, inclusive) |
| GET | `/admin/businesses` | search and filter registered businesses with owner, branch and booking counts; accepts `q` and `status` |
| GET | `/admin/businesses/:id` | business profile, owner, settings, branding, subdomain, branches, team and delivery stats |
| POST | `/admin/businesses/:id/approve` | verify a business (alias: `/admin/providers/:id/approve`) |
| POST | `/admin/businesses/:id/suspend` | suspend a business |
| POST | `/admin/businesses/:id/activate` | reactivate a suspended business |
| POST | `/admin/businesses/:id/branches/:branchId/status` | set a branch to `active` or `inactive` |
| POST | `/admin/admins` | create an `admin` or `support` account (super admin only) |

### Company workspace

| Method | Path | Permission |
| --- | --- | --- |
| GET | `/companies/me` | active member |
| PATCH | `/companies/me` | `company.update` |
| GET / PATCH | `/companies/me/settings` | member / `company.settings.manage` |
| PATCH | `/companies/me/branding` | `branding.manage` |
| POST | `/companies/me/branding/upload` | `branding.manage` |
| POST | `/companies/me/submit-verification` | `company.update` + verified owner email |
| GET / PUT | `/companies/me/subdomain` | `subdomain.manage` |
| GET | `/companies/me/subdomain/availability` | `subdomain.manage` |
| GET | `/companies/me/branches` | `branches.view` (access-filtered) |
| POST | `/companies/me/branches` | `branches.create` |
| GET / PATCH | `/companies/me/branches/:id` | `branches.view` / `branches.update` |
| POST | `/companies/me/branches/:id/activate` | `branches.deactivate` |
| POST | `/companies/me/branches/:id/deactivate` | `branches.deactivate` |
| GET / PUT | `/companies/me/branches/:id/staff` | `branches.view` / `staff.update` |
| GET | `/companies/me/members` | `staff.view` |
| PATCH | `/companies/me/members/:id` | `staff.update` |
| PUT | `/companies/me/members/:id/branches` | `staff.update` |
| PATCH | `/companies/me/members/:id/role` | `staff.roles.manage` |
| DELETE | `/companies/me/members/:id` | `staff.deactivate` |
| GET / POST | `/companies/me/invitations` | `staff.view` / `staff.invite` |
| DELETE | `/companies/me/invitations/:id` | `staff.invite` |
| POST | `/companies/me/invitations/:id/resend` | `staff.invite` |
| GET / POST | `/companies/me/roles` | `staff.roles.manage` |
| PATCH / DELETE | `/companies/me/roles/:id` | `staff.roles.manage` |

Inactive branches remain available for historical records but are excluded from new assignments.
There is deliberately no branch delete endpoint.

## Permissions

| Role | Capabilities |
| --- | --- |
| `owner` | All company permissions, including ownership; cannot be delegated |
| `company_admin` | Profile, settings, branches, staff, roles, branding and subdomain management |
| `branch_manager` | View/update assigned branches, view staff, shipments and reports |
| `operations_staff` | Company/branch read access and shipment operations |
| `customer_service` | Company/branch/staff read access, shipments, rates and reports |
| Custom roles | Any subset of the actor's own permissions, managed by `staff.roles.manage` |

Granular keys include `company.*`, `branches.*`, `staff.*`, `shipments.*`, `rates.*`,
`reports.*`, `branding.manage` and `subdomain.manage`. Legacy Task 1 permission keys remain in the
database for compatibility; new endpoints use the granular keys.

## Frontend

- `/login`, `/register` (customer or logistics company), `/forgot-password`, `/verify-email`
- `/admin/login` — platform administrator sign-in
- `/admin` — customers, provider approvals and admin account creation
- `/onboarding` — company profile, contact, location and CAC business name
- `/dashboard` — account/company status and onboarding checklist
- `/dashboard/company` — profile, operating hours and verification
- `/dashboard/company/branches` — search/filter, create, activate/deactivate
- `/dashboard/company/branches/[id]` — details, edit and staff assignment
- `/dashboard/company/staff` — directory, invitations, role/branch/status updates
- `/dashboard/company/roles` — system roles and custom permission editor
- `/dashboard/company/branding` — brand identity, image uploads and subdomain
- `/dashboard/company/settings` — timezone, currency, weight unit and notifications
- `/invitations/[token]` — public invitation preview and acceptance

The workspace is client-authenticated against the API using HttpOnly cookies; no tokens are stored
in `localStorage`.

### Platform administration

Sign in at **`/admin/login`**. On API startup the server creates the super administrator from
`SUPER_ADMIN_EMAIL` / `SUPER_ADMIN_PASSWORD` (see `.env.example`) if that email does not exist yet;
an existing account is never overwritten. The dashboard lists customers and provider companies,
lets an admin approve a provider, and lets the super admin create additional `admin` or
`support` accounts. Success, error, loading and empty states are shared through `useWorkspace`,
`ToastHost` and `ConfirmDialog`.

### Branding and PWA

Companies get a unique subdomain (`company_subdomains`). The backend resolves the subdomain from
the request Host (for public branding/manifest) and the Nuxt client plugin applies the company's
colours, title, favicon and manifest link when the app is loaded on a company subdomain. The
manifest endpoint returns the dynamic app name, short name, icon, theme colour and background
colour, so a single frontend deployment serves every company.

## Tests

```bash
# Unit tests (Argon2id and JWT)
cd backend && go test ./internal/auth

# Full suite, including integration tests against appdb_test
TEST_DATABASE_URL='postgres://app:app@localhost:5432/appdb_test?sslmode=disable' go test ./...

# Frontend production build
cd frontend && npx nuxt generate
```

Integration coverage includes:

- company registration, tenant isolation and refresh-token rotation;
- profile, operating hours and branding updates, including image upload/serving;
- branch creation, duplicate codes, manager-only branch access, staff assignment and deactivation;
- invitation preview, sign-in-required acceptance, new-account acceptance, single use, expiry,
  resend and revocation;
- suspension immediately removing company access;
- custom role creation/update/deletion, authority checks and owner-role protection;
- subdomain validation, reserved words, uniqueness and host-based public resolution;
- manifest content type and platform fallback.

## Known limitations and deferred work

- Row-level security is not enabled. Tenant isolation is enforced in SQL plus membership
  middleware; RLS is a planned defence-in-depth addition.
- Uploads depend on Cloudflare R2 configuration; without `R2_*` values the API still starts but
  upload endpoints return `503`. Image resizing/thumbnailing is not implemented.
- Subdomain DNS and wildcard TLS are deployment concerns and are not provisioned by the app.
- Provider verification collects the registered CAC business name; document uploads and automated
  CAC lookups are not implemented, so an administrator checks the name manually before approving.
- Shipments, rate engine, manifests and marketplace booking are out of scope for this stage.

## Recommended next task

Build the shipment and rate engine on top of these branches and permissions, using the existing
tenant middleware, branch access rules and audit trail.

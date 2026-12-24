# Partnerships page and enquiries

The public partnerships page lives at `/partnership`. It explains seven partnership types, how BOL works with partners, and takes enquiries through a form. The team reviews enquiries in the admin dashboard.

## Public page

- Hero: "Let's build a better logistics ecosystem together." with a "Become a Partner" button that jumps to the form.
- Seven partnership categories: E-commerce & Retail, Business Associations & Communities, Logistics Infrastructure, Financial & Insurance, Technology, Institutional, Media & Marketing.
- Each category card has a reserved image slot (480 × 300 px) with a text description. Replace the placeholder with a real image when one exists.
- "Why partner with BOL" section with five points: network access, new business, technology infrastructure, revenue opportunities and businesses across Nigeria.
- Four-step process: Apply, Discuss, Agree on partnership, Launch collaboration.
- Enquiry form with client and server validation, loading, success and error states.
- FAQ with FAQPage and Organization JSON-LD structured data.

All copy avoids made-up testimonials, logos, statistics and claims.

## Enquiry form

Fields:

| Field | Notes |
| --- | --- |
| `organisation_name` | 2–160 characters |
| `contact_name` | 2–120 characters |
| `business_email` | Valid email, stored lowercase |
| `phone` | 7–15 digits |
| `organisation_type` | `company`, `association`, `government`, `ngo`, `education`, `media`, `technology`, `other` |
| `website` | Optional, up to 300 characters, `https://` is added when missing |
| `partnership_category` | `ecommerce_retail`, `business_associations`, `logistics_infrastructure`, `financial_insurance`, `technology`, `institutional`, `media_marketing` |
| `message` | 20–3000 characters |
| `company_fax` | Hidden honeypot field. Filled in by bots only. |

Spam protection:

- Cloudflare Turnstile action `partnership_enquiry` (via `X-Turnstile-Token` header). It is checked when `TURNSTILE_SECRET` is set.
- Route rate limit `partnership-enquiry`: 5 requests per window per client.
- Honeypot field `company_fax`. A filled field returns a fake success and saves nothing.
- The request IP and user agent are stored on the row for review.

## API

Public:

- `POST /api/v1/public/partnership-enquiries` — create an enquiry. Returns `201` with `{ enquiry: { id, created_at } }`.

Admin (platform users):

- `GET /api/v1/admin/partnership-enquiries?q=&status=` — list up to 200 enquiries. New ones show first. `q` searches organisation, contact, email and message. `status` filters by `new`, `in_review` or `closed`.
- `PATCH /api/v1/admin/partnership-enquiries/:id` — body `{ status, admin_note }`. Requires admin write access; support users can read but not update. Writes an audit log entry `admin.partnership_enquiry_updated`.

## Database

Migration `000066_partnership_enquiries` creates `partnership_enquiries`. Status values are `new`, `in_review` and `closed`. `updated_at` is set by the existing `set_updated_at()` trigger.

## Admin page

Platform admins and support users see **Partnership enquiries** in the admin sidebar at `/admin/partnership-enquiries`. They can search, filter by status, read the message and contact details, set the status and leave an internal note.

## Tests

`backend/internal/httpapi/partnership_enquiries_integration_test.go` checks validation, the honeypot, storage, admin list and filters, support read-only access, status updates and audit logging. The integration test needs `TEST_DATABASE_URL`; otherwise it is skipped.

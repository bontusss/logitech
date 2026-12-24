# Founding partners section on the homepage

The index page shows up to six random founding partners directly below the programme supporters strip (UNDP and Mastercard Foundation).

## What it shows

- Only verified companies with `founding_partner = true` and `deleted_at IS NULL`.
- Six random cards on each page load (`ORDER BY random() LIMIT 6`).
- Each card uses the first letters of the provider name as its mark. "Bontus Logistics" shows **BL**.
- Under the initials, the card shows `by <CAC registered name>` (`companies.cac_business_name`). If the registered name is empty, it falls back to the provider name.
- The provider name is shown in small text below and in the card label for screen readers.
- Card colours come from a fixed set of cool dark tones. The colour for a partner stays the same between visits.
- On mobile the cards form a scroll-snap carousel with previous and next buttons. On desktop they show as a grid: 3 columns on tablet, 6 on wide screens.

## API

`GET /api/v1/public/founding-partners`

```json
{
  "enabled": true,
  "partners": [
    {
      "id": "uuid",
      "name": "Bontus Logistics",
      "initials": "BL",
      "registered_name": "Bontus Logistics Nigeria Limited",
      "slug": "bontus-logistics"
    }
  ]
}
```

When the section is off, the response is `{ "enabled": false, "partners": [] }`.

## Founding partner status after approval

BOL admins can mark or unmark a verified business as a founding partner at any time:

- **Admin → Businesses & providers → open a verified business → Mark as founding partner** (or **Remove founding partner**).
- API: `POST /api/v1/admin/businesses/:id/founding-partner` with `{ "founding_partner": true | false }`.
- The business must be verified first (`409 provider_not_verified` otherwise).
- Marking needs a founding partner term above 0 in Commission settings (`400 founding_months_missing` otherwise).
- Marking sets `founding_partner_until` to the verification date plus the term and sends the founding partner email. Removing clears the date.
- Saved in `audit_logs` as `admin.provider_founding_partner_updated`.

## Admin toggle

- Setting: `platform_settings.show_founding_partners` (default `true`).
- UI: **Admin → Settings → Pages & sections → Show founding partners**.
- API: `PUT /api/v1/admin/settings` with `show_founding_partners: true | false`. Admins only. Support accounts get `403`.
- The change is saved in `audit_logs` as `admin.platform_settings_updated`.

## Migration

`backend/migrations/000064_founding_partners_section.up.sql` adds the column and a partial index for verified founding partners. `backend/internal/db/schema.sql` includes it.

## Tests

- `TestPartnerInitials` (no database): initials rule, including "Bontus Logistics" to "BL".
- `TestPublicFoundingPartnersSection` (needs `TEST_DATABASE_URL`): random limit of six, initials and CAC name, admin toggle off returns an empty list, support accounts cannot change the toggle.

# Homepage testimonials

The index page has a "What people are saying" section. It sits below the founding partners section, before the dark "This is what sending goods is like today" block.

## What it shows

- Published testimonials only, ordered by `sort_order` then newest first.
- Each card shows a 1–5 star rating, the text, the person's name and the type of user: **Shipper** or **Partner**.
- The cards scroll by themselves in a horizontal loop. The loop pauses on hover or keyboard focus.
- With `prefers-reduced-motion: reduce`, the loop stops and the row becomes a normal horizontal scroll. Duplicate cards are hidden from screen readers.
- The section hides itself when there are no published testimonials, when the section toggle is off, or when the list fails to load.

## Admin: Settings → Pages & sections

Route: `/admin/settings/sections`. The menu item is **Pages & sections** under Settings.

- **Show founding partners**: turns the founding partners section on the index page on or off.
- **Show testimonials**: turns this carousel on or off. Hidden testimonials stay in the admin list.
- **Testimonials**: add, edit, hide or publish one testimonial, change the sort order, and delete one. Delete asks for confirmation first.
- Support accounts see the page read-only. They cannot change toggles or testimonials (`403 permission_denied`).

Every change is saved in `audit_logs` (`admin.testimonial_created`, `admin.testimonial_updated`, `admin.testimonial_deleted`, `admin.platform_settings_updated`).

## API

Public:

`GET /api/v1/public/testimonials`

```json
{
  "enabled": true,
  "testimonials": [
    {
      "id": "uuid",
      "name": "Adaeze Okafor",
      "user_type": "shipper",
      "rating": 5,
      "body": "I can see the price before I send my goods.",
      "published": true,
      "sort_order": 0,
      "created_at": "2026-12-24T10:00:00Z",
      "updated_at": "2026-12-24T10:00:00Z"
    }
  ]
}
```

When the section is off, the response is `{ "enabled": false, "testimonials": [] }`.

Admin (platform accounts; writes are admin only):

| Method | Path | Use |
| --- | --- | --- |
| `GET` | `/admin/testimonials` | All testimonials, plus `show_testimonials`. |
| `POST` | `/admin/testimonials` | Create: `{ name, user_type, rating, body, published?, sort_order? }`. |
| `PATCH` | `/admin/testimonials/:id` | Update any of those fields. |
| `DELETE` | `/admin/testimonials/:id` | Delete one. |

The section toggle uses `PUT /admin/settings` with `show_testimonials: true | false`.

Validation: `name` max 120 characters, `user_type` is `shipper` or `partner`, `rating` is a whole number from 1 to 5, `body` max 1000 characters. Empty text is rejected.

## Migration

`backend/migrations/000065_testimonials.up.sql` creates the `testimonials` table, adds `platform_settings.show_testimonials` (default `true`) and an order index. `backend/internal/db/schema.sql` includes it.

## Tests

- `TestTestimonialsCRUDAndVisibility` (needs `TEST_DATABASE_URL`): support cannot create; validation; create published and hidden; public list; publish; sort order; edit; section toggle off; delete; missing id returns 404.
- `TestShipmentChatRoutesRegister` confirms all new routes register without a conflict.

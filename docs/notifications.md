# In-app and PWA notifications

BOL stores a notification for each user and can also deliver it to their
browser as a Web Push message. In-app notifications work without any extra
configuration; browser push needs a VAPID key pair and a secure origin.

## How it works

- Every event notification is written to the `notifications` table for one
  `user_id`. Users read it from the bell menu or `/dashboard/notifications`.
- When VAPID keys are configured, the API also sends the notification to every
  `push_subscriptions` row for that user using the Web Push protocol.
- The browser's `serviceWorker` shows the push; clicking it opens `url` (or the
  notifications page when no URL is set).
- Endpoints are authenticated and work for customers, company staff and
  platform administrators:

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/v1/notifications` | List notifications and unread count |
| `GET` | `/api/v1/notifications/unread-count` | Unread count only |
| `POST` | `/api/v1/notifications/read` | Mark one notification read (`{ "id": "..." }`) |
| `POST` | `/api/v1/notifications/read-all` | Mark everything read |
| `GET` | `/api/v1/notifications/preferences` | Channel preferences |
| `PUT` | `/api/v1/notifications/preferences` | Update in-app, push, email or WhatsApp |
| `GET` | `/api/v1/notifications/push/config` | Push enabled flag and public VAPID key |
| `POST` | `/api/v1/notifications/push/subscribe` | Save a browser subscription |
| `DELETE` | `/api/v1/notifications/push/subscribe` | Remove a subscription |

## Per-user channel preferences

Each user chooses which channels BOL may use (**in-app**, **push**, **email**,
**WhatsApp**) and which categories they want (**bookings**, **deliveries**,
**support**, **account**). Everything defaults to on until the user saves a
change. Preferences are available from `/dashboard/notifications` or the API.

Categories map from notification kinds:

| Category | Kinds |
| --- | --- |
| `bookings` | `booking_request`, `booking_claimed`, `booking` |
| `deliveries` | `delivery_status`, `delivery` |
| `support` | `support_report`, `support` |
| `account` | everything else |

A category turned off suppresses its notifications on every channel, including
the user's booking and delivery emails/WhatsApp messages. Security and
account-access messages such as verification, password reset, invitations and
account status are always sent.

How each channel is applied:

- **In-app** — when off, the event is not written to the bell or notifications
  page.
- **Push** — when off, no browser push is sent for that user's subscriptions.
- **Email** and **WhatsApp** — gate the user-targeted booking confirmations and
  delivery updates (including review requests).
- The provider's shared business email for a new booking request is a
  company-level address, so it follows the **company owner's** `bookings` and
  `email` preferences. Provider staff still control their own in-app and push
  alerts for the same event.

A notification is only stored or pushed when its category is on and at least
one of in-app/push is on; email and WhatsApp are handled by the event's own
notifier.

## Generate the VAPID key pair

From `backend/`:

```bash
go run ./cmd/vapidgen
```

This prints two lines:

```dotenv
VAPID_PUBLIC_KEY=...
VAPID_PRIVATE_KEY=...
```

Append them to the environment file used by the API:

```bash
cd backend
go run ./cmd/vapidgen >> ../.env
```

Then set the subject that identifies your contact (a `mailto:` address or a
site URL):

```dotenv
VAPID_SUBJECT=mailto:support@bolapp.ng
```

Configuration variables:

| Variable | Required | Notes |
| --- | --- | --- |
| `VAPID_PUBLIC_KEY` | For push | Base64url-encoded P-256 public key, exposed to the browser |
| `VAPID_PRIVATE_KEY` | For push | Secret; sign VAPID JWTs, never expose or commit |
| `VAPID_SUBJECT` | For push | Contact for push services, e.g. `mailto:support@bolapp.ng` |

Leave both keys empty to run with in-app notifications only. The API then
reports `push_enabled: false`, and the UI hides the enable-push control.

Keep one key pair per environment. Regenerating the pair invalidates every
existing browser subscription; users must enable notifications again.

## Enable push in the browser

1. Serve the app over HTTPS (or `http://localhost` during development). Web
   Push is unavailable on plain HTTP origins.
2. Sign in and open the bell menu (or `/dashboard/notifications`).
3. Choose **Enable**, then allow notifications in the browser prompt.
4. The subscription is stored against the signed-in user and used for future
   notifications.

On iOS, web push requires iOS 16.4+ and the site added to the Home Screen as a
PWA.

## Test it

1. Configure the keys and restart the API.
2. Enable push for a test account.
3. Trigger a notification, for example:
   - move one of the customer's deliveries to `assigned` or `delivered` as the
     provider,
   - submit a booking request to a provider from its public booking page,
   - submit a support report from the customer's shipments view (the customer
     and the provider's staff are notified), or
   - claim an anonymous booking from its reference link (the claimant is
     notified).
4. The notification appears in the bell and `/dashboard/notifications`; with
   push enabled it also appears as an operating-system notification.

## Troubleshooting

- **`push_unavailable` (503)** — `VAPID_PUBLIC_KEY` or `VAPID_PRIVATE_KEY` is
  empty; in-app notifications still work.
- **Enable button missing** — push is disabled in config, or the browser does
  not support `PushManager`/service workers.
- **Permission blocked** — notifications were denied for the origin. Re-enable
  them in the browser's site settings; the app cannot ask again.
- **No delivery on another device** — each browser subscribes separately.
- **Subscription stops working** — expired subscriptions returning HTTP 404 or
  410 are deleted automatically; the user can enable push again.

## Security

- Treat `VAPID_PRIVATE_KEY` like any other secret. It belongs in the runtime
  environment or secret manager, never in source control.
- Notifications are scoped to `user_id`; list and read endpoints only return or
  change the caller's own rows.
- Subscription endpoints are authenticated and store only the browser endpoint
  and its public encryption keys.

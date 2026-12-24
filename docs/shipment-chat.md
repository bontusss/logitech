# Shipment chat

Shipment chat is a private conversation for each confirmed shipment. The shipper and the assigned provider talk in one place. The assigned driver can join. BOL support staff can read the chat for dispute resolution. It is separate from the general BOL support chat.

## Rules

- One conversation per shipment (`shipment_conversations.delivery_id` is unique).
- Only registered customers can chat. A guest booking (`deliveries.customer_id IS NULL`) has no chat and returns `404 chat_unavailable`.
- A conversation is created when the shipment is confirmed (provider accepts or the shipment becomes active). Before that, chat returns `409 chat_not_open`.
- Participants are: the customer who owns the shipment, the provider owner and active company members, the assigned driver, and platform support or admin accounts.
- History is never deleted automatically. The chat stays linked to the shipment.
- When the shipment is `delivered`, `cancelled`, `delivery_failed` or `returned`, the chat enters a grace period (`status = grace`). Both sides can still send messages until `read_only_at`. After that, the chat is read-only: old messages still load, new messages return `409 chat_read_only`. If the shipment re-opens, the conversation goes back to `open`.

## Grace period setting

Admins set the grace period in **Admin → Settings → Booking → Shipment chat grace period (hours)**.

- Stored in `platform_settings.shipment_chat_grace_hours`.
- Default `24` hours. Valid range `0` to `720`.
- `0` makes the chat read-only as soon as the shipment ends.

## Setup

1. Apply migration `backend/migrations/000062_shipment_chat.up.sql`. It adds the tables, triggers and the grace setting. `backend/internal/db/schema.sql` already includes it.
2. Image attachments use Cloudflare R2 through the existing `files` service. Configure the existing R2 settings (`R2_*`). The upload uses the `chat_image` storage kind: public, image content types only, max 10 MB. If R2 is not configured, presign returns `503 uploads_unavailable`.
3. Realtime uses WebSocket plus Redis pub/sub (channel `bol:shipment-chat`). Redis is optional for a single instance. Set Redis so multiple API instances see each other's events.
4. In-app and Web Push notifications use the existing notifications service with kind `shipment_chat` (grouped under the `deliveries` preference). Push needs the existing VAPID keys.

No new environment variables are needed.

## API

All endpoints are under `/api/v1`. User routes need the normal session cookie or Bearer token. The WebSocket route also accepts `?token=<access token>` because browsers cannot set headers on a WebSocket handshake.

| Method | Path | Use |
| --- | --- | --- |
| `GET` | `/shipments/chat/unread` | Unread count per shipment id for the signed-in user. |
| `GET` | `/shipments/:deliveryId/chat` | Conversation, latest 200 messages, unread count, current role. |
| `POST` | `/shipments/:deliveryId/chat/messages` | Send a message: `{ body }` or an attachment. |
| `POST` | `/shipments/:deliveryId/chat/read` | Mark all messages from others as read. |
| `POST` | `/shipments/:deliveryId/chat/attachments/presign` | Start an image upload: `{ filename, content_type, size_bytes }`. |
| `POST` | `/shipments/:deliveryId/chat/attachments/:fileId/complete` | Finish the upload and get the public URL. |
| `GET` | `/shipments/:deliveryId/chat/ws` | WebSocket for live events. |

Driver routes use the rider portal token: `/public/riders/:token/deliveries/:id/chat` and its `messages`, `read`, `attachments/presign`, `attachments/:fileId/complete` and `ws` children. The driver must be the driver assigned to that shipment.

### Image upload flow

1. `POST .../chat/attachments/presign` returns `file_id`, `upload_url` and `headers`.
2. The browser sends `PUT upload_url` with those headers and the image file.
3. `POST .../chat/attachments/:fileId/complete` returns `url`.
4. `POST .../chat/messages` with `attachment_url`, `attachment_name`, `attachment_content_type` and `attachment_size_bytes` (and an optional `body` caption).

The server checks the URL belongs to the configured storage before it saves the message.

### WebSocket events

Each event is JSON: `{ "type": "...", "delivery_id": "<uuid>", "data": { ... } }`.

- `message.created`: `data.message` is the same message object the REST API returns.
- `message.read`: `data` has `user_id` or `driver_id`, `reader` and `role`.

The connection sends a ping every 25 seconds. The frontend reconnects with backoff and polls every 8 seconds as a fallback.

## Permissions summary

| Who | Read | Send | Join realtime |
| --- | --- | --- | --- |
| Shipment's registered customer | Yes | Yes, while open or in grace | Yes |
| Provider owner or active member of the shipment company | Yes | Yes, while open or in grace | Yes |
| Assigned driver (rider token) | Yes | Yes, while open or in grace | Yes |
| Platform support (read-only by default) | Yes | No (`403 chat_intervention_forbidden`) | Yes |
| Platform admin (intervention) | Yes | Yes, while open or in grace | Yes |
| Any other registered user | No (`403 chat_forbidden`) | No | No |
| Guest booking (no customer account) | No (`404 chat_unavailable`) | No | No |

## Administrative controls and dispute resolution

Staff use the admin dashboard. They do not need to be a chat participant.

### Permissions

- **Support staff (`platform_role = support`)**: read-only access to any shipment conversation. They can open the history, flag messages or the whole conversation, and close flags. They cannot send a participant-visible message. `GET /shipments/:deliveryId/chat` returns `can_send: false` and `me.can_intervene: false` for them.
- **Platform admins (`super_admin`, `admin`)**: the same access, plus intervention. They can send a message as BOL support (`me.can_intervene: true`). The reply uses the normal chat send endpoint, shows the admin's name and the `support` role, and is saved to the audit trail. Grace and read-only rules still apply.
- **Everyone else**: no admin access. Non-platform users get `403 platform_admin_required`. Only the shipment's customer, provider or assigned driver can use the participant endpoints.

### Admin API

| Method | Path | Use |
| --- | --- | --- |
| `GET` | `/admin/shipment-chats?q=&flagged=1` | List conversations with message count, open flag count and last message. |
| `GET` | `/admin/shipment-chats/:deliveryId` | Full review: shipment reference, participants, messages with sender identity and timestamps, flags, audit events, and `me.can_intervene`. |
| `POST` | `/admin/shipment-chats/:deliveryId/flags` | Flag one message (`message_id`) or the whole conversation. Body: `{ message_id?, category, note }`. Categories: `delivery_issue`, `cancellation`, `payment`, `complaint`, `abuse`, `other`. |
| `PATCH` | `/admin/shipment-chats/flags/:flagId` | Resolve, dismiss or reopen a flag. Body: `{ status: "resolved" \| "dismissed" \| "open", resolution_note }`. A note is required to resolve or dismiss. |
| `POST` | `/shipments/:deliveryId/chat/messages` | Admin intervention reply. Support accounts get `403`. |

Only one open flag is allowed per message and per conversation. A second open flag returns `409 already_flagged`. Flags keep the reason, note, who flagged it and when. Closing a flag keeps who decided, the resolution note and the time.

### Audit trail

Two records are written for every staff view and action:

- `shipment_chat_admin_events`: dedicated case history per shipment. Columns include actor name, email, role, action, note, message id, flag id, IP, user agent and time. Actions: `viewed`, `message_sent`, `flagged_message`, `flagged_conversation`, `flag_resolved`, `flag_dismissed`, `flag_reopened`. Repeated views by the same staff member within 2 minutes are merged into one row.
- `audit_logs` (global Activity logs page): actions `admin.shipment_chat_viewed`, `admin.shipment_chat_message_sent`, `admin.shipment_chat_flagged_message`, `admin.shipment_chat_flagged_conversation`, `admin.shipment_chat_flag_resolved`, `admin.shipment_chat_flag_dismissed`, `admin.shipment_chat_flag_reopened`.

### Evidence protection

- There are no edit or delete message endpoints.
- Database triggers block all updates to `shipment_messages`. They block deletes while the conversation still exists.
- The same rule protects `shipment_conversations`, `shipment_message_reads` and `shipment_chat_flags` (only status and resolution fields can change). `shipment_chat_admin_events` cannot be changed at all.
- Rows are only removed by a cascade when the shipment or account itself is deleted.
- Messages keep their original `created_at`, sender user or driver id, sender role and the shipment link (`conversation_id` → `delivery_id`). Staff review shows the sender name, role, exact time, message id, read receipts and the shipment reference.
- If a customer or driver account is hard-deleted, the foreign key tries to clear the sender reference on messages. The trigger blocks this, so evidence stays intact. Soft deletes and status changes do not touch messages.

### Admin UI

- **Admin → Shipment chats** (`/admin/shipment-chats`) lists conversations. Search by tracking code, provider, customer, sender, receiver or delivery id. Filter to open flags.
- Open a conversation to see:
  - shipment reference and participants, with a copy button;
  - access banner: read-only for support, intervention for admins;
  - investigation flags: flag the conversation, flag a message, resolve, dismiss or reopen with a note;
  - full history with sender name, role, timestamp, message id, read-only image and read receipts;
  - audit trail of staff views and actions;
  - reply box for admins only.
- The page follows `unvibe.md`: flat colours, no gradients, no eyebrow labels, 44px tap targets, focus and disabled states, reduced motion.
- The page accepts `?delivery=<id>` to open one conversation directly.

### Setup

Apply migration `000063_shipment_chat_admin.up.sql`. It creates `shipment_chat_flags`, `shipment_chat_admin_events`, the protection triggers and indexes. `backend/internal/db/schema.sql` includes it.

## Read receipts and unread counts

- `shipment_message_reads` stores one row per message per reader (by `user_id` or `driver_id`).
- Unread means a message from someone else with no read row for the current reader.
- The UI shows "Seen by <name>" on your message once the other side has read it.

## UI

- `frontend/app/components/ShipmentChat.vue` is the shared dialog. It opens as a bottom sheet on mobile. Pass `rider-token` to use it in the driver portal.
- Customer dashboard (`/dashboard/customer/shipments`): each confirmed shipment card and the details dialog have a **Chat** button with an unread badge.
- Provider dashboard (`/dashboard/deliveries`): active deliveries and the full list have a **Chat** button with an unread badge.
- Driver portal (`/rider/<slug>`): the active delivery has a **Chat with the shipper** button. It uses the same dialog and the rider endpoints.
- Notification links open the chat with `?chat=<delivery id>`.
- The dialog follows `unvibe.md`: flat colours, no gradients, no eyebrow labels, no thick side borders, 44px tap targets, focus and disabled states, reduced-motion support.

## Tests

- `backend/internal/chat/hub_test.go`: local fan-out, subscribe and unsubscribe.
- `backend/internal/httpapi/shipment_chat_integration_test.go`:
  - route registration test (runs without a database),
  - full lifecycle and access test: auto-create, stranger blocked, send, unread badge, read receipts, empty message rejected, delivered grace period, read-only after grace, history kept,
  - guest booking has no chat,
  - support staff read-only access, admin intervention and audit events (`TestShipmentChatSupportReadOnlyAndAdminIntervention`),
  - flags, duplicate rejection, resolve and dismiss, list filter, audit log and evidence immutability (`TestShipmentChatFlagsAuditAndEvidenceProtection`),
  - admin detail needs an existing conversation (`TestShipmentChatAdminRequiresConversation`).

Integration tests need `TEST_DATABASE_URL` and a migrated database. Without it they are skipped.

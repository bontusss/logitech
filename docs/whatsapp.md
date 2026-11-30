# WhatsApp notifications

BOL sends WhatsApp messages through one provider-agnostic layer. Verification codes, booking
confirmations and delivery updates all call the same interface, so only
`WHATSAPP_PROVIDER` decides which backend is used.

```
service.SendWhatsAppCode ─┐
httpapi booking flow      ├─> whatsapp.Sender ─> whatsapp.Provider ─> MetaProvider / WAHAProvider
httpapi delivery updates  ┘        │                  │
                                   │                  └─ provider delivery-status webhook
                                   └─ whatsapp_messages table (status tracking)
```

- `backend/internal/whatsapp/provider.go` — `Provider`, `Notifier`, `Message`, `Receipt`.
- `backend/internal/whatsapp/templates.go` — the message catalogue: Meta template names and
  parameter order, plus the plain-text body WAHA sends.
- `backend/internal/whatsapp/meta.go` / `meta_provider.go` — the existing Cloud API client and
  its provider adapter.
- `backend/internal/whatsapp/waha.go` — WAHA provider (`POST /api/sendText`).
- `backend/internal/whatsapp/sender.go` — validation, retries, logging and status recording.
- `backend/internal/whatsapp/store.go` — persistence in `whatsapp_messages`.
- `backend/internal/whatsapp/factory.go` — builds the sender from configuration.

## Configuration

Shared settings:

| Variable | Meaning |
| --- | --- |
| `WHATSAPP_PROVIDER` | `meta` (default) or `waha`. |
| `WHATSAPP_RETRY_LIMIT` | Extra attempts after the first failure (default 2). Rate limits, 5xx responses and transport failures are retried; configuration and 4xx errors are not. |
| `WHATSAPP_RETRY_BASE_DELAY` | Base backoff, doubled per attempt and capped at 30s (default `1s`). |

Messages are only attempted for numbers in international E.164 format. If the active provider is
not configured the API still starts; a warning is logged and WhatsApp features are skipped
(number verification returns `whatsapp_unavailable`).

Delivery status is stored in the `whatsapp_messages` table, so run the migrations once after
deploying this version (`make m_up`).

### Meta WhatsApp Cloud API (`WHATSAPP_PROVIDER=meta`)

| Variable | Meaning |
| --- | --- |
| `WHATSAPP_ACCESS_TOKEN` | Cloud API access token. |
| `WHATSAPP_PHONE_NUMBER_ID` | Business phone-number ID. |
| `WHATSAPP_GRAPH_API_VERSION` | Graph API version (default `v23.0`). |
| `WHATSAPP_OTP_TEMPLATE` | Approved authentication template (default `bol_phone_verification`). |
| `WHATSAPP_TEMPLATE_BOOKING` | Approved booking-confirmation template. Empty disables that message on Meta. |
| `WHATSAPP_TEMPLATE_DELIVERY` | Approved delivery-update template. Empty disables that message on Meta. |
| `WHATSAPP_TEMPLATE_LANGUAGE` | Template language code (default `en_US`). |
| `WHATSAPP_META_VERIFY_TOKEN` | Token echoed during the webhook GET handshake. |
| `WHATSAPP_META_APP_SECRET` | App secret used to verify `X-Hub-Signature-256`. Recommended. |

Meta requires approved templates for business-initiated messages, and the body parameters must
match this order:

| Template | Body parameters |
| --- | --- |
| verification (`WHATSAPP_OTP_TEMPLATE`) | the six-digit code |
| booking (`WHATSAPP_TEMPLATE_BOOKING`) | `first_name`, `provider`, `tracking_code`, `tracking_url` |
| delivery (`WHATSAPP_TEMPLATE_DELIVERY`) | `first_name`, `status_label`, `provider`, `tracking_code`, `tracking_url` |

A sample verification body: `Your BOL verification code is {{1}}. It expires in 10 minutes.`
A sample delivery body: `Hi {{1}}, {{2}}. Delivery with {{3}} ({{4}}). Track it here: {{5}}`

Webhook setup in Meta Business Manager:

- Callback URL: `https://<api-host>/api/v1/webhooks/whatsapp/meta`
- Verify token: the value of `WHATSAPP_META_VERIFY_TOKEN`
- Subscribe to the `messages` field so `statuses` events are delivered.

## WAHA (`WHATSAPP_PROVIDER=waha`)

WAHA is a self-hosted WhatsApp HTTP API backed by WhatsApp Web.

> **WAHA must be linked to its own WhatsApp number.** Do not scan the QR code with the number
> that is registered to the Meta Cloud API / WhatsApp Business account. The Meta number belongs
> to the Cloud API and connecting it to WAHA conflicts with that registration. Use a separate
> SIM/number for WAHA and keep Meta credentials out of the WAHA configuration.

| Variable | Meaning |
| --- | --- |
| `WHATSAPP_WAHA_BASE_URL` | WAHA origin, e.g. `http://localhost:3000` (no `/api` suffix). |
| `WHATSAPP_WAHA_API_KEY` | WAHA API key, sent as `X-Api-Key`. |
| `WHATSAPP_WAHA_SESSION` | Session name to send from (default `default`). |
| `WHATSAPP_WAHA_WEBHOOK_SECRET` | Verifies inbound webhooks (`X-Webhook-Hmac` HMAC-SHA512 or `X-Webhook-Secret`). |

Minimal local instance (set `WAHA_API_KEY` in the container environment):

```bash
docker run -d --name waha -p 3000:3000 \
  -e WAHA_API_KEY=change-me \
  devlikeapro/waha
```

Then create the session and link the **separate** WhatsApp number:

```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "X-Api-Key: change-me" -H "Content-Type: application/json" \
  -d '{"name":"default"}'

# Open the returned QR in the WAHA dashboard/API and scan it with the WAHA-only number.
curl http://localhost:3000/api/screenshot -H "X-Api-Key: change-me" --output qr.png
```

Register the delivery-status webhook on the session (or with WAHA's global `WHATSAPP_HOOK_*`
variables) so message acknowledgements reach the API:

```bash
curl -X PUT http://localhost:3000/api/sessions/default \
  -H "X-Api-Key: change-me" -H "Content-Type: application/json" \
  -d '{
    "name": "default",
    "config": {
      "webhooks": [{
        "url": "https://<api-host>/api/v1/webhooks/whatsapp/waha",
        "events": ["message.ack"],
        "hmac": { "key": "<WHATSAPP_WAHA_WEBHOOK_SECRET>" }
      }]
    }
  }'
```

If your WAHA version supports fixed headers instead of HMAC, send
`X-Webhook-Secret: <WHATSAPP_WAHA_WEBHOOK_SECRET>` through `customHeaders`.

WAHA has no template catalogue. The same message definitions are rendered to plain text by
`templates.go`, so `WHATSAPP_TEMPLATE_*` names are not required and all three messages are sent
without template approval. WAHA Core allows one session per container; multi-session needs WAHA
Plus.

## Switching providers

1. Set `WHATSAPP_PROVIDER=meta` or `WHATSAPP_PROVIDER=waha` in `.env`.
2. Fill in that provider's variables (both blocks can coexist in one file).
3. Restart the API (`make run-be`, or recreate the container).

Nothing else changes: no code edits, no database changes, no frontend changes. The inactive
provider's webhook endpoint stays registered but is harmless while unused. Historical rows in
`whatsapp_messages` keep their original `provider` value, so status webhooks from the previous
provider still resolve correctly.

## Delivery status and retries

The sender records each accepted message in `whatsapp_messages` and logs every attempt:

- Meta statuses are read from `entry[].changes[].value.statuses[]` and verified with
  `X-Hub-Signature-256` when `WHATSAPP_META_APP_SECRET` is set.
- WAHA `message.ack` events are read from `payload.ackName`/`payload.ack` and verified against
  `WHATSAPP_WAHA_WEBHOOK_SECRET` when it is set.

Both map onto the canonical states below, and a status only moves forward:

| Canonical | Meta | WAHA |
| --- | --- | --- |
| `pending` | `pending` | `PENDING` / ack 0 |
| `sent` | `sent` | `SERVER` / ack 1 |
| `delivered` | `delivered` | `DEVICE` / ack 2 |
| `read` | `read` | `READ`, `PLAYED` / ack 3, 4 |
| `failed` | `failed`, `deleted`, `undelivered` | `ERROR` / ack -1 |

Logs include `provider`, `template`, `recipient`, `attempt` and `message_id`; the API never fails
a booking or status update because a WhatsApp message could not be sent.

## Checking the setup

```bash
# API health and provider selection
curl http://localhost:8080/health
grep "WhatsApp notifications" <api logs>

# Meta webhook handshake
curl "http://localhost:8080/api/v1/webhooks/whatsapp/meta?hub.mode=subscribe&hub.verify_token=$WHATSAPP_META_VERIFY_TOKEN&hub.challenge=ping"

# WAHA connectivity
curl http://localhost:3000/api/sessions -H "X-Api-Key: $WHATSAPP_WAHA_API_KEY"
```

Typical problems:

| Symptom | Cause |
| --- | --- |
| `whatsapp_unavailable` on send-code | `WHATSAPP_PROVIDER` credentials missing; check the startup warning. |
| Meta `unexpected status 400` | Template name or body param count does not match the approved template, or the recipient is not a WhatsApp number. |
| Meta `unexpected status 401/403` | Expired access token or the phone-number ID is not owned by the token's business. |
| WAHA `unexpected status 422/500` | Session is not `WORKING`; re-link the WAHA-only number. |
| Webhook returns 401 | Signature secret mismatch. Configure the same secret in WAHA/Meta and in `.env`. |

-- Full marketplace booking lifecycle: provider response, revised quotes,
-- Nomba payment collection, delivery verification, provider earnings and
-- end-of-day payouts.
--
-- The existing deliveries table remains the booking record. Legacy
-- request_status 'accepted' and status values keep working; new bookings use
-- the lifecycle values added below.

ALTER TABLE deliveries
  DROP CONSTRAINT IF EXISTS deliveries_request_status_check,
  DROP CONSTRAINT IF EXISTS deliveries_status_check,
  DROP CONSTRAINT IF EXISTS deliveries_payment_method_check;

ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_request_status_check
    CHECK (request_status IN (
      'pending', 'revised', 'awaiting_payment', 'confirmed',
      'accepted', 'declined', 'expired', 'cancelled'
    )),
  ADD CONSTRAINT deliveries_status_check
    CHECK (status IN (
      'requested', 'created', 'assigned', 'picked_up', 'in_transit',
      'out_for_delivery', 'delivered', 'delivery_failed', 'returned',
      'cancelled'
    )),
  ADD CONSTRAINT deliveries_payment_method_check
    CHECK (payment_method IN ('cash', 'pos', 'bank_transfer', 'nomba'));

ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS original_price_minor bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS revised_price_minor bigint,
  ADD COLUMN IF NOT EXISTS quote_note text,
  ADD COLUMN IF NOT EXISTS quote_proposed_at timestamptz,
  ADD COLUMN IF NOT EXISTS quote_accepted_at timestamptz,
  ADD COLUMN IF NOT EXISTS provider_response_deadline timestamptz,
  ADD COLUMN IF NOT EXISTS payment_deadline timestamptz,
  ADD COLUMN IF NOT EXISTS payment_reference text,
  ADD COLUMN IF NOT EXISTS payment_provider text,
  ADD COLUMN IF NOT EXISTS payment_status text NOT NULL DEFAULT 'unpaid'
    CHECK (payment_status IN ('unpaid', 'pending', 'paid', 'failed', 'reversed', 'refund_pending', 'refunded')),
  ADD COLUMN IF NOT EXISTS payment_verified_at timestamptz,
  ADD COLUMN IF NOT EXISTS receipt_number text,
  ADD COLUMN IF NOT EXISTS receipt_token text,
  ADD COLUMN IF NOT EXISTS receipt_issued_at timestamptz,
  ADD COLUMN IF NOT EXISTS delivery_code_hash text,
  ADD COLUMN IF NOT EXISTS delivery_code_expires_at timestamptz,
  ADD COLUMN IF NOT EXISTS delivery_code_attempts integer NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS delivery_code_used_at timestamptz,
  ADD COLUMN IF NOT EXISTS delivery_code_sent_at timestamptz,
  ADD COLUMN IF NOT EXISTS delivery_verified_at timestamptz,
  ADD COLUMN IF NOT EXISTS delivered_at timestamptz,
  ADD COLUMN IF NOT EXISTS proof_of_delivery_url text,
  ADD COLUMN IF NOT EXISTS recipient_confirmed_name text,
  ADD COLUMN IF NOT EXISTS commission_minor bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS provider_amount_minor bigint NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS disputed_at timestamptz,
  ADD COLUMN IF NOT EXISTS refunded_at timestamptz;

-- Existing accepted bookings keep their old meaning (price already agreed).
UPDATE deliveries
SET original_price_minor = delivery_price_minor
WHERE original_price_minor = 0 AND delivery_price_minor > 0;

UPDATE deliveries
SET provider_amount_minor = delivery_price_minor
WHERE provider_amount_minor = 0 AND delivery_price_minor > 0;

-- New pending requests get the default 30 minute provider window. The
-- application refreshes this on creation using the configured value.
UPDATE deliveries
SET provider_response_deadline = created_at + interval '30 minutes'
WHERE request_status = 'pending' AND provider_response_deadline IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS deliveries_payment_reference_unique
  ON deliveries (payment_reference) WHERE payment_reference IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS deliveries_receipt_number_unique
  ON deliveries (receipt_number) WHERE receipt_number IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS deliveries_receipt_token_unique
  ON deliveries (receipt_token) WHERE receipt_token IS NOT NULL;
CREATE INDEX IF NOT EXISTS deliveries_lifecycle_deadline_idx
  ON deliveries (request_status, provider_response_deadline, payment_deadline)
  WHERE request_status IN ('pending', 'revised', 'awaiting_payment');

CREATE TABLE IF NOT EXISTS booking_payments (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  delivery_id           uuid NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
  company_id            uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  customer_id           uuid REFERENCES users (id) ON DELETE SET NULL,
  reference             text NOT NULL UNIQUE,
  provider              text NOT NULL DEFAULT 'nomba',
  amount_minor          bigint NOT NULL CHECK (amount_minor > 0),
  currency              text NOT NULL DEFAULT 'NGN',
  status                text NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'successful', 'failed', 'reversed', 'refund_pending', 'refunded')),
  checkout_url          text,
  provider_order_id     text,
  provider_transaction_id text,
  failure_reason        text,
  metadata              jsonb NOT NULL DEFAULT '{}'::jsonb,
  paid_at               timestamptz,
  verified_at           timestamptz,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS booking_payments_delivery_idx
  ON booking_payments (delivery_id, created_at DESC);
CREATE INDEX IF NOT EXISTS booking_payments_customer_idx
  ON booking_payments (customer_id, created_at DESC);

CREATE TRIGGER booking_payments_set_updated_at
BEFORE UPDATE ON booking_payments
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- One immutable ledger row per paid booking. Balances are always derived from
-- these rows, never recomputed from bookings at payout time.
CREATE TABLE IF NOT EXISTS provider_ledger_entries (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id        uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id       uuid NOT NULL UNIQUE REFERENCES deliveries (id) ON DELETE RESTRICT,
  payment_id        uuid NOT NULL REFERENCES booking_payments (id) ON DELETE RESTRICT,
  booking_reference text NOT NULL,
  payment_reference text NOT NULL,
  gross_minor       bigint NOT NULL CHECK (gross_minor >= 0),
  commission_minor  bigint NOT NULL DEFAULT 0 CHECK (commission_minor >= 0),
  net_minor         bigint NOT NULL CHECK (net_minor >= 0),
  currency          text NOT NULL DEFAULT 'NGN',
  status            text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'available', 'payout_processing', 'paid', 'disputed', 'reversed')),
  available_at      timestamptz,
  payout_id         uuid,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS provider_ledger_company_status_idx
  ON provider_ledger_entries (company_id, status, available_at);
CREATE INDEX IF NOT EXISTS provider_ledger_payout_idx
  ON provider_ledger_entries (payout_id) WHERE payout_id IS NOT NULL;

CREATE TRIGGER provider_ledger_entries_set_updated_at
BEFORE UPDATE ON provider_ledger_entries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS provider_payout_accounts (
  company_id            uuid PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
  bank_code             text NOT NULL,
  bank_name             text NOT NULL,
  account_number        text NOT NULL,
  account_name          text NOT NULL,
  verified_at           timestamptz NOT NULL,
  verification_source   text NOT NULL DEFAULT 'nomba',
  updated_by            uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER provider_payout_accounts_set_updated_at
BEFORE UPDATE ON provider_payout_accounts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS payout_batches (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  business_date   date NOT NULL UNIQUE,
  status          text NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
  provider_count  integer NOT NULL DEFAULT 0,
  total_minor     bigint NOT NULL DEFAULT 0,
  currency        text NOT NULL DEFAULT 'NGN',
  started_at      timestamptz,
  completed_at    timestamptz,
  failure_reason  text,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER payout_batches_set_updated_at
BEFORE UPDATE ON payout_batches
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS provider_payouts (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  batch_id              uuid NOT NULL REFERENCES payout_batches (id) ON DELETE RESTRICT,
  company_id            uuid NOT NULL REFERENCES companies (id) ON DELETE RESTRICT,
  amount_minor          bigint NOT NULL CHECK (amount_minor > 0),
  currency              text NOT NULL DEFAULT 'NGN',
  status                text NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'processing', 'successful', 'failed', 'reversed')),
  reference             text NOT NULL UNIQUE,
  provider_transfer_id  text,
  bank_code             text NOT NULL,
  bank_name             text NOT NULL,
  account_number        text NOT NULL,
  account_name          text NOT NULL,
  failure_reason        text,
  requested_at          timestamptz,
  completed_at          timestamptz,
  last_checked_at       timestamptz,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now(),
  UNIQUE (batch_id, company_id)
);

CREATE INDEX IF NOT EXISTS provider_payouts_company_idx
  ON provider_payouts (company_id, created_at DESC);
CREATE INDEX IF NOT EXISTS provider_payouts_status_idx
  ON provider_payouts (status, created_at);

CREATE TRIGGER provider_payouts_set_updated_at
BEFORE UPDATE ON provider_payouts
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

ALTER TABLE provider_ledger_entries
  ADD CONSTRAINT provider_ledger_payout_fk
  FOREIGN KEY (payout_id) REFERENCES provider_payouts (id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS payment_refunds (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  payment_id            uuid NOT NULL REFERENCES booking_payments (id) ON DELETE RESTRICT,
  delivery_id           uuid NOT NULL REFERENCES deliveries (id) ON DELETE RESTRICT,
  amount_minor          bigint NOT NULL CHECK (amount_minor > 0),
  currency              text NOT NULL DEFAULT 'NGN',
  reason                text NOT NULL,
  status                text NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'refund_pending', 'refunded', 'failed', 'reversed')),
  provider_reference    text,
  requested_by          uuid REFERENCES users (id) ON DELETE SET NULL,
  failure_reason        text,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS payment_refunds_delivery_idx
  ON payment_refunds (delivery_id, created_at DESC);

CREATE TRIGGER payment_refunds_set_updated_at
BEFORE UPDATE ON payment_refunds
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS provider_recoveries (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id        uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  delivery_id       uuid NOT NULL REFERENCES deliveries (id) ON DELETE RESTRICT,
  refund_id         uuid NOT NULL REFERENCES payment_refunds (id) ON DELETE RESTRICT,
  amount_minor      bigint NOT NULL CHECK (amount_minor > 0),
  status            text NOT NULL DEFAULT 'open'
                    CHECK (status IN ('open', 'recovered', 'written_off')),
  note              text,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER provider_recoveries_set_updated_at
BEFORE UPDATE ON provider_recoveries
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

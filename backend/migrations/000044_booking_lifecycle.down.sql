DROP TABLE IF EXISTS provider_recoveries;
DROP TABLE IF EXISTS payment_refunds;
ALTER TABLE provider_ledger_entries DROP CONSTRAINT IF EXISTS provider_ledger_payout_fk;
DROP TABLE IF EXISTS provider_payouts;
DROP TABLE IF EXISTS payout_batches;
DROP TABLE IF EXISTS provider_payout_accounts;
DROP TABLE IF EXISTS provider_ledger_entries;
DROP TABLE IF EXISTS booking_payments;

DROP INDEX IF EXISTS deliveries_lifecycle_deadline_idx;
DROP INDEX IF EXISTS deliveries_receipt_token_unique;
DROP INDEX IF EXISTS deliveries_receipt_number_unique;
DROP INDEX IF EXISTS deliveries_payment_reference_unique;

ALTER TABLE deliveries
  DROP COLUMN IF EXISTS refunded_at,
  DROP COLUMN IF EXISTS disputed_at,
  DROP COLUMN IF EXISTS provider_amount_minor,
  DROP COLUMN IF EXISTS commission_minor,
  DROP COLUMN IF EXISTS recipient_confirmed_name,
  DROP COLUMN IF EXISTS proof_of_delivery_url,
  DROP COLUMN IF EXISTS delivered_at,
  DROP COLUMN IF EXISTS delivery_verified_at,
  DROP COLUMN IF EXISTS delivery_code_sent_at,
  DROP COLUMN IF EXISTS delivery_code_used_at,
  DROP COLUMN IF EXISTS delivery_code_attempts,
  DROP COLUMN IF EXISTS delivery_code_expires_at,
  DROP COLUMN IF EXISTS delivery_code_hash,
  DROP COLUMN IF EXISTS receipt_issued_at,
  DROP COLUMN IF EXISTS receipt_token,
  DROP COLUMN IF EXISTS receipt_number,
  DROP COLUMN IF EXISTS payment_verified_at,
  DROP COLUMN IF EXISTS payment_status,
  DROP COLUMN IF EXISTS payment_provider,
  DROP COLUMN IF EXISTS payment_reference,
  DROP COLUMN IF EXISTS payment_deadline,
  DROP COLUMN IF EXISTS provider_response_deadline,
  DROP COLUMN IF EXISTS quote_accepted_at,
  DROP COLUMN IF EXISTS quote_proposed_at,
  DROP COLUMN IF EXISTS quote_note,
  DROP COLUMN IF EXISTS revised_price_minor,
  DROP COLUMN IF EXISTS original_price_minor;

ALTER TABLE deliveries
  DROP CONSTRAINT IF EXISTS deliveries_payment_method_check,
  DROP CONSTRAINT IF EXISTS deliveries_status_check,
  DROP CONSTRAINT IF EXISTS deliveries_request_status_check;

ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_payment_method_check
    CHECK (payment_method IN ('cash', 'pos', 'bank_transfer')),
  ADD CONSTRAINT deliveries_status_check
    CHECK (status IN ('requested', 'created', 'assigned', 'picked_up', 'in_transit', 'delivered', 'cancelled')),
  ADD CONSTRAINT deliveries_request_status_check
    CHECK (request_status IN ('pending', 'accepted', 'declined'));

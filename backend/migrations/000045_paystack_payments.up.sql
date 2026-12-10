-- Replace Nomba with Paystack as the online payment provider.

ALTER TABLE deliveries
  DROP CONSTRAINT IF EXISTS deliveries_payment_method_check;

UPDATE deliveries SET payment_method = 'paystack' WHERE payment_method = 'nomba';

ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_payment_method_check
    CHECK (payment_method IN ('cash', 'pos', 'bank_transfer', 'paystack'));

UPDATE deliveries SET payment_provider = 'paystack' WHERE payment_provider = 'nomba';

UPDATE booking_payments SET provider = 'paystack' WHERE provider = 'nomba';

ALTER TABLE booking_payments
  ALTER COLUMN provider SET DEFAULT 'paystack';

UPDATE provider_payout_accounts SET verification_source = 'paystack' WHERE verification_source = 'nomba';

ALTER TABLE provider_payout_accounts
  ALTER COLUMN verification_source SET DEFAULT 'paystack';

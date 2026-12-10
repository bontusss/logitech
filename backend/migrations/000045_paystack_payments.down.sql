-- Restore Nomba as the online payment provider.

ALTER TABLE deliveries
  DROP CONSTRAINT IF EXISTS deliveries_payment_method_check;

UPDATE deliveries SET payment_method = 'nomba' WHERE payment_method = 'paystack';

ALTER TABLE deliveries
  ADD CONSTRAINT deliveries_payment_method_check
    CHECK (payment_method IN ('cash', 'pos', 'bank_transfer', 'nomba'));

UPDATE deliveries SET payment_provider = 'nomba' WHERE payment_provider = 'paystack';

UPDATE booking_payments SET provider = 'nomba' WHERE provider = 'paystack';

ALTER TABLE booking_payments
  ALTER COLUMN provider SET DEFAULT 'nomba';

UPDATE provider_payout_accounts SET verification_source = 'nomba' WHERE verification_source = 'paystack';

ALTER TABLE provider_payout_accounts
  ALTER COLUMN verification_source SET DEFAULT 'nomba';

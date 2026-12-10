-- Reuse Paystack transfer recipients across API restarts.

ALTER TABLE provider_payout_accounts
  ADD COLUMN IF NOT EXISTS paystack_recipient_code text;

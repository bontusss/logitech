-- Keep an encrypted copy of the delivery code so the shipper can see it and
-- send it to the receiver. The hash stays the only value used for verification.

ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS delivery_code_cipher text;

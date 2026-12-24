-- Admin switch for requiring a customer account before a booking is created.
ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS customer_booking_account_required boolean NOT NULL DEFAULT true;

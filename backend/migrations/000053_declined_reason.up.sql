-- Reasons a provider declines a booking request.
ALTER TABLE deliveries
  ADD COLUMN IF NOT EXISTS declined_reason text;

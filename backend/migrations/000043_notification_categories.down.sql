ALTER TABLE notification_preferences
  DROP COLUMN IF EXISTS bookings,
  DROP COLUMN IF EXISTS deliveries,
  DROP COLUMN IF EXISTS support,
  DROP COLUMN IF EXISTS account;

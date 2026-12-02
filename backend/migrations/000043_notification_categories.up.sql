ALTER TABLE notification_preferences
  ADD COLUMN bookings   boolean NOT NULL DEFAULT true,
  ADD COLUMN deliveries boolean NOT NULL DEFAULT true,
  ADD COLUMN support    boolean NOT NULL DEFAULT true,
  ADD COLUMN account    boolean NOT NULL DEFAULT true;

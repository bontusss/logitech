CREATE TABLE notification_preferences (
  user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  in_app     boolean NOT NULL DEFAULT true,
  push       boolean NOT NULL DEFAULT true,
  email      boolean NOT NULL DEFAULT true,
  whatsapp   boolean NOT NULL DEFAULT true,
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER notification_preferences_set_updated_at
BEFORE UPDATE ON notification_preferences
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

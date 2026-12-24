-- Testimonials shown on the homepage. Admins create, edit, hide and delete
-- them, and can turn the whole section on or off.

ALTER TABLE platform_settings
  ADD COLUMN IF NOT EXISTS show_testimonials boolean NOT NULL DEFAULT true;

CREATE TABLE testimonials (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name         text NOT NULL CHECK (length(btrim(name)) > 0),
  user_type    text NOT NULL CHECK (user_type IN ('shipper', 'partner')),
  rating       smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
  body         text NOT NULL CHECK (length(btrim(body)) > 0),
  published    boolean NOT NULL DEFAULT true,
  sort_order   integer NOT NULL DEFAULT 0,
  created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
  updated_by   uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX testimonials_order_idx ON testimonials (published, sort_order, created_at DESC);

CREATE TRIGGER testimonials_set_updated_at
BEFORE UPDATE ON testimonials
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

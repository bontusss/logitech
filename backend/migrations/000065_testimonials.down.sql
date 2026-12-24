DROP TRIGGER IF EXISTS testimonials_set_updated_at ON testimonials;
DROP TABLE IF EXISTS testimonials;
ALTER TABLE platform_settings DROP COLUMN IF EXISTS show_testimonials;

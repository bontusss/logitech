-- Phase 1 of address-first marketplace search: canonical state identity,
-- boundary data, neighbourhood shapes and the BOL resolution cache.
--
-- Existing geo_zones rows keep their IDs and text columns. state_id is an
-- additive link that lets the resolver return a real state ID without changing
-- provider zone or route configuration.

CREATE TABLE geo_states (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code         text NOT NULL UNIQUE,
  name         text NOT NULL UNIQUE,
  country_code text NOT NULL DEFAULT 'NG',
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER geo_states_set_updated_at
BEFORE UPDATE ON geo_states
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO geo_states (code, name) VALUES
  ('AB', 'Abia'),
  ('AD', 'Adamawa'),
  ('AK', 'Akwa Ibom'),
  ('AN', 'Anambra'),
  ('BA', 'Bauchi'),
  ('BY', 'Bayelsa'),
  ('BE', 'Benue'),
  ('BO', 'Borno'),
  ('CR', 'Cross River'),
  ('DE', 'Delta'),
  ('EB', 'Ebonyi'),
  ('ED', 'Edo'),
  ('EK', 'Ekiti'),
  ('EN', 'Enugu'),
  ('FC', 'FCT'),
  ('GO', 'Gombe'),
  ('IM', 'Imo'),
  ('JI', 'Jigawa'),
  ('KD', 'Kaduna'),
  ('KN', 'Kano'),
  ('KT', 'Katsina'),
  ('KE', 'Kebbi'),
  ('KO', 'Kogi'),
  ('KW', 'Kwara'),
  ('LA', 'Lagos'),
  ('NA', 'Nasarawa'),
  ('NI', 'Niger'),
  ('OG', 'Ogun'),
  ('ON', 'Ondo'),
  ('OS', 'Osun'),
  ('OY', 'Oyo'),
  ('PL', 'Plateau'),
  ('RI', 'Rivers'),
  ('SO', 'Sokoto'),
  ('TA', 'Taraba'),
  ('YO', 'Yobe'),
  ('ZA', 'Zamfara')
ON CONFLICT (code) DO NOTHING;

ALTER TABLE geo_zones
  ADD COLUMN state_id uuid REFERENCES geo_states (id) ON DELETE SET NULL;

CREATE INDEX geo_zones_state_id_idx ON geo_zones (state_id);

-- Fill state_id from the existing text value. Repeatable for known spelling
-- variants so old rows and future inserts land on the same state row.
CREATE OR REPLACE FUNCTION geo_state_id_for(country text, state_name text)
RETURNS uuid
LANGUAGE sql
STABLE
AS $$
  SELECT s.id
  FROM geo_states s
  WHERE s.country_code = country
    AND (
      lower(btrim(state_name)) = lower(s.name)
      OR lower(btrim(state_name)) = lower(s.code)
      OR lower(btrim(state_name)) = lower(s.name || ' State')
      OR (s.code = 'FC' AND lower(btrim(state_name)) IN ('fct', 'federal capital territory'))
    )
  ORDER BY s.name
  LIMIT 1;
$$;

UPDATE geo_zones
SET state_id = geo_state_id_for(country_code, state)
WHERE state_id IS NULL;

CREATE OR REPLACE FUNCTION set_geo_zone_state_id()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF NEW.state_id IS NULL THEN
    NEW.state_id := geo_state_id_for(NEW.country_code, NEW.state);
  END IF;
  RETURN NEW;
END;
$$;

CREATE TRIGGER geo_zones_set_state_id
BEFORE INSERT OR UPDATE OF state, country_code ON geo_zones
FOR EACH ROW EXECUTE FUNCTION set_geo_zone_state_id();

-- One row per imported boundary file/version. Source, version and licence
-- are kept with the data so the quality report can show them.
CREATE TABLE geo_boundary_datasets (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  kind            text NOT NULL CHECK (kind IN ('country', 'state', 'lga', 'neighbourhood')),
  source          text NOT NULL CHECK (source IN ('ocha_hdx', 'geoboundaries', 'bol')),
  dataset_version text NOT NULL,
  licence         text NOT NULL,
  attribution     text NOT NULL DEFAULT '',
  checksum        text NOT NULL,
  source_url      text NOT NULL DEFAULT '',
  imported_at     timestamptz NOT NULL DEFAULT now(),
  notes           text NOT NULL DEFAULT ''
);

CREATE INDEX geo_boundary_datasets_kind_source_idx
  ON geo_boundary_datasets (kind, source, imported_at DESC);

-- Boundary geometry is stored as GeoJSON geometry in jsonb. No PostGIS.
-- Bounding boxes let the resolver skip most polygons before a point test.
CREATE TABLE geo_country_boundaries (
  country_code text PRIMARY KEY,
  dataset_id   uuid NOT NULL REFERENCES geo_boundary_datasets (id) ON DELETE RESTRICT,
  geometry     jsonb NOT NULL CHECK (jsonb_typeof(geometry) = 'object'),
  min_lat      double precision NOT NULL,
  min_lng      double precision NOT NULL,
  max_lat      double precision NOT NULL,
  max_lng      double precision NOT NULL,
  simplified   boolean NOT NULL DEFAULT false,
  imported_at  timestamptz NOT NULL DEFAULT now(),
  CHECK (min_lat <= max_lat AND min_lng <= max_lng)
);

CREATE TABLE geo_state_boundaries (
  state_id    uuid PRIMARY KEY REFERENCES geo_states (id) ON DELETE CASCADE,
  dataset_id  uuid NOT NULL REFERENCES geo_boundary_datasets (id) ON DELETE RESTRICT,
  geometry    jsonb NOT NULL CHECK (jsonb_typeof(geometry) = 'object'),
  min_lat     double precision NOT NULL,
  min_lng     double precision NOT NULL,
  max_lat     double precision NOT NULL,
  max_lng     double precision NOT NULL,
  simplified  boolean NOT NULL DEFAULT false,
  imported_at timestamptz NOT NULL DEFAULT now(),
  CHECK (min_lat <= max_lat AND min_lng <= max_lng)
);

-- Only LGAs in supported states are imported. A supported state is one with
-- at least one active, listed provider route. Re-run geoimport when a new
-- state gets its first route.
CREATE TABLE geo_lga_boundaries (
  geo_zone_id   uuid PRIMARY KEY REFERENCES geo_zones (id) ON DELETE CASCADE,
  dataset_id    uuid NOT NULL REFERENCES geo_boundary_datasets (id) ON DELETE RESTRICT,
  official_state text NOT NULL,
  official_lga   text NOT NULL,
  official_code  text NOT NULL DEFAULT '',
  geometry      jsonb NOT NULL CHECK (jsonb_typeof(geometry) = 'object'),
  min_lat       double precision NOT NULL,
  min_lng       double precision NOT NULL,
  max_lat       double precision NOT NULL,
  max_lng       double precision NOT NULL,
  simplified    boolean NOT NULL DEFAULT false,
  imported_at   timestamptz NOT NULL DEFAULT now(),
  CHECK (min_lat <= max_lat AND min_lng <= max_lng)
);

CREATE INDEX geo_lga_boundaries_bbox_idx
  ON geo_lga_boundaries (min_lat, max_lat, min_lng, max_lng);

-- A neighbourhood shape is either a BOL polygon or a centre point plus radius.
-- The radius is limited to 150 m..1 km; the default for new circle shapes is
-- 400 m (set by the tool/UI that inserts them).
CREATE TABLE geo_neighbourhood_shapes (
  geo_zone_id  uuid PRIMARY KEY REFERENCES geo_zones (id) ON DELETE CASCADE,
  dataset_id   uuid REFERENCES geo_boundary_datasets (id) ON DELETE SET NULL,
  shape_kind   text NOT NULL CHECK (shape_kind IN ('polygon', 'circle')),
  geometry     jsonb,
  center_lat   double precision,
  center_lng   double precision,
  radius_m     integer,
  source       text NOT NULL CHECK (source IN ('bol_polygon', 'bol_point_radius')),
  confidence   numeric(4,3) NOT NULL DEFAULT 0.900
               CHECK (confidence >= 0 AND confidence <= 1),
  updated_by   uuid REFERENCES users (id) ON DELETE SET NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  CHECK (
    (shape_kind = 'polygon' AND geometry IS NOT NULL
      AND center_lat IS NULL AND center_lng IS NULL AND radius_m IS NULL
      AND source = 'bol_polygon')
    OR
    (shape_kind = 'circle' AND geometry IS NULL
      AND center_lat BETWEEN -90 AND 90 AND center_lng BETWEEN -180 AND 180
      AND radius_m BETWEEN 150 AND 1000
      AND source = 'bol_point_radius')
  )
);

CREATE TRIGGER geo_neighbourhood_shapes_set_updated_at
BEFORE UPDATE ON geo_neighbourhood_shapes
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Providers can suggest a shape; only an approved suggestion writes to
-- geo_neighbourhood_shapes. Pending and rejected rows never affect resolution.
CREATE TABLE geo_neighbourhood_shape_suggestions (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  company_id    uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
  geo_zone_id   uuid REFERENCES geo_zones (id) ON DELETE CASCADE,
  lga_zone_id   uuid REFERENCES geo_zones (id) ON DELETE CASCADE,
  proposed_name text NOT NULL DEFAULT '',
  shape_kind    text NOT NULL CHECK (shape_kind IN ('polygon', 'circle')),
  geometry      jsonb,
  center_lat    double precision,
  center_lng    double precision,
  radius_m      integer,
  note          text NOT NULL DEFAULT '',
  status        text NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'approved', 'rejected')),
  reviewed_by   uuid REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at   timestamptz,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CHECK (
    geo_zone_id IS NOT NULL
    OR (lga_zone_id IS NOT NULL AND length(btrim(proposed_name)) BETWEEN 2 AND 120)
  ),
  CHECK (
    (shape_kind = 'polygon' AND geometry IS NOT NULL
      AND center_lat IS NULL AND center_lng IS NULL AND radius_m IS NULL)
    OR
    (shape_kind = 'circle' AND geometry IS NULL
      AND center_lat BETWEEN -90 AND 90 AND center_lng BETWEEN -180 AND 180
      AND radius_m BETWEEN 150 AND 1000)
  )
);

CREATE INDEX geo_neighbourhood_shape_suggestions_status_idx
  ON geo_neighbourhood_shape_suggestions (status, created_at DESC);
CREATE INDEX geo_neighbourhood_shape_suggestions_company_idx
  ON geo_neighbourhood_shape_suggestions (company_id, created_at DESC);

CREATE TRIGGER geo_neighbourhood_shape_suggestions_set_updated_at
BEFORE UPDATE ON geo_neighbourhood_shape_suggestions
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Cache key is rounded coordinates (4 decimals, about 11 m). The result holds
-- only BOL data. A row is a miss when boundary_version is older than current.
CREATE TABLE location_resolution_cache (
  cache_key        text PRIMARY KEY,
  boundary_version bigint NOT NULL,
  result           jsonb NOT NULL CHECK (jsonb_typeof(result) = 'object'),
  expires_at       timestamptz NOT NULL,
  created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX location_resolution_cache_expires_idx
  ON location_resolution_cache (expires_at);

-- One row carries the current boundary version. Any boundary or shape change
-- bumps it, so cache rows resolved on older data become misses.
CREATE TABLE geo_boundary_version (
  id         boolean PRIMARY KEY DEFAULT true CHECK (id),
  version    bigint NOT NULL DEFAULT 0,
  updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO geo_boundary_version (id, version) VALUES (true, 0);

CREATE OR REPLACE FUNCTION bump_geo_boundary_version()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  UPDATE geo_boundary_version
  SET version = version + 1, updated_at = now()
  WHERE id = true;
  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  RETURN NEW;
END;
$$;

CREATE TRIGGER geo_country_boundaries_bump_version
AFTER INSERT OR UPDATE OR DELETE ON geo_country_boundaries
FOR EACH ROW EXECUTE FUNCTION bump_geo_boundary_version();

CREATE TRIGGER geo_state_boundaries_bump_version
AFTER INSERT OR UPDATE OR DELETE ON geo_state_boundaries
FOR EACH ROW EXECUTE FUNCTION bump_geo_boundary_version();

CREATE TRIGGER geo_lga_boundaries_bump_version
AFTER INSERT OR UPDATE OR DELETE ON geo_lga_boundaries
FOR EACH ROW EXECUTE FUNCTION bump_geo_boundary_version();

CREATE TRIGGER geo_neighbourhood_shapes_bump_version
AFTER INSERT OR UPDATE OR DELETE ON geo_neighbourhood_shapes
FOR EACH ROW EXECUTE FUNCTION bump_geo_boundary_version();

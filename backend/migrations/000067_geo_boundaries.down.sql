DROP TRIGGER IF EXISTS geo_neighbourhood_shapes_bump_version ON geo_neighbourhood_shapes;
DROP TRIGGER IF EXISTS geo_lga_boundaries_bump_version ON geo_lga_boundaries;
DROP TRIGGER IF EXISTS geo_state_boundaries_bump_version ON geo_state_boundaries;
DROP TRIGGER IF EXISTS geo_country_boundaries_bump_version ON geo_country_boundaries;
DROP FUNCTION IF EXISTS bump_geo_boundary_version();

DROP TABLE IF EXISTS geo_boundary_version;
DROP TABLE IF EXISTS location_resolution_cache;
DROP TABLE IF EXISTS geo_neighbourhood_shape_suggestions;
DROP TABLE IF EXISTS geo_neighbourhood_shapes;
DROP TABLE IF EXISTS geo_lga_boundaries;
DROP TABLE IF EXISTS geo_state_boundaries;
DROP TABLE IF EXISTS geo_country_boundaries;
DROP TABLE IF EXISTS geo_boundary_datasets;

DROP TRIGGER IF EXISTS geo_zones_set_state_id ON geo_zones;
DROP FUNCTION IF EXISTS set_geo_zone_state_id();
DROP FUNCTION IF EXISTS geo_state_id_for(text, text);

ALTER TABLE geo_zones DROP COLUMN IF EXISTS state_id;
DROP TABLE IF EXISTS geo_states;

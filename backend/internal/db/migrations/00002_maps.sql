-- +goose Up
CREATE TABLE maps (
    id         uuid    PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       text    NOT NULL UNIQUE,
    name       text    NOT NULL,
    sort_order integer NOT NULL DEFAULT 0,
    active     boolean NOT NULL DEFAULT true,
    CONSTRAINT maps_slug_format CHECK (slug ~ '^[a-z0-9_]{2,32}$'),
    CONSTRAINT maps_name_not_empty CHECK (char_length(name) > 0)
);

-- A map has one or more layers (levels). Maps like Nuke have two radar images,
-- told apart by altitude. The radar columns are filled as a set: the image and
-- the parameters that convert game coordinates to image pixels
--   pixel_x = (x - radar_origin_x) / radar_scale
--   pixel_y = (radar_origin_y - y) / radar_scale
-- Until a layer has them, all of them are NULL.
CREATE TABLE map_layers (
    id               uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    map_id           uuid             NOT NULL REFERENCES maps (id) ON DELETE CASCADE,
    slug             text             NOT NULL,
    name             text             NOT NULL,
    position         integer          NOT NULL,
    altitude_min     double precision,
    altitude_max     double precision,
    radar_image_path text,
    radar_width      integer,
    radar_height     integer,
    radar_origin_x   double precision,
    radar_origin_y   double precision,
    radar_scale      double precision,
    CONSTRAINT map_layers_map_slug_key UNIQUE (map_id, slug),
    CONSTRAINT map_layers_map_position_key UNIQUE (map_id, position),
    CONSTRAINT map_layers_slug_format CHECK (slug ~ '^[a-z0-9_]{2,32}$'),
    CONSTRAINT map_layers_name_not_empty CHECK (char_length(name) > 0),
    CONSTRAINT map_layers_altitude_order CHECK (
        altitude_min IS NULL OR altitude_max IS NULL OR altitude_min < altitude_max
    ),
    CONSTRAINT map_layers_radar_complete CHECK (
        (radar_image_path IS NULL
            AND radar_width IS NULL AND radar_height IS NULL
            AND radar_origin_x IS NULL AND radar_origin_y IS NULL AND radar_scale IS NULL)
        OR
        (radar_image_path IS NOT NULL
            AND radar_width IS NOT NULL AND radar_width > 0
            AND radar_height IS NOT NULL AND radar_height > 0
            AND radar_origin_x IS NOT NULL AND radar_origin_y IS NOT NULL
            AND radar_scale IS NOT NULL AND radar_scale > 0)
    )
);

-- +goose Down
DROP TABLE map_layers;
DROP TABLE maps;

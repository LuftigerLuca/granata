-- The map pool with its layers and radar data. The file is applied on every start
-- and is idempotent: rows are matched by slug, so editing a value here updates the
-- database. The exception is active, which only counts when a map is added: after that,
-- the admins decide whether a map is in the pool. Maps are never removed by the seed.
--
-- Radar data: the origin is the game coordinate of the upper left corner of the
-- image, the scale is game units per pixel (1024 x 1024 images). The values are the
-- ones of the game's overview files (pos_x, pos_y, scale), the altitude ranges those
-- of their "verticalsections". The images are fetched by `pnpm fetch:radars`, see
-- docs/radar-data.md.

INSERT INTO maps (slug, name, sort_order, active) VALUES
    ('ancient',  'Ancient',  1, true),
    ('anubis',   'Anubis',   2, true),
    ('dust2',    'Dust II',  3, true),
    ('inferno',  'Inferno',  4, true),
    ('mirage',   'Mirage',   5, true),
    ('nuke',     'Nuke',     6, true),
    ('overpass', 'Overpass', 7, true),
    ('train',    'Train',    8, true)
ON CONFLICT (slug) DO UPDATE
    SET name = EXCLUDED.name, sort_order = EXCLUDED.sort_order;

INSERT INTO map_layers (
    map_id, slug, name, position, altitude_min, altitude_max,
    radar_image_path, radar_width, radar_height, radar_origin_x, radar_origin_y, radar_scale
)
SELECT m.id, v.slug, v.name, v.position, v.altitude_min, v.altitude_max,
       v.image, 1024, 1024, v.origin_x, v.origin_y, v.scale
FROM (VALUES
    ('ancient',  'default', 'Default', 1, NULL::float8,  NULL::float8,  '/radar/ancient.png',     -2953::float8, 2164::float8, 5::float8),
    ('anubis',   'default', 'Default', 1, NULL,          NULL,          '/radar/anubis.png',      -2796,         3328,         5.22),
    ('dust2',    'default', 'Default', 1, NULL,          NULL,          '/radar/dust2.png',       -2476,         3239,         4.4),
    ('inferno',  'default', 'Default', 1, NULL,          NULL,          '/radar/inferno.png',     -2087,         3870,         4.9),
    ('mirage',   'default', 'Default', 1, NULL,          NULL,          '/radar/mirage.png',      -3230,         1713,         5),
    ('nuke',     'default', 'Upper',   1, -495,          10000,         '/radar/nuke.png',        -3453,         2887,         7),
    ('nuke',     'lower',   'Lower',   2, -10000,        -495,          '/radar/nuke_lower.png',  -3453,         2887,         7),
    ('overpass', 'default', 'Default', 1, NULL,          NULL,          '/radar/overpass.png',    -4831,         1781,         5.2),
    ('train',    'default', 'Upper',   1, -50,           20000,         '/radar/train.png',       -2308,         2078,         4.082077),
    ('train',    'lower',   'Lower',   2, -5000,         -50,           '/radar/train_lower.png', -2308,         2078,         4.082077)
) AS v (map_slug, slug, name, position, altitude_min, altitude_max, image, origin_x, origin_y, scale)
JOIN maps m ON m.slug = v.map_slug
ON CONFLICT (map_id, slug) DO UPDATE
    SET name = EXCLUDED.name,
        position = EXCLUDED.position,
        altitude_min = EXCLUDED.altitude_min,
        altitude_max = EXCLUDED.altitude_max,
        radar_image_path = EXCLUDED.radar_image_path,
        radar_width = EXCLUDED.radar_width,
        radar_height = EXCLUDED.radar_height,
        radar_origin_x = EXCLUDED.radar_origin_x,
        radar_origin_y = EXCLUDED.radar_origin_y,
        radar_scale = EXCLUDED.radar_scale;

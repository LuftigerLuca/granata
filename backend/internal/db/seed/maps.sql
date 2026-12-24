-- The map pool. The file is applied on every start and is idempotent: rows are
-- matched by slug, so editing a name or the order here updates the database.
-- Maps are never removed by the seed; take one out of the pool with a migration
-- or by setting active = false.
--
-- The radar columns (image, origin, scale) and the altitude ranges of the layers
-- are added together with the radar images.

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
    SET name = EXCLUDED.name, sort_order = EXCLUDED.sort_order, active = EXCLUDED.active;

INSERT INTO map_layers (map_id, slug, name, position)
SELECT m.id, v.slug, v.name, v.position
FROM (VALUES
    ('ancient',  'default', 'Default', 1),
    ('anubis',   'default', 'Default', 1),
    ('dust2',    'default', 'Default', 1),
    ('inferno',  'default', 'Default', 1),
    ('mirage',   'default', 'Default', 1),
    ('nuke',     'upper',   'Upper',   1),
    ('nuke',     'lower',   'Lower',   2),
    ('overpass', 'default', 'Default', 1),
    ('train',    'default', 'Default', 1)
) AS v (map_slug, slug, name, position)
JOIN maps m ON m.slug = v.map_slug
ON CONFLICT (map_id, slug) DO UPDATE
    SET name = EXCLUDED.name, position = EXCLUDED.position;

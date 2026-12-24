-- +goose Up
-- The first seed called the upper level of Nuke "upper". The layers are named like
-- the sections of the game's overview file ("default" and "lower"), which keeps
-- the mapping of imported demos trivial.
UPDATE map_layers
SET slug = 'default'
WHERE slug = 'upper' AND map_id = (SELECT id FROM maps WHERE slug = 'nuke');

-- +goose Down
UPDATE map_layers
SET slug = 'upper'
WHERE slug = 'default' AND map_id = (SELECT id FROM maps WHERE slug = 'nuke');

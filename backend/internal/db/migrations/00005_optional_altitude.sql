-- +goose Up
-- A position picked on the radar has no altitude, only x, y and a layer. NULL says
-- that it is not known, instead of a made-up number. The check constraint
-- lineups_coordinates_sane still holds for every altitude that is given.
ALTER TABLE lineups ALTER COLUMN throw_z DROP NOT NULL;
ALTER TABLE lineups ALTER COLUMN target_z DROP NOT NULL;

-- +goose Down
-- The old schema cannot say "not known", so unknown altitudes become 0.
UPDATE lineups SET throw_z = 0 WHERE throw_z IS NULL;
UPDATE lineups SET target_z = 0 WHERE target_z IS NULL;
ALTER TABLE lineups ALTER COLUMN throw_z SET NOT NULL;
ALTER TABLE lineups ALTER COLUMN target_z SET NOT NULL;

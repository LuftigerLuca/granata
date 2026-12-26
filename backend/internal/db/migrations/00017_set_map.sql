-- +goose Up
-- A set belongs to one map and only has lineups of it.
ALTER TABLE lineup_sets
    ADD COLUMN map_id uuid REFERENCES maps (id) ON DELETE RESTRICT,
    ADD COLUMN split_from uuid;

-- A set gets the map of its first lineup. Without lineups there is no map to derive.
UPDATE lineup_sets s SET map_id = (
    SELECT l.map_id FROM lineup_set_items i JOIN lineups l ON l.id = i.lineup_id
    WHERE i.set_id = s.id ORDER BY i.position LIMIT 1
);
DELETE FROM lineup_sets WHERE map_id IS NULL;

-- The lineups of every other map move to a new set. The original keeps its id, its share
-- link and its origin, because a user can have only one copy of a set.
INSERT INTO lineup_sets (owner_id, name, description, map_id, split_from, created_at, updated_at)
SELECT DISTINCT s.owner_id, s.name, s.description, l.map_id, s.id, s.created_at, s.updated_at
FROM lineup_sets s
JOIN lineup_set_items i ON i.set_id = s.id
JOIN lineups l ON l.id = i.lineup_id
WHERE l.map_id <> s.map_id;
UPDATE lineup_set_items i SET set_id = part.id
FROM lineup_sets part, lineups l
WHERE part.split_from = i.set_id AND l.id = i.lineup_id AND l.map_id = part.map_id;

-- All parts are named after their map; a long name is cut to make room for it.
UPDATE lineup_sets s SET name = rtrim(left(s.name, 117 - char_length(m.name))) || ' (' || m.name || ')'
FROM maps m
WHERE m.id = s.map_id
  AND (s.split_from IS NOT NULL OR EXISTS (SELECT 1 FROM lineup_sets part WHERE part.split_from = s.id));

ALTER TABLE lineup_sets
    DROP COLUMN split_from,
    ALTER COLUMN map_id SET NOT NULL,
    ADD CONSTRAINT lineup_sets_id_map_id_key UNIQUE (id, map_id);
ALTER TABLE lineups ADD CONSTRAINT lineups_id_map_id_key UNIQUE (id, map_id);

-- The map in both foreign keys is the same, so a set cannot have a lineup of another map, and
-- the map of a lineup cannot change while it is in a set.
ALTER TABLE lineup_set_items ADD COLUMN map_id uuid;
UPDATE lineup_set_items i SET map_id = s.map_id FROM lineup_sets s WHERE s.id = i.set_id;
ALTER TABLE lineup_set_items
    ALTER COLUMN map_id SET NOT NULL,
    DROP CONSTRAINT lineup_set_items_set_id_fkey,
    DROP CONSTRAINT lineup_set_items_lineup_id_fkey,
    ADD CONSTRAINT lineup_set_items_set_fkey
        FOREIGN KEY (set_id, map_id) REFERENCES lineup_sets (id, map_id) ON DELETE CASCADE,
    ADD CONSTRAINT lineup_set_items_lineup_fkey
        FOREIGN KEY (lineup_id, map_id) REFERENCES lineups (id, map_id) ON DELETE CASCADE;

-- +goose Down
-- Sets that were split stay split.
ALTER TABLE lineup_set_items
    DROP CONSTRAINT lineup_set_items_set_fkey,
    DROP CONSTRAINT lineup_set_items_lineup_fkey,
    DROP COLUMN map_id,
    ADD CONSTRAINT lineup_set_items_set_id_fkey
        FOREIGN KEY (set_id) REFERENCES lineup_sets (id) ON DELETE CASCADE,
    ADD CONSTRAINT lineup_set_items_lineup_id_fkey
        FOREIGN KEY (lineup_id) REFERENCES lineups (id) ON DELETE CASCADE;
ALTER TABLE lineups DROP CONSTRAINT lineups_id_map_id_key;
ALTER TABLE lineup_sets DROP CONSTRAINT lineup_sets_id_map_id_key, DROP COLUMN map_id;

-- name: CreateSet :one
INSERT INTO lineup_sets (owner_id, map_id, name, description) VALUES (@owner_id, @map_id, @name, @description)
RETURNING id;

-- name: UpdateSet :exec
UPDATE lineup_sets SET name = @name, description = @description, updated_at = now() WHERE id = @id;

-- name: DeleteSet :exec
DELETE FROM lineup_sets WHERE id = @id;

-- ListSets has the same columns, so that both share one conversion.
-- name: GetSet :one
SELECT s.id, s.owner_id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    m.slug AS map_slug, u.username AS owner_name,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count
FROM lineup_sets s
JOIN maps m ON m.id = s.map_id
JOIN users u ON u.id = s.owner_id
WHERE s.id = @id AND m.active;

-- name: ListSets :many
SELECT s.id, s.owner_id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    m.slug AS map_slug, u.username AS owner_name,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count
FROM lineup_sets s
JOIN maps m ON m.id = s.map_id
JOIN users u ON u.id = s.owner_id
WHERE m.active
ORDER BY s.created_at DESC, s.id;

-- name: ListLineupsOfSet :many
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug, u.username AS owner_name
FROM lineup_set_items i
JOIN lineups l ON l.id = i.lineup_id
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
JOIN users u ON u.id = l.owner_id
WHERE i.set_id = @set_id
ORDER BY i.position;

-- Makes changes of a set wait for each other.
-- name: LockSet :one
SELECT owner_id FROM lineup_sets WHERE id = @id FOR UPDATE;

-- name: ListSetLineupIDs :many
SELECT lineup_id FROM lineup_set_items WHERE set_id = @set_id ORDER BY position;

-- The lineup comes after the existing ones. No row is added for an unknown lineup; one of
-- another map than the set violates lineup_set_items_set_fkey.
-- name: AddSetLineup :one
INSERT INTO lineup_set_items (set_id, lineup_id, map_id, position)
SELECT @set_id::uuid, l.id, l.map_id,
    (SELECT coalesce(max(i.position), 0) + 1 FROM lineup_set_items i WHERE i.set_id = @set_id::uuid)
FROM lineups l WHERE l.id = @lineup_id
RETURNING lineup_id;

-- name: RemoveSetLineup :execrows
DELETE FROM lineup_set_items WHERE set_id = @set_id AND lineup_id = @lineup_id;

-- lineup_ids has to name every lineup of the set.
-- name: SortSetLineups :exec
UPDATE lineup_set_items SET position = array_position(@lineup_ids::uuid[], lineup_id)
WHERE set_id = @set_id;

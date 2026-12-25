-- The queries that return a set have the same columns, so that they share one conversion.

-- name: CreateSet :one
INSERT INTO lineup_sets (owner_id, name, description) VALUES (@owner_id, @name, @description)
RETURNING id, name, description, copied_from_owner, created_at, updated_at, 0::bigint AS lineup_count;

-- Only the owner can change a set: for anybody else no row matches.
-- name: UpdateSet :one
UPDATE lineup_sets s SET name = @name, description = @description, updated_at = now()
WHERE s.id = @id AND s.owner_id = @owner_id
RETURNING s.id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count;

-- name: DeleteSet :one
DELETE FROM lineup_sets WHERE id = @id AND owner_id = @owner_id
RETURNING id;

-- name: GetSet :one
SELECT s.id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count
FROM lineup_sets s
WHERE s.id = @id AND s.owner_id = @owner_id;

-- name: ListSets :many
SELECT s.id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count
FROM lineup_sets s
WHERE s.owner_id = @owner_id
ORDER BY s.created_at DESC, s.id;

-- name: ListLineupsOfSet :many
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug
FROM lineup_set_items i
JOIN lineups l ON l.id = i.lineup_id
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
WHERE i.set_id = @set_id
ORDER BY i.position;

-- Serializes changes to the lineups of a set; for anybody but the owner no row matches.
-- name: LockSet :one
SELECT id FROM lineup_sets WHERE id = @id AND owner_id = @owner_id FOR UPDATE;

-- name: ListSetLineupIDs :many
SELECT lineup_id FROM lineup_set_items WHERE set_id = @set_id ORDER BY position;

-- The lineup comes after the existing ones. No row is added for a lineup of somebody else.
-- name: AddSetLineup :one
INSERT INTO lineup_set_items (set_id, lineup_id, position)
SELECT @set_id::uuid, l.id,
    (SELECT coalesce(max(i.position), 0) + 1 FROM lineup_set_items i WHERE i.set_id = @set_id::uuid)
FROM lineups l WHERE l.id = @lineup_id AND l.owner_id = @owner_id
RETURNING lineup_id;

-- name: RemoveSetLineup :one
DELETE FROM lineup_set_items i USING lineup_sets s
WHERE i.set_id = @set_id AND i.lineup_id = @lineup_id AND s.id = i.set_id AND s.owner_id = @owner_id
RETURNING i.lineup_id;

-- lineup_ids has to name every lineup of the set.
-- name: SortSetLineups :exec
UPDATE lineup_set_items SET position = array_position(@lineup_ids::uuid[], lineup_id)
WHERE set_id = @set_id;

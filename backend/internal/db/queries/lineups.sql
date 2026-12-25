-- name: CreateLineup :one
INSERT INTO lineups (
    owner_id, map_id, throw_layer_id, target_layer_id, title, description,
    grenade_type, side, technique, strength,
    throw_x, throw_y, throw_z, target_x, target_y, target_z, pitch, yaw
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18
)
RETURNING id;

-- Only the owner can change a lineup: for anybody else no row matches.
-- name: UpdateLineup :one
UPDATE lineups SET
    map_id = $3, throw_layer_id = $4, target_layer_id = $5, title = $6, description = $7,
    grenade_type = $8, side = $9, technique = $10, strength = $11,
    throw_x = $12, throw_y = $13, throw_z = $14, target_x = $15, target_y = $16, target_z = $17,
    pitch = $18, yaw = $19, updated_at = now()
WHERE id = $1 AND owner_id = $2
RETURNING id;

-- name: DeleteLineup :execrows
DELETE FROM lineups WHERE id = $1 AND owner_id = $2;

-- name: GetLineup :one
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug
FROM lineups l
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
WHERE l.id = $1 AND l.owner_id = $2;

-- name: ListLineupsByOwner :many
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug
FROM lineups l
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
WHERE l.owner_id = $1
ORDER BY l.created_at DESC, l.id;

-- A no-op update makes RETURNING work for an existing tag.
-- name: UpsertTag :one
INSERT INTO tags (name) VALUES ($1)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- name: ClearLineupTags :exec
DELETE FROM lineup_tags WHERE lineup_id = $1;

-- name: AddLineupTag :exec
INSERT INTO lineup_tags (lineup_id, tag_id) VALUES ($1, $2);

-- name: ListTagsOfLineups :many
SELECT lt.lineup_id, t.name
FROM lineup_tags lt
JOIN tags t ON t.id = lt.tag_id
WHERE lt.lineup_id = ANY($1::uuid[])
ORDER BY t.name;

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

-- name: DeleteLineup :exec
DELETE FROM lineups WHERE id = $1 AND owner_id = $2;

-- Members of a team can read the lineups in its sets, like in every query with team_lineups.
-- name: GetLineup :one
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug, u.username AS owner_name
FROM lineups l
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
JOIN users u ON u.id = l.owner_id
WHERE l.id = @id
  AND (l.owner_id = @viewer_id OR EXISTS (SELECT 1 FROM team_lineups v WHERE v.user_id = @viewer_id AND v.lineup_id = l.id));

-- An empty filter matches everything. A lineup needs all of the tags, so the list
-- of tags must not have duplicates.
-- name: ListLineups :many
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug, u.username AS owner_name
FROM lineups l
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
JOIN users u ON u.id = l.owner_id
WHERE l.owner_id = @owner_id
  AND (@map::text = '' OR m.slug = @map::text)
  AND (cardinality(@grenade_types::text[]) = 0 OR l.grenade_type::text = ANY(@grenade_types::text[]))
  AND (@side::text = '' OR l.side::text = @side::text)
  AND (@search::text = ''
    OR strpos(lower(l.title), lower(@search::text)) > 0
    OR strpos(lower(l.description), lower(@search::text)) > 0)
  AND (
    SELECT count(*) FROM lineup_tags lt JOIN tags t ON t.id = lt.tag_id
    WHERE lt.lineup_id = l.id AND t.name = ANY(@tags::text[])
  ) = cardinality(@tags::text[])
ORDER BY l.created_at DESC, l.id
LIMIT @max_rows::bigint OFFSET @skip_rows::bigint;

-- name: ListTagsOfOwner :many
SELECT DISTINCT t.name
FROM tags t
JOIN lineup_tags lt ON lt.tag_id = t.id
JOIN lineups l ON l.id = lt.lineup_id
JOIN maps m ON m.id = l.map_id
WHERE l.owner_id = @owner_id AND (@map::text = '' OR m.slug = @map::text)
ORDER BY t.name;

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

-- Serializes changes to the media of a lineup; for anybody but the owner no row matches.
-- name: LockLineup :one
SELECT id FROM lineups WHERE id = $1 AND owner_id = $2 FOR UPDATE;

-- name: CountMedia :one
SELECT count(*) FROM lineup_media WHERE lineup_id = $1;

-- The new image comes after the existing ones.
-- name: CreateImage :one
INSERT INTO lineup_media (lineup_id, kind, storage_path, position)
SELECT @lineup_id::uuid, 'image', @storage_path::text, coalesce(max(m.position), 0) + 1
FROM lineup_media m WHERE m.lineup_id = @lineup_id::uuid
RETURNING id;

-- name: GetMediaPath :one
SELECT m.storage_path
FROM lineup_media m
JOIN lineups l ON l.id = m.lineup_id
WHERE m.id = @media_id AND l.id = @lineup_id
  AND (l.owner_id = @viewer_id OR EXISTS (SELECT 1 FROM team_lineups v WHERE v.user_id = @viewer_id AND v.lineup_id = l.id));

-- name: ListMediaPaths :many
SELECT storage_path FROM lineup_media WHERE lineup_id = $1;

-- name: ListMediaOfLineups :many
SELECT id, lineup_id FROM lineup_media
WHERE lineup_id = ANY($1::uuid[])
ORDER BY position;

-- name: DeleteMedia :one
DELETE FROM lineup_media m USING lineups l
WHERE m.id = @media_id AND l.id = @lineup_id AND l.owner_id = @owner_id AND l.id = m.lineup_id
RETURNING m.storage_path;

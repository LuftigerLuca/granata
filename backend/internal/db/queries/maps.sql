-- name: ListActiveMaps :many
SELECT * FROM maps WHERE active ORDER BY sort_order, name;

-- name: ListLayersOfActiveMaps :many
SELECT l.*
FROM map_layers l
JOIN maps m ON m.id = l.map_id
WHERE m.active
ORDER BY l.map_id, l.position;

-- name: GetActiveMapBySlug :one
SELECT * FROM maps WHERE slug = $1 AND active;

-- name: ListLayersByMap :many
SELECT * FROM map_layers WHERE map_id = $1 ORDER BY position;

-- name: ListAllMaps :many
SELECT id, slug, name, active FROM maps ORDER BY sort_order, name;

-- name: SetMapActive :execrows
UPDATE maps SET active = @active WHERE id = @id;

-- name: DatabaseSize :one
SELECT pg_database_size(current_database())::bigint;

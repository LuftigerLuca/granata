-- Makes parallel requests of one user wait for each other.
-- name: LockUser :exec
SELECT id FROM users WHERE id = @id FOR UPDATE;

-- name: CountUnfinishedDemos :one
SELECT count(*) FROM demo_imports WHERE owner_id = @owner_id AND status IN ('uploading', 'waiting', 'running');

-- name: CreateDemo :one
INSERT INTO demo_imports (owner_id, file_name, size) VALUES (@owner_id, @file_name, @size) RETURNING *;

-- name: ListDemos :many
SELECT sqlc.embed(d), coalesce(m.slug, '')::text AS map,
    (SELECT count(*) FROM demo_throws t WHERE t.demo_id = d.id) AS throws
FROM demo_imports d LEFT JOIN maps m ON m.id = d.map_id
WHERE d.owner_id = @owner_id ORDER BY d.created_at DESC, d.id;

-- name: ListAllDemos :many
SELECT sqlc.embed(d), u.username AS owner_name
FROM demo_imports d JOIN users u ON u.id = d.owner_id
ORDER BY d.created_at DESC, d.id;

-- name: GetDemo :one
SELECT sqlc.embed(d), coalesce(m.slug, '')::text AS map,
    (SELECT count(*) FROM demo_throws t WHERE t.demo_id = d.id) AS throws
FROM demo_imports d LEFT JOIN maps m ON m.id = d.map_id
WHERE d.id = @id AND d.owner_id = @owner_id;

-- Only succeeds when no other request has added this part in the meantime.
-- name: AddDemoPart :one
UPDATE demo_imports SET
    received = received + @part_size::bigint,
    status = CASE WHEN received + @part_size::bigint = size THEN 'waiting' ELSE 'uploading' END::demo_status,
    updated_at = now()
WHERE id = @id AND owner_id = @owner_id AND status = 'uploading' AND received = @part_offset::bigint
RETURNING *;

-- name: DeleteDemo :execrows
DELETE FROM demo_imports WHERE id = @id AND owner_id = @owner_id;

-- name: DeleteAnyDemo :execrows
DELETE FROM demo_imports WHERE id = @id;

-- name: ClaimDemo :one
UPDATE demo_imports SET status = 'running', attempts = attempts + 1
WHERE id = (
    SELECT w.id FROM demo_imports w WHERE w.status = 'waiting' ORDER BY w.updated_at, w.id LIMIT 1 FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- Changes nothing when the demo was deleted in the meantime.
-- name: FinishDemo :execrows
UPDATE demo_imports SET status = @status, problem = @problem, map_id = @map_id, rounds = @rounds, updated_at = now() WHERE id = @id AND status = 'running';

-- Demos that were running when the server stopped wait again, but not forever: one that
-- brings the server down would do that again and again.
-- name: RequeueDemos :exec
UPDATE demo_imports SET
    status = CASE WHEN attempts < @max_attempts::integer THEN 'waiting' ELSE 'failed' END::demo_status,
    problem = CASE WHEN attempts < @max_attempts::integer THEN NULL ELSE 'internal' END::demo_problem
WHERE status = 'running';

-- name: DeleteAbandonedDemos :exec
DELETE FROM demo_imports WHERE status = 'uploading' AND updated_at < @before::timestamptz;

-- The demos whose file is still needed.
-- name: ListUnfinishedDemos :many
SELECT id FROM demo_imports WHERE status IN ('uploading', 'waiting', 'running');

-- name: CreateDemoThrow :exec
INSERT INTO demo_throws (
    demo_id, round, tick, player, throw_layer_id, target_layer_id, grenade_type, side, technique, strength,
    throw_x, throw_y, throw_z, target_x, target_y, target_z, pitch, yaw, path, player_id
) VALUES (
    @demo_id, @round, @tick, @player, @throw_layer_id, @target_layer_id, @grenade_type, @side, @technique, @strength,
    @throw_x, @throw_y, @throw_z, @target_x, @target_y, @target_z, @pitch, @yaw, @path, @player_id
);

-- name: ListDemoThrows :many
SELECT sqlc.embed(t), a.slug AS throw_layer_slug, b.slug AS target_layer_slug
FROM demo_throws t
JOIN map_layers a ON a.id = t.throw_layer_id
JOIN map_layers b ON b.id = t.target_layer_id
WHERE t.demo_id = @demo_id ORDER BY t.tick, t.id;

-- The lineups on the map of a demo, to compare them with its throws. Of lineups that are
-- equally similar the first one counts: an own one, then the oldest, so not a copy.
-- name: ListLineupsOnMapOfDemo :many
SELECT l.id, l.title, l.grenade_type, l.side, l.technique, l.strength, a.slug AS throw_layer_slug, b.slug AS target_layer_slug,
    l.throw_x, l.throw_y, l.target_x, l.target_y, l.pitch, l.yaw
FROM demo_imports d
JOIN maps m ON m.id = d.map_id
JOIN lineups l ON l.map_id = m.id
JOIN map_layers a ON a.id = l.throw_layer_id
JOIN map_layers b ON b.id = l.target_layer_id
WHERE d.id = @demo_id AND m.active
ORDER BY (l.owner_id = @viewer_id) DESC, l.created_at, l.id;

-- name: CreateDemoRound :exec
INSERT INTO demo_rounds (
    demo_id, number, start_tick, freeze_end_tick, end_tick,
    planted_tick, planted_x, planted_y, planted_z, planted_layer_id, players
) VALUES (
    @demo_id, @number, @start_tick, @freeze_end_tick, @end_tick,
    @planted_tick, @planted_x, @planted_y, @planted_z, @planted_layer_id, @players
);

-- name: ListDemoRounds :many
SELECT number, freeze_end_tick, end_tick, planted_tick FROM demo_rounds WHERE demo_id = @demo_id ORDER BY number;

-- name: GetDemoRound :one
SELECT sqlc.embed(r), coalesce(l.slug, '')::text AS planted_layer_slug
FROM demo_rounds r LEFT JOIN map_layers l ON l.id = r.planted_layer_id
WHERE r.demo_id = @demo_id AND r.number = @number;

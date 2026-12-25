-- Makes parallel requests of one user wait for each other.
-- name: LockUser :exec
SELECT id FROM users WHERE id = @id FOR UPDATE;

-- name: CountUnfinishedDemos :one
SELECT count(*) FROM demo_imports WHERE owner_id = @owner_id AND status IN ('uploading', 'waiting', 'running');

-- name: CreateDemo :one
INSERT INTO demo_imports (owner_id, file_name, size) VALUES (@owner_id, @file_name, @size) RETURNING *;

-- name: ListDemos :many
SELECT * FROM demo_imports WHERE owner_id = @owner_id ORDER BY created_at DESC, id;

-- name: GetDemo :one
SELECT * FROM demo_imports WHERE id = @id AND owner_id = @owner_id;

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

-- name: ClaimDemo :one
UPDATE demo_imports SET status = 'running', attempts = attempts + 1
WHERE id = (
    SELECT w.id FROM demo_imports w WHERE w.status = 'waiting' ORDER BY w.updated_at, w.id LIMIT 1 FOR UPDATE SKIP LOCKED
)
RETURNING *;

-- name: FinishDemo :exec
UPDATE demo_imports SET status = @status, problem = @problem, updated_at = now() WHERE id = @id AND status = 'running';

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

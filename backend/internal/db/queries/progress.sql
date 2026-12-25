-- name: ListProgress :many
SELECT lineup_id, status, favorite, due_on FROM lineup_progress
WHERE user_id = @user_id AND lineup_id = ANY(@lineup_ids::uuid[]);

-- NULL leaves a value as it is. The status new also clears the schedule. No row is stored for a lineup of somebody else.
-- name: UpdateProgress :one
INSERT INTO lineup_progress AS p (user_id, lineup_id, status, favorite)
SELECT l.owner_id, l.id,
    coalesce(sqlc.narg('status')::learning_status, 'new'), coalesce(sqlc.narg('favorite')::boolean, false)
FROM lineups l WHERE l.id = @lineup_id AND l.owner_id = @user_id
ON CONFLICT (user_id, lineup_id) DO UPDATE SET
    status = coalesce(sqlc.narg('status')::learning_status, p.status),
    favorite = coalesce(sqlc.narg('favorite')::boolean, p.favorite),
    repetitions = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN 0 ELSE p.repetitions END,
    interval_days = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN 0 ELSE p.interval_days END,
    ease = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN 2.5 ELSE p.ease END,
    due_on = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN NULL ELSE p.due_on END,
    updated_at = now()
RETURNING p.status, p.favorite, p.due_on;

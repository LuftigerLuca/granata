-- name: ListProgress :many
SELECT lineup_id, status, favorite, due_on FROM lineup_progress
WHERE user_id = @user_id AND lineup_id = ANY(@lineup_ids::uuid[]);

-- NULL leaves a value as it is. The status new also clears the schedule. No row is stored for a lineup that the user cannot read.
-- name: UpdateProgress :one
INSERT INTO lineup_progress AS p (user_id, lineup_id, status, favorite)
SELECT @user_id::uuid, l.id,
    coalesce(sqlc.narg('status')::learning_status, 'new'), coalesce(sqlc.narg('favorite')::boolean, false)
FROM lineups l WHERE l.id = @lineup_id
  AND (l.owner_id = @user_id::uuid OR EXISTS (SELECT 1 FROM team_lineups v WHERE v.user_id = @user_id::uuid AND v.lineup_id = l.id))
ON CONFLICT (user_id, lineup_id) DO UPDATE SET
    status = coalesce(sqlc.narg('status')::learning_status, p.status),
    favorite = coalesce(sqlc.narg('favorite')::boolean, p.favorite),
    repetitions = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN 0 ELSE p.repetitions END,
    interval_days = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN 0 ELSE p.interval_days END,
    ease = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN 2.5 ELSE p.ease END,
    due_on = CASE WHEN sqlc.narg('status')::learning_status = 'new' THEN NULL ELSE p.due_on END,
    updated_at = now()
RETURNING p.status, p.favorite, p.due_on;

-- One row for each map and grenade type that the user has lineups for: their own and
-- those of their teams that they started to learn. Due counts the same lineups as
-- ListDueLineups.
-- name: SummarizeProgress :many
SELECT m.slug AS map_slug, l.grenade_type,
    count(*) FILTER (WHERE coalesce(p.status, 'new') = 'new') AS new_count,
    count(*) FILTER (WHERE p.status = 'learning') AS learning_count,
    count(*) FILTER (WHERE p.status = 'known') AS known_count,
    count(*) FILTER (WHERE p.due_on <= @today::date OR (p.due_on IS NULL AND p.status = 'learning')) AS due_count
FROM lineups l
JOIN maps m ON m.id = l.map_id
LEFT JOIN lineup_progress p ON p.lineup_id = l.id AND p.user_id = @user_id
WHERE m.active AND (l.owner_id = @user_id OR (
    p.status <> 'new' AND EXISTS (SELECT 1 FROM team_lineups v WHERE v.user_id = @user_id AND v.lineup_id = l.id)
))
GROUP BY m.id, l.grenade_type
ORDER BY m.sort_order, m.name, l.grenade_type;

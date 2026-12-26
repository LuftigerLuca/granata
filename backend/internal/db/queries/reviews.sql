-- name: GetSchedule :one
SELECT status, repetitions, interval_days, ease, due_on FROM lineup_progress
WHERE user_id = @user_id AND lineup_id = @lineup_id;

-- Makes the reviews of a lineup wait for each other.
-- name: LockLineupToReview :one
SELECT l.id FROM lineups l WHERE l.id = @lineup_id
  AND (l.owner_id = @user_id OR EXISTS (SELECT 1 FROM team_lineups v WHERE v.user_id = @user_id AND v.lineup_id = l.id))
FOR NO KEY UPDATE;

-- name: StoreReview :one
INSERT INTO lineup_progress AS p (user_id, lineup_id, status, repetitions, interval_days, ease, due_on)
VALUES (@user_id, @lineup_id, @status, @repetitions, @interval_days, @ease, @due_on)
ON CONFLICT (user_id, lineup_id) DO UPDATE SET
    status = EXCLUDED.status, repetitions = EXCLUDED.repetitions, interval_days = EXCLUDED.interval_days,
    ease = EXCLUDED.ease, due_on = EXCLUDED.due_on, updated_at = now()
RETURNING p.status, p.favorite, p.due_on;

-- Due are the lineups whose day has come, the longest overdue first, and then those
-- that the user wants to learn but never reviewed. Maps that are not active have no page
-- and no radar for the user, so their lineups wait.
-- name: ListDueLineups :many
SELECT sqlc.embed(l), m.slug AS map_slug, tl.slug AS throw_layer_slug, gl.slug AS target_layer_slug, u.username AS owner_name
FROM lineup_progress p
JOIN lineups l ON l.id = p.lineup_id
JOIN users u ON u.id = l.owner_id
JOIN maps m ON m.id = l.map_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
WHERE p.user_id = @user_id AND m.active
  AND (l.owner_id = @user_id OR EXISTS (SELECT 1 FROM team_lineups v WHERE v.user_id = @user_id AND v.lineup_id = l.id))
  AND (p.due_on <= @today::date OR (p.due_on IS NULL AND p.status = 'learning'))
ORDER BY p.due_on NULLS LAST, l.created_at, l.id
LIMIT @max_rows::bigint;

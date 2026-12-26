-- name: CreateSet :one
INSERT INTO lineup_sets (owner_id, name, description) VALUES (@owner_id, @name, @description)
RETURNING id;

-- name: UpdateSet :exec
UPDATE lineup_sets SET name = @name, description = @description, updated_at = now() WHERE id = @id;

-- name: DeleteSet :exec
DELETE FROM lineup_sets WHERE id = @id;

-- The viewer is the owner of the set or a member of its team. ListSets has the same
-- columns, so that both share one conversion.
-- name: GetSet :one
SELECT s.id, s.owner_id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    u.username AS owner_name, s.team_id, t.name AS team_name, m.role AS team_role,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count
FROM lineup_sets s
JOIN users u ON u.id = s.owner_id
LEFT JOIN teams t ON t.id = s.team_id
LEFT JOIN team_members m ON m.team_id = s.team_id AND m.user_id = @viewer_id
WHERE s.id = @id AND (s.owner_id = @viewer_id OR m.user_id IS NOT NULL);

-- name: ListSets :many
SELECT s.id, s.owner_id, s.name, s.description, s.copied_from_owner, s.created_at, s.updated_at,
    u.username AS owner_name, s.team_id, t.name AS team_name, m.role AS team_role,
    (SELECT count(*) FROM lineup_set_items i WHERE i.set_id = s.id) AS lineup_count
FROM lineup_sets s
JOIN users u ON u.id = s.owner_id
LEFT JOIN teams t ON t.id = s.team_id
LEFT JOIN team_members m ON m.team_id = s.team_id AND m.user_id = @viewer_id
WHERE s.owner_id = @viewer_id OR m.user_id IS NOT NULL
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

-- Keeps the members of the team of a set until the end of the transaction (LockTeam waits).
-- name: LockTeamOfSet :exec
SELECT t.id FROM teams t JOIN lineup_sets s ON s.team_id = t.id WHERE s.id = @set_id FOR SHARE OF t;

-- The same for a team of the user, whose role it returns.
-- name: LockTeamToShare :one
SELECT m.role FROM teams t JOIN team_members m ON m.team_id = t.id
WHERE t.id = @team_id AND m.user_id = @user_id FOR SHARE OF t;

-- Makes changes of a set wait for each other. No row matches for somebody who cannot see it.
-- name: LockSet :one
SELECT s.owner_id, m.role FROM lineup_sets s
LEFT JOIN team_members m ON m.team_id = s.team_id AND m.user_id = @user_id
WHERE s.id = @id AND (s.owner_id = @user_id OR m.user_id IS NOT NULL)
FOR UPDATE OF s;

-- When a set changes its team, the lineups of the other members leave it.
-- name: DropLineupsOfOthers :exec
DELETE FROM lineup_set_items i USING lineup_sets s, lineups l
WHERE s.id = @set_id AND i.set_id = s.id AND l.id = i.lineup_id
  AND l.owner_id <> s.owner_id AND s.team_id IS DISTINCT FROM sqlc.narg('team_id')::uuid;

-- name: SetTeamOfSet :exec
UPDATE lineup_sets SET team_id = sqlc.narg('team_id')::uuid, updated_at = now() WHERE id = @set_id;

-- name: ListSetLineupIDs :many
SELECT lineup_id FROM lineup_set_items WHERE set_id = @set_id ORDER BY position;

-- The lineup comes after the existing ones. No row is added for a lineup of somebody else.
-- name: AddSetLineup :one
INSERT INTO lineup_set_items (set_id, lineup_id, position)
SELECT @set_id::uuid, l.id,
    (SELECT coalesce(max(i.position), 0) + 1 FROM lineup_set_items i WHERE i.set_id = @set_id::uuid)
FROM lineups l WHERE l.id = @lineup_id AND l.owner_id = @owner_id
RETURNING lineup_id;

-- name: RemoveSetLineup :execrows
DELETE FROM lineup_set_items WHERE set_id = @set_id AND lineup_id = @lineup_id;

-- lineup_ids has to name every lineup of the set.
-- name: SortSetLineups :exec
UPDATE lineup_set_items SET position = array_position(@lineup_ids::uuid[], lineup_id)
WHERE set_id = @set_id;

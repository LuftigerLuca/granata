-- name: CreateTeam :one
INSERT INTO teams (name) VALUES (@name) RETURNING *;

-- name: ListTeams :many
SELECT sqlc.embed(t), m.role, (SELECT count(*) FROM team_members a WHERE a.team_id = t.id) AS members
FROM teams t JOIN team_members m ON m.team_id = t.id
WHERE m.user_id = @user_id ORDER BY t.name, t.id;

-- name: GetTeam :one
SELECT sqlc.embed(t), m.role, (SELECT count(*) FROM team_members a WHERE a.team_id = t.id) AS members
FROM teams t JOIN team_members m ON m.team_id = t.id
WHERE t.id = @id AND m.user_id = @user_id;

-- Makes changes of one team wait for each other. No row for somebody who is not a member.
-- name: LockTeam :one
SELECT m.role FROM teams t JOIN team_members m ON m.team_id = t.id
WHERE t.id = @id AND m.user_id = @user_id FOR UPDATE OF t;

-- name: RenameTeam :exec
UPDATE teams SET name = @name WHERE id = @id;

-- name: DeleteTeam :exec
DELETE FROM teams WHERE id = @id;

-- The owner comes first.
-- name: ListTeamMembers :many
SELECT u.id, u.username, m.role FROM team_members m JOIN users u ON u.id = m.user_id
WHERE m.team_id = @team_id ORDER BY m.role <> 'owner', u.username;

-- name: CountTeamMembers :one
SELECT count(*) FROM team_members WHERE team_id = @team_id;

-- Adds no row for somebody who is a member already.
-- name: AddTeamMember :execrows
INSERT INTO team_members (team_id, user_id, role) VALUES (@team_id, @user_id, @role) ON CONFLICT DO NOTHING;

-- name: SetTeamRole :execrows
UPDATE team_members SET role = @role WHERE team_id = @team_id AND user_id = @user_id;

-- name: RemoveTeamMember :execrows
DELETE FROM team_members WHERE team_id = @team_id AND user_id = @user_id;

-- Before a member leaves: the lineups of the member leave the sets of the others, and
-- theirs leave the sets of the member.
-- name: SeparateMember :exec
DELETE FROM lineup_set_items i USING lineup_sets s, lineups l
WHERE s.team_id = @team_id::uuid AND i.set_id = s.id AND l.id = i.lineup_id
  AND l.owner_id <> s.owner_id AND @user_id::uuid IN (l.owner_id, s.owner_id);

-- The same for all members, before a team is deleted.
-- name: SeparateMembers :exec
DELETE FROM lineup_set_items i USING lineup_sets s, lineups l
WHERE s.team_id = @team_id::uuid AND i.set_id = s.id AND l.id = i.lineup_id AND l.owner_id <> s.owner_id;

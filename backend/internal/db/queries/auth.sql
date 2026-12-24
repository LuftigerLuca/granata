-- name: CreateUser :one
INSERT INTO users (username, password_hash)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: GetUserBySessionTokenHash :one
SELECT u.*
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: CreateInvitation :one
INSERT INTO invitations (code_hash, created_by, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: LockUsableInvitation :one
SELECT * FROM invitations
WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()
FOR UPDATE;

-- name: MarkInvitationUsed :exec
UPDATE invitations SET used_by = $2, used_at = now() WHERE id = $1;

-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

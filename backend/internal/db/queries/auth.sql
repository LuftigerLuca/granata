-- name: CreateUser :one
INSERT INTO users (username, password_hash)
VALUES ($1, $2)
RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: GetUserBySessionTokenHash :one
SELECT sqlc.embed(u), (u.last_active_at < now() - interval '1 minute')::boolean AS activity_outdated
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now() AND u.blocked_at IS NULL;

-- After 4 hours without activity a new visit starts, and the news are what was added since the
-- last one ended. The 30 seconds before that are for content that was still being written then:
-- created_at is the start of the transaction, and a copy can take 15 seconds (copyTimeout in
-- internal/lineups) until others see it. Requests arrive in parallel: the second one waits for the first, sees the new
-- time and changes nothing.
-- name: MarkActive :exec
UPDATE users SET
    news_since = CASE WHEN last_active_at < now() - interval '4 hours' THEN last_active_at - interval '30 seconds' ELSE news_since END,
    last_active_at = now()
WHERE id = @id AND last_active_at < now() - interval '1 minute';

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

-- No row is added when the user was blocked or got a new password since the password was checked.
-- The lock makes a change that is under way finish first.
-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
SELECT @token_hash, u.id, @expires_at FROM users u
WHERE u.id = @user_id AND u.password_hash = @password_hash AND u.blocked_at IS NULL
FOR SHARE
RETURNING *;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteSessionsOfUser :exec
DELETE FROM sessions WHERE user_id = @user_id;

-- A user has one link at a time.
-- name: CreatePasswordReset :one
INSERT INTO password_resets (user_id, token_hash, expires_at)
SELECT u.id, @token_hash, @expires_at FROM users u WHERE u.id = @user_id
ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at
RETURNING user_id;

-- name: UsePasswordReset :one
DELETE FROM password_resets WHERE token_hash = @token_hash AND expires_at > now() RETURNING user_id;

-- name: SetPassword :one
UPDATE users SET password_hash = @password_hash WHERE id = @id RETURNING username;

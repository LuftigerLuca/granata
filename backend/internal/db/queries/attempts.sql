-- name: GetAttempts :one
SELECT attempts, expires_at FROM auth_attempts WHERE key = @key AND expires_at > @now::timestamptz;

-- Counts an attempt in one statement, so that parallel attempts cannot pass the limit
-- together. The time starts again with the last attempt that is allowed.
-- name: CountAttempt :one
INSERT INTO auth_attempts AS a (key, attempts, expires_at)
VALUES (@key, 1, @expires_at)
ON CONFLICT (key) DO UPDATE SET
    attempts = CASE WHEN a.expires_at <= @now::timestamptz THEN 1 ELSE a.attempts + 1 END,
    expires_at = CASE
        WHEN a.expires_at <= @now::timestamptz OR a.attempts + 1 = @max_attempts::integer THEN EXCLUDED.expires_at
        ELSE a.expires_at
    END
RETURNING a.attempts, a.expires_at;

-- name: ForgetAttempts :exec
DELETE FROM auth_attempts WHERE key = @key;

-- Skips rows that another request is using, so that cleaning up never waits.
-- name: DeleteExpiredAttempts :exec
DELETE FROM auth_attempts WHERE key IN (
    SELECT e.key FROM auth_attempts e WHERE e.expires_at <= @now::timestamptz FOR UPDATE SKIP LOCKED
);

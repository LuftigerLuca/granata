-- name: MakeAdmin :execrows
UPDATE users SET is_admin = true WHERE username = @username;

-- name: ListAccounts :many
SELECT u.id, u.username, u.is_admin, u.blocked_at, u.created_at,
    coalesce((
        SELECT c.username FROM invitations i JOIN users c ON c.id = i.created_by WHERE i.used_by = u.id LIMIT 1
    ), '')::text AS invited_by,
    (SELECT count(*) FROM lineups l WHERE l.owner_id = u.id) AS lineups,
    (SELECT count(*) FROM lineup_sets s WHERE s.owner_id = u.id) AS sets,
    (SELECT count(*) FROM strats s WHERE s.owner_id = u.id) AS strats
FROM users u
ORDER BY u.username;

-- The admins who can log in. Changes that take one of them away wait for each other here, so
-- they cannot remove the last two at the same time.
-- name: LockActiveAdmins :many
SELECT id FROM users WHERE is_admin AND blocked_at IS NULL ORDER BY id FOR UPDATE;

-- name: LockAccounts :many
SELECT id FROM users WHERE id = ANY(@ids::uuid[]) ORDER BY id FOR UPDATE;

-- name: RenameAccount :exec
UPDATE users SET username = @username WHERE id = @id;

-- name: SetAdmin :exec
UPDATE users SET is_admin = @is_admin WHERE id = @id;

-- name: BlockAccount :exec
UPDATE users SET blocked_at = coalesce(blocked_at, now()) WHERE id = @id;

-- name: UnblockAccount :exec
UPDATE users SET blocked_at = NULL WHERE id = @id;

-- The content goes with the account.
-- name: DeleteAccount :exec
DELETE FROM users WHERE id = @id;

-- The codes that nobody has used, also the expired ones.
-- name: RevokeInvitationsOfUser :exec
DELETE FROM invitations WHERE created_by = @user_id::uuid AND used_at IS NULL;

-- Keeps screenshots from being added or removed until the end of the transaction.
-- name: LockLineupsOfUser :exec
SELECT id FROM lineups WHERE owner_id = @owner_id ORDER BY id FOR UPDATE;

-- name: ListMediaPathsOfUser :many
SELECT m.storage_path FROM lineup_media m JOIN lineups l ON l.id = m.lineup_id WHERE l.owner_id = @owner_id;

-- name: ListStratsOfUser :many
SELECT id FROM strats WHERE owner_id = @owner_id;

-- A user can have only one copy of a lineup. When the recipient already has one, the
-- transferred copy becomes a lineup of its own.
-- name: TransferLineups :exec
UPDATE lineups l SET
    owner_id = @recipient,
    copied_from_id = CASE WHEN has.copy THEN NULL ELSE l.copied_from_id END,
    copied_from_owner = CASE WHEN has.copy THEN NULL ELSE l.copied_from_owner END
FROM (
    SELECT o.id, EXISTS (
        SELECT 1 FROM lineups mine WHERE mine.owner_id = @recipient AND mine.copied_from_id = o.copied_from_id
    ) AS copy
    FROM lineups o WHERE o.owner_id = @owner_id
) has
WHERE has.id = l.id;

-- The same rule as for lineups.
-- name: TransferSets :exec
UPDATE lineup_sets s SET
    owner_id = @recipient,
    copied_from_id = CASE WHEN has.copy THEN NULL ELSE s.copied_from_id END,
    copied_from_owner = CASE WHEN has.copy THEN NULL ELSE s.copied_from_owner END
FROM (
    SELECT o.id, EXISTS (
        SELECT 1 FROM lineup_sets mine WHERE mine.owner_id = @recipient AND mine.copied_from_id = o.copied_from_id
    ) AS copy
    FROM lineup_sets o WHERE o.owner_id = @owner_id
) has
WHERE has.id = s.id;

-- name: TransferStrats :exec
UPDATE strats SET owner_id = @recipient WHERE owner_id = @owner_id;

-- created_by is empty for a code from the command line and when the account is gone.
-- name: ListInvitations :many
SELECT i.id, i.used_at, i.expires_at, i.created_at, c.username AS created_by, r.username AS used_by
FROM invitations i
LEFT JOIN users c ON c.id = i.created_by
LEFT JOIN users r ON r.id = i.used_by
ORDER BY i.created_at DESC, i.id;

-- name: RevokeInvitation :execrows
DELETE FROM invitations WHERE id = @id AND used_at IS NULL AND expires_at > now();

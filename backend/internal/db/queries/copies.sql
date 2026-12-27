-- Lets a user make one copy at a time, so that two requests cannot copy the same thing
-- twice. It does not block anything else that refers to the user.
-- name: LockCopies :exec
SELECT id FROM users WHERE id = @id FOR NO KEY UPDATE;

-- name: CopyLineup :one
INSERT INTO lineups (
    owner_id, copied_from_id, copied_from_owner, map_id, throw_layer_id, target_layer_id, title, description,
    grenade_type, side, technique, strength,
    throw_x, throw_y, throw_z, target_x, target_y, target_z, pitch, yaw
)
SELECT @owner_id, l.id, u.username, l.map_id, l.throw_layer_id, l.target_layer_id, l.title, l.description,
    l.grenade_type, l.side, l.technique, l.strength,
    l.throw_x, l.throw_y, l.throw_z, l.target_x, l.target_y, l.target_z, l.pitch, l.yaw
FROM lineups l JOIN users u ON u.id = l.owner_id
WHERE l.id = @source_id
RETURNING id;

-- name: CopyLineupTags :exec
INSERT INTO lineup_tags (lineup_id, tag_id)
SELECT @copy_id, lt.tag_id FROM lineup_tags lt WHERE lt.lineup_id = @source_id;

-- The lock keeps the files of the media until the end of the transaction.
-- name: LockMediaToCopy :many
SELECT id, storage_path FROM lineup_media WHERE lineup_id = @lineup_id ORDER BY position FOR SHARE;

-- name: CopyMedia :exec
INSERT INTO lineup_media (lineup_id, kind, storage_path, caption, position)
SELECT @copy_id, m.kind, @storage_path, m.caption, m.position FROM lineup_media m WHERE m.id = @source_id;

-- name: CopySet :one
INSERT INTO lineup_sets (owner_id, copied_from_id, copied_from_owner, map_id, name, description)
SELECT @owner_id, s.id, u.username, s.map_id, s.name, s.description
FROM lineup_sets s JOIN users u ON u.id = s.owner_id
WHERE s.id = @source_id
RETURNING id;

-- A copy that is on another map than its original by now does not fit into a copy of the set.
-- It becomes a lineup of its own, so that the user can get a new copy.
-- name: DetachMovedCopies :exec
UPDATE lineups mine SET copied_from_id = NULL, copied_from_owner = NULL
FROM lineup_set_items i
WHERE i.set_id = @set_id AND mine.owner_id = @owner_id
  AND mine.copied_from_id = i.lineup_id AND mine.map_id <> i.map_id;

-- The lineups of a set in order, each with what the user already has of it: the original
-- as its owner, or else a copy. The lock keeps them from being deleted until the end of the transaction.
-- name: LockSetLineupsToCopy :many
SELECT l.id, mine.id AS library_id
FROM lineup_set_items i
JOIN lineups l ON l.id = i.lineup_id
LEFT JOIN lineups mine ON mine.owner_id = @owner_id AND (mine.id = l.id OR (
    mine.copied_from_id = l.id AND l.owner_id <> @owner_id
))
WHERE i.set_id = @set_id
ORDER BY i.position
FOR KEY SHARE OF l;

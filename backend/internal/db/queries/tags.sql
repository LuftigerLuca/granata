-- Also tags that no lineup has any more.
-- name: ListAllTags :many
SELECT t.id, t.name, (SELECT count(*) FROM lineup_tags lt WHERE lt.tag_id = t.id) AS lineups
FROM tags t ORDER BY t.name;

-- The tag and, if there is one, the other tag with the name. A lineup that is being saved with
-- one of them is waited for.
-- name: LockTags :many
SELECT id, name FROM tags WHERE id = @id OR name = @name ORDER BY id FOR UPDATE;

-- name: RenameTag :exec
UPDATE tags SET name = @name WHERE id = @id;

-- name: MoveTag :exec
INSERT INTO lineup_tags (lineup_id, tag_id)
SELECT lt.lineup_id, @target_id::uuid FROM lineup_tags lt WHERE lt.tag_id = @source_id
ON CONFLICT DO NOTHING;

-- name: DeleteTag :execrows
DELETE FROM tags WHERE id = @id;

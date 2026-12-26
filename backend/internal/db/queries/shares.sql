-- For anybody but the owner no row matches in the queries that take an owner_id.

-- name: GetLineupShare :one
SELECT share_token FROM lineups WHERE id = @id AND owner_id = @owner_id;

-- An existing token stays, so that links that are already out keep working.
-- name: ShareLineup :one
UPDATE lineups SET share_token = coalesce(share_token, @token::text)
WHERE id = @id AND owner_id = @owner_id
RETURNING share_token;

-- name: UnshareLineup :one
UPDATE lineups SET share_token = NULL WHERE id = @id AND owner_id = @owner_id
RETURNING id;

-- name: GetSetShare :one
SELECT share_token FROM lineup_sets WHERE id = @id AND owner_id = @owner_id;

-- name: ShareSet :one
UPDATE lineup_sets SET share_token = coalesce(share_token, @token::text)
WHERE id = @id AND owner_id = @owner_id
RETURNING share_token;

-- name: UnshareSet :one
UPDATE lineup_sets SET share_token = NULL WHERE id = @id AND owner_id = @owner_id
RETURNING id;

-- library_id is what the viewer has of it: their copy, or the original as its owner.
-- name: FindSharedLineup :one
SELECT l.id, l.owner_id, u.username AS owner_name, mine.id AS library_id
FROM lineups l
JOIN users u ON u.id = l.owner_id
LEFT JOIN lineups mine ON mine.owner_id = @viewer AND (mine.id = l.id OR mine.copied_from_id = l.id)
WHERE l.share_token = @token::text;

-- name: FindSharedSet :one
SELECT s.id, s.owner_id, u.username AS owner_name, mine.id AS library_id
FROM lineup_sets s
JOIN users u ON u.id = s.owner_id
LEFT JOIN lineup_sets mine ON mine.owner_id = @viewer AND (mine.id = s.id OR mine.copied_from_id = s.id)
WHERE s.share_token = @token::text;

-- The lineup that a screenshot belongs to, if it is in the shared set. A link does not
-- show what other members of a team added.
-- name: FindSharedSetMedia :one
SELECT m.lineup_id, s.owner_id
FROM lineup_sets s
JOIN lineup_set_items i ON i.set_id = s.id
JOIN lineups l ON l.id = i.lineup_id AND l.owner_id = s.owner_id
JOIN lineup_media m ON m.lineup_id = l.id
WHERE s.share_token = @token::text AND m.id = @media_id;

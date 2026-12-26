-- name: ListFavorites :many
SELECT lineup_id FROM lineup_favorites
WHERE user_id = @user_id AND lineup_id = ANY(@lineup_ids::uuid[]);

-- No row is stored for an unknown lineup. A no-op update makes RETURNING work for a favorite.
-- name: AddFavorite :one
INSERT INTO lineup_favorites (user_id, lineup_id)
SELECT @user_id::uuid, l.id FROM lineups l WHERE l.id = @lineup_id
ON CONFLICT (user_id, lineup_id) DO UPDATE SET user_id = EXCLUDED.user_id
RETURNING lineup_id;

-- name: RemoveFavorite :exec
DELETE FROM lineup_favorites WHERE user_id = @user_id AND lineup_id = @lineup_id;

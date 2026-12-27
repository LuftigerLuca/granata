-- What other users have added on active maps since the last visit of the user ended. The lineups of
-- one owner on one map are a single entry, which has the id and the title of the newest one.
-- total counts all entries, also the ones after the limit.
-- name: ListNews :many
SELECT added.kind::text AS kind, added.id, added.title, m.slug AS map_slug, u.username AS owner_name, added.created_at,
    added.lineups, count(*) OVER () AS total
FROM (
    SELECT 'lineup' AS kind,
        (array_agg(l.id ORDER BY l.created_at DESC, l.id))[1]::uuid AS id,
        (array_agg(l.title ORDER BY l.created_at DESC, l.id))[1]::text AS title,
        l.map_id, l.owner_id, max(l.created_at)::timestamptz AS created_at, count(*) AS lineups
    FROM lineups l
    WHERE l.created_at > (SELECT v.news_since FROM users v WHERE v.id = @user_id)
    GROUP BY l.owner_id, l.map_id
    UNION ALL
    SELECT 'set', s.id, s.name, s.map_id, s.owner_id, s.created_at, 1
    FROM lineup_sets s
    WHERE s.created_at > (SELECT v.news_since FROM users v WHERE v.id = @user_id)
    UNION ALL
    SELECT 'strat', s.id, s.name, s.map_id, s.owner_id, s.created_at, 1
    FROM strats s
    WHERE s.created_at > (SELECT v.news_since FROM users v WHERE v.id = @user_id)
) added
JOIN maps m ON m.id = added.map_id
JOIN users u ON u.id = added.owner_id
WHERE m.active AND added.owner_id <> @user_id
ORDER BY added.created_at DESC, added.id
LIMIT @max_rows;

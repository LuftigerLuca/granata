-- name: CreateStrat :one
INSERT INTO strats (owner_id, map_id, side, name, description, plan)
VALUES (@owner_id, @map_id, @side, @name, @description, @plan)
RETURNING id;

-- ListStrats has the same columns without the plan.
-- name: GetStrat :one
SELECT s.id, s.owner_id, s.side, s.name, s.description, s.version, s.copied_from_owner, s.created_at, s.updated_at,
    m.slug AS map_slug, u.username AS owner_name,
    jsonb_array_length(s.plan -> 'phases')::integer AS phase_count,
    s.plan
FROM strats s
JOIN maps m ON m.id = s.map_id
JOIN users u ON u.id = s.owner_id
WHERE s.id = @id AND m.active;

-- An empty filter matches everything.
-- name: ListStrats :many
SELECT s.id, s.owner_id, s.side, s.name, s.description, s.version, s.copied_from_owner, s.created_at, s.updated_at,
    m.slug AS map_slug, u.username AS owner_name,
    jsonb_array_length(s.plan -> 'phases')::integer AS phase_count
FROM strats s
JOIN maps m ON m.id = s.map_id
JOIN users u ON u.id = s.owner_id
WHERE m.active
  AND (@map::text = '' OR m.slug = @map::text)
  AND (@side::text = '' OR s.side::text = @side::text)
ORDER BY s.created_at DESC, s.id;

-- Makes changes of a strat wait for each other.
-- name: LockStrat :one
SELECT owner_id, map_id, version FROM strats WHERE id = @id FOR UPDATE;

-- name: UpdateStrat :exec
UPDATE strats SET name = @name, description = @description, plan = @plan, version = version + 1, updated_at = now()
WHERE id = @id;

-- name: DeleteStrat :exec
DELETE FROM strats WHERE id = @id;

-- The lock keeps the lineups from being deleted or moved to another map until the end of the
-- transaction.
-- name: LockLineupsForStrat :many
SELECT l.id, l.map_id, l.title, l.grenade_type, l.throw_x, l.throw_y, tl.slug AS throw_layer_slug,
    l.target_x, l.target_y, gl.slug AS target_layer_slug
FROM lineups l
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
WHERE l.id = ANY(@ids::uuid[])
ORDER BY l.id
FOR KEY SHARE OF l;

-- name: ListLineupsOfStrat :many
SELECT l.id, l.map_id, l.title, l.grenade_type, l.throw_x, l.throw_y, tl.slug AS throw_layer_slug,
    l.target_x, l.target_y, gl.slug AS target_layer_slug
FROM strat_lineups i
JOIN lineups l ON l.id = i.lineup_id
JOIN map_layers tl ON tl.id = l.throw_layer_id
JOIN map_layers gl ON gl.id = l.target_layer_id
WHERE i.strat_id = @strat_id;

-- name: ClearStratLineups :exec
DELETE FROM strat_lineups WHERE strat_id = @strat_id;

-- name: AddStratLineups :exec
INSERT INTO strat_lineups (strat_id, lineup_id, map_id)
SELECT @strat_id::uuid, unnest(@lineup_ids::uuid[]), @map_id::uuid;

-- name: CopyStrat :one
INSERT INTO strats (owner_id, copied_from_owner, map_id, side, name, description, plan)
SELECT @owner_id, u.username, s.map_id, s.side, s.name, s.description, s.plan
FROM strats s JOIN users u ON u.id = s.owner_id
WHERE s.id = @source_id
RETURNING id;

-- name: CopyStratLineups :exec
INSERT INTO strat_lineups (strat_id, lineup_id, map_id)
SELECT @copy_id, i.lineup_id, i.map_id FROM strat_lineups i WHERE i.strat_id = @source_id;

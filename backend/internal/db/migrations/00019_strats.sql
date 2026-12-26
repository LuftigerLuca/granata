-- +goose Up
-- A plan for a team on one side of a map. The plan itself (players, phases, paths, throws) is
-- one document, because it is always read and written as a whole; internal/stratplan has its
-- format and its rules. version goes up with every change, so that nobody overwrites a change
-- they have not seen.
CREATE TABLE strats (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id          uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    map_id            uuid        NOT NULL REFERENCES maps (id) ON DELETE RESTRICT,
    side              team_side   NOT NULL,
    name              text        NOT NULL,
    description       text        NOT NULL DEFAULT '',
    plan              jsonb       NOT NULL,
    version           integer     NOT NULL DEFAULT 1,
    copied_from_owner text,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT strats_id_map_id_key UNIQUE (id, map_id),
    CONSTRAINT strats_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT strats_name_length CHECK (char_length(name) <= 120),
    CONSTRAINT strats_description_length CHECK (char_length(description) <= 4000),
    CONSTRAINT strats_plan_has_phases CHECK (coalesce(jsonb_typeof(plan -> 'phases') = 'array', false))
);
CREATE INDEX strats_owner_id_idx ON strats (owner_id);
CREATE INDEX strats_map_id_idx ON strats (map_id);

-- The lineups that the plan of a strat names. As with sets, both foreign keys have the same map,
-- so a strat only has lineups of its map and their map cannot change. A throw in the plan whose
-- lineup is not here any more is a throw without a lineup.
CREATE TABLE strat_lineups (
    strat_id  uuid NOT NULL,
    lineup_id uuid NOT NULL,
    map_id    uuid NOT NULL,
    PRIMARY KEY (strat_id, lineup_id),
    CONSTRAINT strat_lineups_strat_fkey
        FOREIGN KEY (strat_id, map_id) REFERENCES strats (id, map_id) ON DELETE CASCADE,
    CONSTRAINT strat_lineups_lineup_fkey
        FOREIGN KEY (lineup_id, map_id) REFERENCES lineups (id, map_id) ON DELETE CASCADE
);
CREATE INDEX strat_lineups_lineup_id_idx ON strat_lineups (lineup_id);

-- +goose Down
DROP TABLE strat_lineups;
DROP TABLE strats;

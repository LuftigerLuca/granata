-- +goose Up
-- The rounds of a demo, from which a strat can be made. Like the throws they belong to the owner
-- of the demo alone and are gone with it. All times are ticks of the demo. players has the paths
-- of everybody in the round as one document (package demoround), because they are always read
-- and written as a whole; it names layers by their slug, like the plans of strats.
CREATE TABLE demo_rounds (
    demo_id          uuid             NOT NULL REFERENCES demo_imports (id) ON DELETE CASCADE,
    number           integer          NOT NULL,
    start_tick       integer          NOT NULL,
    freeze_end_tick  integer          NOT NULL,
    end_tick         integer          NOT NULL,
    planted_tick     integer,
    planted_x        double precision,
    planted_y        double precision,
    planted_z        double precision,
    planted_layer_id uuid             REFERENCES map_layers (id) ON DELETE CASCADE,
    players          jsonb            NOT NULL,
    PRIMARY KEY (demo_id, number),
    CONSTRAINT demo_rounds_plant_is_complete CHECK (
        num_nulls(planted_tick, planted_x, planted_y, planted_z, planted_layer_id) IN (0, 5)
    )
);

-- NULL for demos that were processed before Granata read rounds: their file is gone, so they have
-- to be uploaded again. Demos without a finished round have 0.
ALTER TABLE demo_imports ADD COLUMN rounds integer;

-- The id of the player in demo_rounds.players. Names are not unique in a demo.
ALTER TABLE demo_throws ADD COLUMN player_id integer;

-- +goose Down
ALTER TABLE demo_throws DROP COLUMN player_id;
ALTER TABLE demo_imports DROP COLUMN rounds;
DROP TABLE demo_rounds;

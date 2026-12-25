-- +goose Up
-- The demo is on a map that Granata does not have.
ALTER TYPE demo_problem ADD VALUE 'unknown_map';

ALTER TABLE demo_imports ADD COLUMN map_id uuid REFERENCES maps (id) ON DELETE CASCADE;
-- A demo can be done and still have a problem: the throws before the damage are kept.
ALTER TABLE demo_imports DROP CONSTRAINT demo_imports_problem_when_failed;
ALTER TABLE demo_imports ADD CONSTRAINT demo_imports_problem_at_the_end CHECK (
    CASE status WHEN 'failed' THEN problem IS NOT NULL WHEN 'done' THEN true ELSE problem IS NULL END
);

-- The grenade throws of a demo, the candidates for lineups. The columns are those of
-- lineups; path has the corner points of the flight as x, y, z, x, y, z and so on.
CREATE TABLE demo_throws (
    id              uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    demo_id         uuid             NOT NULL REFERENCES demo_imports (id) ON DELETE CASCADE,
    round           integer          NOT NULL,
    tick            integer          NOT NULL,
    player          text             NOT NULL,
    throw_layer_id  uuid             NOT NULL REFERENCES map_layers (id) ON DELETE CASCADE,
    target_layer_id uuid             NOT NULL REFERENCES map_layers (id) ON DELETE CASCADE,
    grenade_type    grenade_type     NOT NULL,
    side            team_side        NOT NULL,
    technique       throw_technique  NOT NULL,
    strength        throw_strength   NOT NULL,
    throw_x         double precision NOT NULL,
    throw_y         double precision NOT NULL,
    throw_z         double precision NOT NULL,
    target_x        double precision NOT NULL,
    target_y        double precision NOT NULL,
    target_z        double precision NOT NULL,
    pitch           double precision NOT NULL,
    yaw             double precision NOT NULL,
    path            double precision[] NOT NULL,
    CONSTRAINT demo_throws_path_is_points CHECK (cardinality(path) % 3 = 0)
);
CREATE INDEX demo_throws_demo_id_idx ON demo_throws (demo_id, tick);

-- +goose Down
DROP TABLE demo_throws;
ALTER TABLE demo_imports DROP CONSTRAINT demo_imports_problem_at_the_end;
UPDATE demo_imports SET problem = NULL WHERE status = 'done';
ALTER TABLE demo_imports ADD CONSTRAINT demo_imports_problem_when_failed CHECK ((status = 'failed') = (problem IS NOT NULL));
ALTER TABLE demo_imports DROP COLUMN map_id;
-- Postgres cannot remove a value from an enum, so unknown_map stays.

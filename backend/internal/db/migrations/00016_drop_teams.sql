-- +goose Up
-- Everybody with an account can read all sets and lineups, so there is nothing left to
-- share with a team. Sets keep the lineups that other members added.
DROP VIEW team_lineups;
ALTER TABLE lineup_sets DROP COLUMN team_id;
DROP TABLE team_members;
DROP TABLE teams;
DROP TYPE team_role;

-- +goose Down
-- The teams of before are gone. A set without one only has lineups of its owner.
CREATE TYPE team_role AS ENUM ('owner', 'editor', 'viewer');

CREATE TABLE teams (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text        NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT teams_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT teams_name_length CHECK (char_length(name) <= 120)
);

CREATE TABLE team_members (
    team_id   uuid        NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    user_id   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role      team_role   NOT NULL,
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (team_id, user_id)
);
CREATE INDEX team_members_user_id_idx ON team_members (user_id);
CREATE UNIQUE INDEX team_members_one_owner_key ON team_members (team_id) WHERE role = 'owner';

DELETE FROM lineup_set_items i USING lineup_sets s, lineups l
WHERE s.id = i.set_id AND l.id = i.lineup_id AND l.owner_id <> s.owner_id;
ALTER TABLE lineup_sets
    ADD COLUMN team_id uuid,
    ADD CONSTRAINT lineup_sets_team_member_fkey FOREIGN KEY (team_id, owner_id)
        REFERENCES team_members (team_id, user_id) ON DELETE SET NULL (team_id);
CREATE INDEX lineup_sets_team_id_idx ON lineup_sets (team_id);

CREATE VIEW team_lineups AS
SELECT DISTINCT m.user_id, i.lineup_id
FROM team_members m
JOIN lineup_sets s ON s.team_id = m.team_id
JOIN lineup_set_items i ON i.set_id = s.id;

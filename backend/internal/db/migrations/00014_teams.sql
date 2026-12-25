-- +goose Up
-- What a member of a team may do: the owner manages the team, editors change its content
-- and viewers read it.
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

-- +goose Down
DROP TABLE team_members;
DROP TABLE teams;
DROP TYPE team_role;

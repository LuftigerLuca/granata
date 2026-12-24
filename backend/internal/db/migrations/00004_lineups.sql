-- +goose Up
CREATE TYPE grenade_type AS ENUM ('smoke', 'flash', 'molotov', 'he');
CREATE TYPE team_side AS ENUM ('t', 'ct');
-- How the player moves while throwing.
CREATE TYPE throw_technique AS ENUM ('standing', 'walk', 'run', 'jump', 'run_jump', 'crouch');
-- Which mouse buttons throw it: left click (full), right click (short), both (medium).
CREATE TYPE throw_strength AS ENUM ('left_click', 'right_click', 'both_clicks');
CREATE TYPE media_kind AS ENUM ('image', 'video');

-- Lets a lineup tie a layer to its own map with a composite foreign key.
ALTER TABLE map_layers ADD CONSTRAINT map_layers_map_id_id_key UNIQUE (map_id, id);

-- Positions are game coordinates. The throw position and the target can be on
-- different layers of the map (Nuke: a throw from the upper level to the lower).
-- pitch and yaw are the view angles in degrees.
CREATE TABLE lineups (
    id              uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id        uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    map_id          uuid             NOT NULL REFERENCES maps (id) ON DELETE RESTRICT,
    throw_layer_id  uuid             NOT NULL,
    target_layer_id uuid             NOT NULL,
    title           text             NOT NULL,
    description     text             NOT NULL DEFAULT '',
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
    created_at      timestamptz      NOT NULL DEFAULT now(),
    updated_at      timestamptz      NOT NULL DEFAULT now(),
    CONSTRAINT lineups_throw_layer_fkey
        FOREIGN KEY (map_id, throw_layer_id) REFERENCES map_layers (map_id, id),
    CONSTRAINT lineups_target_layer_fkey
        FOREIGN KEY (map_id, target_layer_id) REFERENCES map_layers (map_id, id),
    CONSTRAINT lineups_title_not_blank CHECK (btrim(title) <> ''),
    CONSTRAINT lineups_title_length CHECK (char_length(title) <= 120),
    CONSTRAINT lineups_description_length CHECK (char_length(description) <= 4000),
    -- BETWEEN is false for NaN and infinity, which double precision would accept.
    CONSTRAINT lineups_coordinates_sane CHECK (
        throw_x  BETWEEN -100000 AND 100000 AND throw_y  BETWEEN -100000 AND 100000 AND throw_z  BETWEEN -100000 AND 100000 AND
        target_x BETWEEN -100000 AND 100000 AND target_y BETWEEN -100000 AND 100000 AND target_z BETWEEN -100000 AND 100000
    ),
    CONSTRAINT lineups_pitch_range CHECK (pitch BETWEEN -90 AND 90),
    CONSTRAINT lineups_yaw_range CHECK (yaw BETWEEN -180 AND 180)
);

CREATE INDEX lineups_owner_map_idx ON lineups (owner_id, map_id);
CREATE INDEX lineups_map_id_idx ON lineups (map_id);

-- Tags are one shared vocabulary, so the same tag on two lineups is one row.
CREATE TABLE tags (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE,
    CONSTRAINT tags_name_format CHECK (name ~ '^[a-z0-9]([a-z0-9 _-]{0,30}[a-z0-9])?$')
);

CREATE TABLE lineup_tags (
    lineup_id uuid NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    tag_id    uuid NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (lineup_id, tag_id)
);

CREATE INDEX lineup_tags_tag_id_idx ON lineup_tags (tag_id);

-- storage_path is the key of the file in the media storage.
CREATE TABLE lineup_media (
    id           uuid       PRIMARY KEY DEFAULT gen_random_uuid(),
    lineup_id    uuid       NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    kind         media_kind NOT NULL,
    storage_path text       NOT NULL,
    caption      text       NOT NULL DEFAULT '',
    position     integer    NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT lineup_media_lineup_position_key UNIQUE (lineup_id, position),
    CONSTRAINT lineup_media_position_positive CHECK (position >= 1),
    CONSTRAINT lineup_media_path_not_empty CHECK (char_length(storage_path) > 0),
    CONSTRAINT lineup_media_caption_length CHECK (char_length(caption) <= 200)
);

-- +goose Down
DROP TABLE lineup_media;
DROP TABLE lineup_tags;
DROP TABLE tags;
DROP TABLE lineups;
ALTER TABLE map_layers DROP CONSTRAINT map_layers_map_id_id_key;
DROP TYPE media_kind;
DROP TYPE throw_strength;
DROP TYPE throw_technique;
DROP TYPE team_side;
DROP TYPE grenade_type;

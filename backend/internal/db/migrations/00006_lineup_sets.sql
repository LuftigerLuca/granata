-- +goose Up
-- A named collection of lineups, e.g. "Mirage A execute".
CREATE TABLE lineup_sets (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        text        NOT NULL,
    description text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT lineup_sets_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT lineup_sets_name_length CHECK (char_length(name) <= 120),
    CONSTRAINT lineup_sets_description_length CHECK (char_length(description) <= 4000)
);

CREATE INDEX lineup_sets_owner_id_idx ON lineup_sets (owner_id);

CREATE TABLE lineup_set_items (
    set_id    uuid    NOT NULL REFERENCES lineup_sets (id) ON DELETE CASCADE,
    lineup_id uuid    NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    position  integer NOT NULL,
    PRIMARY KEY (set_id, lineup_id),
    -- Deferrable, so that one statement can swap positions.
    CONSTRAINT lineup_set_items_set_position_key UNIQUE (set_id, position) DEFERRABLE INITIALLY IMMEDIATE,
    CONSTRAINT lineup_set_items_position_positive CHECK (position >= 1)
);

CREATE INDEX lineup_set_items_lineup_id_idx ON lineup_set_items (lineup_id);

-- +goose Down
DROP TABLE lineup_set_items;
DROP TABLE lineup_sets;

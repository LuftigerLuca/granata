-- +goose Up
CREATE TYPE learning_status AS ENUM ('new', 'learning', 'known');

-- How far a user is with a lineup. Without a row the lineup is new and no favorite.
CREATE TABLE lineup_progress (
    user_id    uuid            NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lineup_id  uuid            NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    status     learning_status NOT NULL DEFAULT 'new',
    favorite   boolean         NOT NULL DEFAULT false,
    updated_at timestamptz     NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lineup_id)
);

CREATE INDEX lineup_progress_lineup_id_idx ON lineup_progress (lineup_id);

-- +goose Down
DROP TABLE lineup_progress;
DROP TYPE learning_status;

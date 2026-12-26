-- +goose Up
-- The app no longer asks what a user knows. Of the learning progress only the favorites stay.
CREATE TABLE lineup_favorites (
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lineup_id  uuid        NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lineup_id)
);
CREATE INDEX lineup_favorites_lineup_id_idx ON lineup_favorites (lineup_id);

INSERT INTO lineup_favorites (user_id, lineup_id, created_at)
SELECT user_id, lineup_id, updated_at FROM lineup_progress WHERE favorite;

DROP TABLE lineup_progress;
DROP TYPE learning_status;

-- +goose Down
-- The learning status and the schedule are lost: every lineup is new again.
CREATE TYPE learning_status AS ENUM ('new', 'learning', 'known');
CREATE TABLE lineup_progress (
    user_id       uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    lineup_id     uuid             NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    status        learning_status  NOT NULL DEFAULT 'new',
    favorite      boolean          NOT NULL DEFAULT false,
    updated_at    timestamptz      NOT NULL DEFAULT now(),
    repetitions   integer          NOT NULL DEFAULT 0,
    interval_days integer          NOT NULL DEFAULT 0,
    ease          double precision NOT NULL DEFAULT 2.5,
    due_on        date,
    PRIMARY KEY (user_id, lineup_id),
    CONSTRAINT lineup_progress_schedule_sane CHECK (repetitions >= 0 AND interval_days >= 0 AND ease BETWEEN 1.3 AND 100)
);
CREATE INDEX lineup_progress_lineup_id_idx ON lineup_progress (lineup_id);
CREATE INDEX lineup_progress_due_idx ON lineup_progress (user_id, due_on);

INSERT INTO lineup_progress (user_id, lineup_id, favorite, updated_at)
SELECT user_id, lineup_id, true, created_at FROM lineup_favorites;

DROP TABLE lineup_favorites;

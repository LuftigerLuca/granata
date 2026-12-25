-- +goose Up
-- The state of the spaced repetition (package srs). due_on is NULL before the first review.
ALTER TABLE lineup_progress
    ADD COLUMN repetitions integer NOT NULL DEFAULT 0,
    ADD COLUMN interval_days integer NOT NULL DEFAULT 0,
    ADD COLUMN ease double precision NOT NULL DEFAULT 2.5,
    ADD COLUMN due_on date,
    ADD CONSTRAINT lineup_progress_schedule_sane CHECK (repetitions >= 0 AND interval_days >= 0 AND ease BETWEEN 1.3 AND 100);

CREATE INDEX lineup_progress_due_idx ON lineup_progress (user_id, due_on);

-- +goose Down
ALTER TABLE lineup_progress
    DROP COLUMN repetitions,
    DROP COLUMN interval_days,
    DROP COLUMN ease,
    DROP COLUMN due_on;

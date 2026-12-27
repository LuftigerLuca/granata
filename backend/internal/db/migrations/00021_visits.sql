-- +goose Up
-- Decides what is new for a user on the start page. last_active_at is when the current visit was
-- last active. news_since is about when the visit before it ended; what others have added after that is
-- new. Both start with the registration, or with this migration for the users that are already
-- here, so that the whole library is not new on the first visit. Nobody but the user gets to see
-- what follows from them, not even an admin.
ALTER TABLE users
    ADD COLUMN last_active_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN news_since timestamptz NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE users DROP COLUMN last_active_at, DROP COLUMN news_since;

-- +goose Up
-- Admins manage accounts, invitations, maps and tags and can change the content of everybody.
-- A blocked user keeps the content but cannot log in; NULL means not blocked.
ALTER TABLE users
    ADD COLUMN is_admin boolean NOT NULL DEFAULT false,
    ADD COLUMN blocked_at timestamptz;

-- The link with which a user sets a new password. Like an invitation code, the token is only
-- stored as a hash. A user has at most one, so a new link replaces the old one.
CREATE TABLE password_resets (
    user_id    uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    token_hash text        NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL
);

-- Finds out who invited a user.
CREATE INDEX invitations_used_by_idx ON invitations (used_by);

-- +goose Down
DROP INDEX invitations_used_by_idx;
DROP TABLE password_resets;
ALTER TABLE users DROP COLUMN is_admin, DROP COLUMN blocked_at;

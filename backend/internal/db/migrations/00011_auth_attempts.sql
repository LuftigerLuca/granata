-- +goose Up
-- Failed logins and registrations (package auth). The key is a hash, so that no client
-- address and nothing typed into the username field is stored.
CREATE TABLE auth_attempts (
    key text PRIMARY KEY,
    attempts integer NOT NULL CHECK (attempts >= 0),
    expires_at timestamptz NOT NULL
);
CREATE INDEX auth_attempts_expires_at_idx ON auth_attempts (expires_at);

-- +goose Down
DROP TABLE auth_attempts;

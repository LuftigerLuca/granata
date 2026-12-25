-- +goose Up
-- The secret part of the share link. NULL means private; revoking the link clears it.
ALTER TABLE lineups
    ADD COLUMN share_token text,
    ADD CONSTRAINT lineups_share_token_key UNIQUE (share_token),
    ADD CONSTRAINT lineups_share_token_length CHECK (char_length(share_token) >= 26);
ALTER TABLE lineup_sets
    ADD COLUMN share_token text,
    ADD CONSTRAINT lineup_sets_share_token_key UNIQUE (share_token),
    ADD CONSTRAINT lineup_sets_share_token_length CHECK (char_length(share_token) >= 26);

-- +goose Down
ALTER TABLE lineup_sets DROP COLUMN share_token;
ALTER TABLE lineups DROP COLUMN share_token;

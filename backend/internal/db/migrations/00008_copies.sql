-- +goose Up
-- Where a copy of shared content comes from. copied_from_id is no foreign key and the
-- owner is stored by name, because a copy outlives its source.
ALTER TABLE lineups
    ADD COLUMN copied_from_id uuid,
    ADD COLUMN copied_from_owner text,
    ADD CONSTRAINT lineups_one_copy_key UNIQUE (owner_id, copied_from_id),
    ADD CONSTRAINT lineups_copied_from_complete CHECK ((copied_from_id IS NULL) = (copied_from_owner IS NULL));
ALTER TABLE lineup_sets
    ADD COLUMN copied_from_id uuid,
    ADD COLUMN copied_from_owner text,
    ADD CONSTRAINT lineup_sets_one_copy_key UNIQUE (owner_id, copied_from_id),
    ADD CONSTRAINT lineup_sets_copied_from_complete CHECK ((copied_from_id IS NULL) = (copied_from_owner IS NULL));

-- +goose Down
ALTER TABLE lineup_sets DROP COLUMN copied_from_id, DROP COLUMN copied_from_owner;
ALTER TABLE lineups DROP COLUMN copied_from_id, DROP COLUMN copied_from_owner;

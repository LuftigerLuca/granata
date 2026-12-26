-- +goose Up
-- The team that a set is shared with. Its owner has to be a member: when the owner leaves
-- or the team is deleted, the set is private again.
ALTER TABLE lineup_sets
    ADD COLUMN team_id uuid,
    ADD CONSTRAINT lineup_sets_team_member_fkey FOREIGN KEY (team_id, owner_id)
        REFERENCES team_members (team_id, user_id) ON DELETE SET NULL (team_id);
CREATE INDEX lineup_sets_team_id_idx ON lineup_sets (team_id);

-- Who can read which lineup because it is in a set of one of their teams.
CREATE VIEW team_lineups AS
SELECT DISTINCT m.user_id, i.lineup_id
FROM team_members m
JOIN lineup_sets s ON s.team_id = m.team_id
JOIN lineup_set_items i ON i.set_id = s.id;

-- +goose Down
DROP VIEW team_lineups;
DELETE FROM lineup_set_items i USING lineup_sets s, lineups l
WHERE s.id = i.set_id AND l.id = i.lineup_id AND l.owner_id <> s.owner_id;
ALTER TABLE lineup_sets DROP COLUMN team_id;

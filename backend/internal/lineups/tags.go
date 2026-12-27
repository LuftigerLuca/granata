package lineups

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// ErrTagExists means that there is another tag with the name.
var ErrTagExists = errors.New("there is already a tag with this name")

// TagUsage is a tag and the number of lineups that have it, also on inactive maps.
type TagUsage struct {
	ID      uuid.UUID
	Name    string
	Lineups int
}

// AllTags returns all tags by name, also those that no lineup has any more.
func (s *Service) AllTags(ctx context.Context) ([]TagUsage, error) {
	rows, err := s.q.ListAllTags(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all tags: %w", err)
	}
	tags := make([]TagUsage, len(rows))
	for i, row := range rows {
		tags[i] = TagUsage{ID: row.ID, Name: row.Name, Lineups: int(row.Lineups)}
	}
	return tags, nil
}

// RenameTag renames a tag on all lineups. When another tag has the name, the lineups get that
// one and the renamed tag is gone, but only with merge; without it, this is ErrTagExists.
func (s *Service) RenameTag(ctx context.Context, id uuid.UUID, name string, merge bool) error {
	names, err := normalizeTags([]string{name})
	if err != nil {
		return err
	}
	name = names[0]
	_, err = inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		rows, err := q.LockTags(ctx, dbgen.LockTagsParams{ID: id, Name: name})
		if err != nil {
			return struct{}{}, fmt.Errorf("lock tags: %w", err)
		}
		found, other := false, uuid.NullUUID{}
		for _, row := range rows {
			if row.ID == id {
				found = true
			} else {
				other = uuid.NullUUID{UUID: row.ID, Valid: true}
			}
		}
		switch {
		case !found:
			return struct{}{}, ErrNotFound
		case !other.Valid:
			if err := q.RenameTag(ctx, dbgen.RenameTagParams{ID: id, Name: name}); err != nil {
				return struct{}{}, fmt.Errorf("rename tag: %w", err)
			}
			return struct{}{}, nil
		case !merge:
			return struct{}{}, ErrTagExists
		}
		if err := q.MoveTag(ctx, dbgen.MoveTagParams{SourceID: id, TargetID: other.UUID}); err != nil {
			return struct{}{}, fmt.Errorf("move tag: %w", err)
		}
		if _, err := q.DeleteTag(ctx, id); err != nil {
			return struct{}{}, fmt.Errorf("delete merged tag: %w", err)
		}
		return struct{}{}, nil
	})
	return err
}

// DeleteTag takes a tag away from all lineups.
func (s *Service) DeleteTag(ctx context.Context, id uuid.UUID) error {
	deleted, err := s.q.DeleteTag(ctx, id)
	if err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	return nil
}

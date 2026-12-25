package lineups

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// MaxSetLineups is the number of lineups a set can have.
const MaxSetLineups = 100

// ErrSetFull means the set already has MaxSetLineups lineups.
var ErrSetFull = fmt.Errorf("a set can have at most %d lineups", MaxSetLineups)

// SetInput is what a caller provides to create or change a set.
type SetInput struct {
	Name        string
	Description string
}

// Set is a named collection of the owner's lineups.
type Set struct {
	ID uuid.UUID
	SetInput
	LineupCount int
	// CopiedFrom is the name of the user whose shared set this is a copy of, or empty.
	CopiedFrom string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// CreateSet stores a new, empty set of the owner.
func (s *Service) CreateSet(ctx context.Context, owner uuid.UUID, in SetInput) (Set, error) {
	in, err := in.normalized()
	if err != nil {
		return Set{}, err
	}
	row, err := s.q.CreateSet(ctx, dbgen.CreateSetParams{OwnerID: owner, Name: in.Name, Description: in.Description})
	if err != nil {
		return Set{}, fmt.Errorf("create set: %w", err)
	}
	return toSet(dbgen.GetSetRow(row)), nil
}

// UpdateSet changes the name and the description of a set of the owner.
func (s *Service) UpdateSet(ctx context.Context, owner, id uuid.UUID, in SetInput) (Set, error) {
	in, err := in.normalized()
	if err != nil {
		return Set{}, err
	}
	row, err := s.q.UpdateSet(ctx, dbgen.UpdateSetParams{ID: id, OwnerID: owner, Name: in.Name, Description: in.Description})
	if err != nil {
		return Set{}, notFoundOr("update set", err)
	}
	return toSet(dbgen.GetSetRow(row)), nil
}

// DeleteSet removes a set of the owner. Its lineups stay.
func (s *Service) DeleteSet(ctx context.Context, owner, id uuid.UUID) error {
	if _, err := s.q.DeleteSet(ctx, dbgen.DeleteSetParams{ID: id, OwnerID: owner}); err != nil {
		return notFoundOr("delete set", err)
	}
	return nil
}

// ListSets returns the sets of the owner, the newest first.
func (s *Service) ListSets(ctx context.Context, owner uuid.UUID) ([]Set, error) {
	rows, err := s.q.ListSets(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	sets := make([]Set, len(rows))
	for i, row := range rows {
		sets[i] = toSet(dbgen.GetSetRow(row))
	}
	return sets, nil
}

// GetSet returns a set of the owner and its lineups in their order.
func (s *Service) GetSet(ctx context.Context, owner, id uuid.UUID) (Set, []Lineup, error) {
	row, err := s.q.GetSet(ctx, dbgen.GetSetParams{ID: id, OwnerID: owner})
	if err != nil {
		return Set{}, nil, notFoundOr("get set", err)
	}
	items, err := s.q.ListLineupsOfSet(ctx, id)
	if err != nil {
		return Set{}, nil, fmt.Errorf("list lineups of the set: %w", err)
	}
	rows := make([]dbgen.ListLineupsRow, len(items))
	for i, item := range items {
		rows[i] = dbgen.ListLineupsRow(item)
	}
	lineups, err := s.complete(ctx, owner, rows)
	if err != nil {
		return Set{}, nil, err
	}
	return toSet(row), lineups, nil
}

// AddToSet puts a lineup of the owner at the end of a set. A lineup that is already
// in the set stays where it is.
func (s *Service) AddToSet(ctx context.Context, owner, set, lineup uuid.UUID) error {
	return s.changeSet(ctx, owner, set, func(q *dbgen.Queries, current []uuid.UUID) error {
		if slices.Contains(current, lineup) {
			return nil
		}
		if len(current) >= MaxSetLineups {
			return ErrSetFull
		}
		if _, err := q.AddSetLineup(ctx, dbgen.AddSetLineupParams{SetID: set, LineupID: lineup, OwnerID: owner}); err != nil {
			return notFoundOr("add lineup to set", err)
		}
		return nil
	})
}

// RemoveFromSet takes a lineup out of a set of the owner. The lineup itself stays.
func (s *Service) RemoveFromSet(ctx context.Context, owner, set, lineup uuid.UUID) error {
	if _, err := s.q.RemoveSetLineup(ctx, dbgen.RemoveSetLineupParams{SetID: set, LineupID: lineup, OwnerID: owner}); err != nil {
		return notFoundOr("remove lineup from set", err)
	}
	return nil
}

// SortSet brings the lineups of a set into the given order, which has to name each
// of them once.
func (s *Service) SortSet(ctx context.Context, owner, set uuid.UUID, order []uuid.UUID) error {
	return s.changeSet(ctx, owner, set, func(q *dbgen.Queries, current []uuid.UUID) error {
		if !sameIDs(order, current) {
			return invalid("the order must name every lineup of the set once")
		}
		if err := q.SortSetLineups(ctx, dbgen.SortSetLineupsParams{SetID: set, LineupIds: order}); err != nil {
			return fmt.Errorf("sort set: %w", err)
		}
		return nil
	})
}

// changeSet runs change with the ids of the lineups in the set, while nobody else
// can add or sort lineups.
func (s *Service) changeSet(ctx context.Context, owner, set uuid.UUID, change func(q *dbgen.Queries, current []uuid.UUID) error) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if _, err := q.LockSet(ctx, dbgen.LockSetParams{ID: set, OwnerID: owner}); err != nil {
			return struct{}{}, notFoundOr("lock set", err)
		}
		current, err := q.ListSetLineupIDs(ctx, set)
		if err != nil {
			return struct{}{}, fmt.Errorf("list lineups of the set: %w", err)
		}
		return struct{}{}, change(q, current)
	})
	return err
}

// sameIDs reports whether a and b have the same ids in any order.
func sameIDs(a, b []uuid.UUID) bool {
	sorted := func(ids []uuid.UUID) []uuid.UUID {
		return slices.SortedFunc(slices.Values(ids), func(x, y uuid.UUID) int { return slices.Compare(x[:], y[:]) })
	}
	return slices.Equal(sorted(a), sorted(b))
}

// notFoundOr turns a missing row into ErrNotFound and wraps every other error.
func notFoundOr(action string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func toSet(row dbgen.GetSetRow) Set {
	return Set{
		ID:          row.ID,
		SetInput:    SetInput{Name: row.Name, Description: row.Description},
		LineupCount: int(row.LineupCount),
		CopiedFrom:  row.CopiedFromOwner.String,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
}

// normalized checks the input against the rules and returns it with the name trimmed.
func (in SetInput) normalized() (SetInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return in, invalid("the name must not be empty")
	case utf8.RuneCountInString(in.Name) > maxTitleLength:
		return in, invalid("the name must have at most %d characters", maxTitleLength)
	case utf8.RuneCountInString(in.Description) > maxDescriptionLength:
		return in, invalid("the description must have at most %d characters", maxDescriptionLength)
	case !isText(in.Name) || !isText(in.Description):
		return in, invalid("the name and the description must be valid text")
	}
	return in, nil
}

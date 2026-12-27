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
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// MaxSetLineups is the number of lineups a set can have.
const MaxSetLineups = 100

var (
	// ErrSetFull means the set already has MaxSetLineups lineups.
	ErrSetFull = fmt.Errorf("a set can have at most %d lineups", MaxSetLineups)
	// ErrOtherMap means that the lineup is not on the map of the set.
	ErrOtherMap = errors.New("the lineup is on another map than the set")
	// ErrInSet means that the map of a lineup cannot change, because it has to match its sets.
	ErrInSet = errors.New("the map of a lineup cannot change while it is in a set")
	// ErrInStrat means the same for the strats that a lineup is in.
	ErrInStrat = errors.New("the map of a lineup cannot change while it is in a strat")
)

// The foreign keys that keep the lineups of a set or a strat on its map.
const (
	setItemSetKey    = "lineup_set_items_set_fkey"
	setItemLineupKey = "lineup_set_items_lineup_fkey"
	stratLineupKey   = "strat_lineups_lineup_fkey"
)

// SetInput is what can change in a set.
type SetInput struct {
	Name        string
	Description string
}

// ErrForbidden means that the set belongs to somebody else, so the user cannot change it.
var ErrForbidden = errors.New("you are not allowed to change this set")

// Set is a named collection of lineups of one map, which can belong to other users than the set.
type Set struct {
	ID uuid.UUID
	// Map is the slug of the map that all of the lineups are on. It never changes.
	Map string
	SetInput
	LineupCount int
	// Owner is the name of the owner, empty when it is the one who reads the set.
	Owner string
	// Editable says whether the reader can change the set and its lineups.
	Editable bool
	// CopiedFrom is the name of the user whose shared set this is a copy of, or empty.
	CopiedFrom string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// CreateSet stores a new, empty set of the owner for the map with the slug.
func (s *Service) CreateSet(ctx context.Context, owner uuid.UUID, mapSlug string, in SetInput) (Set, error) {
	in, err := in.normalized()
	if err != nil {
		return Set{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Set, error) {
		m, err := findMap(ctx, q, mapSlug)
		if err != nil {
			return Set{}, err
		}
		id, err := q.CreateSet(ctx, dbgen.CreateSetParams{OwnerID: owner, MapID: m.ID, Name: in.Name, Description: in.Description})
		if err != nil {
			return Set{}, fmt.Errorf("create set: %w", err)
		}
		return getSet(ctx, q, access.User{ID: owner}, id)
	})
}

// UpdateSet changes the name and the description of a set that the user can change.
func (s *Service) UpdateSet(ctx context.Context, user access.User, id uuid.UUID, in SetInput) (Set, error) {
	in, err := in.normalized()
	if err != nil {
		return Set{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Set, error) {
		if err := lockSet(ctx, q, user, id); err != nil {
			return Set{}, err
		}
		if err := q.UpdateSet(ctx, dbgen.UpdateSetParams{ID: id, Name: in.Name, Description: in.Description}); err != nil {
			return Set{}, fmt.Errorf("update set: %w", err)
		}
		return getSet(ctx, q, user, id)
	})
}

// DeleteSet removes a set that the user can change. Its lineups stay.
func (s *Service) DeleteSet(ctx context.Context, user access.User, id uuid.UUID) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if err := lockSet(ctx, q, user, id); err != nil {
			return struct{}{}, err
		}
		if err := q.DeleteSet(ctx, id); err != nil {
			return struct{}{}, fmt.Errorf("delete set: %w", err)
		}
		return struct{}{}, nil
	})
	return err
}

// ListSets returns the sets of all users as the viewer sees them, the newest first.
func (s *Service) ListSets(ctx context.Context, viewer access.User) ([]Set, error) {
	rows, err := s.q.ListSets(ctx)
	if err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	sets := make([]Set, len(rows))
	for i, row := range rows {
		sets[i] = toSet(viewer, dbgen.GetSetRow(row))
	}
	return sets, nil
}

// GetSet returns a set and its lineups in order as the viewer sees them.
func (s *Service) GetSet(ctx context.Context, viewer access.User, id uuid.UUID) (Set, []Lineup, error) {
	set, err := getSet(ctx, s.q, viewer, id)
	if err != nil {
		return Set{}, nil, err
	}
	items, err := s.q.ListLineupsOfSet(ctx, id)
	if err != nil {
		return Set{}, nil, fmt.Errorf("list lineups of the set: %w", err)
	}
	rows := make([]dbgen.ListLineupsRow, len(items))
	for i, item := range items {
		rows[i] = dbgen.ListLineupsRow(item)
	}
	lineups, err := s.complete(ctx, viewer, rows)
	if err != nil {
		return Set{}, nil, err
	}
	return set, lineups, nil
}

func getSet(ctx context.Context, q *dbgen.Queries, viewer access.User, id uuid.UUID) (Set, error) {
	row, err := q.GetSet(ctx, id)
	if err != nil {
		return Set{}, notFoundOr("get set", err)
	}
	return toSet(viewer, row), nil
}

// AddToSet puts any lineup of the map of the set at the end of a set that the user can change. A lineup
// that is already in the set stays where it is.
func (s *Service) AddToSet(ctx context.Context, user access.User, set, lineup uuid.UUID) error {
	return s.changeSet(ctx, user, set, func(q *dbgen.Queries, current []uuid.UUID) error {
		if slices.Contains(current, lineup) {
			return nil
		}
		if len(current) >= MaxSetLineups {
			return ErrSetFull
		}
		_, err := q.AddSetLineup(ctx, dbgen.AddSetLineupParams{SetID: set, LineupID: lineup})
		if violates(err, setItemSetKey) {
			return ErrOtherMap
		}
		if err != nil {
			return notFoundOr("add lineup to set", err)
		}
		return nil
	})
}

// RemoveFromSet takes a lineup out of a set that the user can change. The lineup itself stays.
func (s *Service) RemoveFromSet(ctx context.Context, user access.User, set, lineup uuid.UUID) error {
	return s.changeSet(ctx, user, set, func(q *dbgen.Queries, _ []uuid.UUID) error {
		removed, err := q.RemoveSetLineup(ctx, dbgen.RemoveSetLineupParams{SetID: set, LineupID: lineup})
		if err != nil {
			return fmt.Errorf("remove lineup from set: %w", err)
		}
		if removed == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// SortSet brings the lineups of a set into the given order, which has to name each
// of them once.
func (s *Service) SortSet(ctx context.Context, user access.User, set uuid.UUID, order []uuid.UUID) error {
	return s.changeSet(ctx, user, set, func(q *dbgen.Queries, current []uuid.UUID) error {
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
func (s *Service) changeSet(ctx context.Context, user access.User, set uuid.UUID, change func(q *dbgen.Queries, current []uuid.UUID) error) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if err := lockSet(ctx, q, user, set); err != nil {
			return struct{}{}, err
		}
		current, err := q.ListSetLineupIDs(ctx, set)
		if err != nil {
			return struct{}{}, fmt.Errorf("list lineups of the set: %w", err)
		}
		return struct{}{}, change(q, current)
	})
	return err
}

// lockSet makes sure that the user can change the set and that nobody else changes it until the
// end of the transaction.
func lockSet(ctx context.Context, q *dbgen.Queries, user access.User, set uuid.UUID) error {
	owner, err := q.LockSet(ctx, set)
	if err != nil {
		return notFoundOr("lock set", err)
	}
	if !user.CanChange(owner) {
		return ErrForbidden
	}
	return nil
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

// violates reports whether err says that a change breaks the constraint.
func violates(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.ConstraintName == constraint
}

func toSet(viewer access.User, row dbgen.GetSetRow) Set {
	set := Set{
		ID:          row.ID,
		Map:         row.MapSlug,
		SetInput:    SetInput{Name: row.Name, Description: row.Description},
		LineupCount: int(row.LineupCount),
		Editable:    viewer.CanChange(row.OwnerID),
		CopiedFrom:  row.CopiedFromOwner.String,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
	if row.OwnerID != viewer.ID {
		set.Owner = row.OwnerName
	}
	return set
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

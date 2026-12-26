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

// ErrForbidden means that the user can see the set, but not change it like this.
var ErrForbidden = errors.New("you are not allowed to change this set")

// SetTeam is the team that a set is shared with.
type SetTeam struct {
	ID   uuid.UUID
	Name string
}

// Set is a named collection of lineups. They belong to its owner or, in a set of a team,
// to any of the members.
type Set struct {
	ID uuid.UUID
	SetInput
	LineupCount int
	// Owner is the name of the owner, empty when it is the one who reads the set.
	Owner string
	// Team is empty for a private set.
	Team SetTeam
	// Editable says whether the reader can change the set and its lineups.
	Editable bool
	// CopiedFrom is the name of the user whose shared set this is a copy of, or empty.
	CopiedFrom string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// CreateSet stores a new, empty and private set of the owner.
func (s *Service) CreateSet(ctx context.Context, owner uuid.UUID, in SetInput) (Set, error) {
	in, err := in.normalized()
	if err != nil {
		return Set{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Set, error) {
		id, err := q.CreateSet(ctx, dbgen.CreateSetParams{OwnerID: owner, Name: in.Name, Description: in.Description})
		if err != nil {
			return Set{}, fmt.Errorf("create set: %w", err)
		}
		return getSet(ctx, q, owner, id)
	})
}

// UpdateSet changes the name and the description of a set that the user can edit.
func (s *Service) UpdateSet(ctx context.Context, user, id uuid.UUID, in SetInput) (Set, error) {
	in, err := in.normalized()
	if err != nil {
		return Set{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Set, error) {
		if err := lockSet(ctx, q, user, id, false); err != nil {
			return Set{}, err
		}
		if err := q.UpdateSet(ctx, dbgen.UpdateSetParams{ID: id, Name: in.Name, Description: in.Description}); err != nil {
			return Set{}, fmt.Errorf("update set: %w", err)
		}
		return getSet(ctx, q, user, id)
	})
}

// DeleteSet removes a set of the owner. Its lineups stay.
func (s *Service) DeleteSet(ctx context.Context, owner, id uuid.UUID) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if err := lockSet(ctx, q, owner, id, true); err != nil {
			return struct{}{}, err
		}
		if err := q.DeleteSet(ctx, id); err != nil {
			return struct{}{}, fmt.Errorf("delete set: %w", err)
		}
		return struct{}{}, nil
	})
	return err
}

// ShareSetWithTeam gives a set of the owner to one of their teams, or makes it private
// without one. When the team changes, the lineups of other members leave the set.
func (s *Service) ShareSetWithTeam(ctx context.Context, owner, id uuid.UUID, team uuid.NullUUID) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if err := lockSet(ctx, q, owner, id, true); err != nil {
			return struct{}{}, err
		}
		if team.Valid {
			role, err := q.LockTeamToShare(ctx, dbgen.LockTeamToShareParams{TeamID: team.UUID, UserID: owner})
			if err != nil {
				return struct{}{}, notFoundOr("lock team", err)
			}
			if role == dbgen.TeamRoleViewer {
				return struct{}{}, ErrForbidden
			}
		}
		if err := q.DropLineupsOfOthers(ctx, dbgen.DropLineupsOfOthersParams{SetID: id, TeamID: team}); err != nil {
			return struct{}{}, fmt.Errorf("remove lineups of others: %w", err)
		}
		if err := q.SetTeamOfSet(ctx, dbgen.SetTeamOfSetParams{SetID: id, TeamID: team}); err != nil {
			return struct{}{}, fmt.Errorf("set team: %w", err)
		}
		return struct{}{}, nil
	})
	return err
}

// ListSets returns the sets of the viewer and of their teams, the newest first.
func (s *Service) ListSets(ctx context.Context, viewer uuid.UUID) ([]Set, error) {
	rows, err := s.q.ListSets(ctx, viewer)
	if err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	sets := make([]Set, len(rows))
	for i, row := range rows {
		sets[i] = toSet(viewer, dbgen.GetSetRow(row))
	}
	return sets, nil
}

// GetSet returns a set of the viewer or of one of their teams and its lineups in order.
func (s *Service) GetSet(ctx context.Context, viewer, id uuid.UUID) (Set, []Lineup, error) {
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

func getSet(ctx context.Context, q *dbgen.Queries, viewer, id uuid.UUID) (Set, error) {
	row, err := q.GetSet(ctx, dbgen.GetSetParams{ID: id, ViewerID: viewer})
	if err != nil {
		return Set{}, notFoundOr("get set", err)
	}
	return toSet(viewer, row), nil
}

// AddToSet puts a lineup of the user at the end of a set that they can edit. A lineup that is already
// in the set stays where it is.
func (s *Service) AddToSet(ctx context.Context, user, set, lineup uuid.UUID) error {
	return s.changeSet(ctx, user, set, func(q *dbgen.Queries, current []uuid.UUID) error {
		if slices.Contains(current, lineup) {
			return nil
		}
		if len(current) >= MaxSetLineups {
			return ErrSetFull
		}
		if _, err := q.AddSetLineup(ctx, dbgen.AddSetLineupParams{SetID: set, LineupID: lineup, OwnerID: user}); err != nil {
			return notFoundOr("add lineup to set", err)
		}
		return nil
	})
}

// RemoveFromSet takes a lineup out of a set that the user can edit. The lineup itself stays.
func (s *Service) RemoveFromSet(ctx context.Context, user, set, lineup uuid.UUID) error {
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
func (s *Service) SortSet(ctx context.Context, user, set uuid.UUID, order []uuid.UUID) error {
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
func (s *Service) changeSet(ctx context.Context, user, set uuid.UUID, change func(q *dbgen.Queries, current []uuid.UUID) error) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if err := lockSet(ctx, q, user, set, false); err != nil {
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

// lockSet makes sure that the user can edit the set, or owns it, and that nobody changes
// it or the members of its team until the end of the transaction.
func lockSet(ctx context.Context, q *dbgen.Queries, user, set uuid.UUID, asOwner bool) error {
	// In its own statement, so that the next one sees the members as they are then.
	if err := q.LockTeamOfSet(ctx, set); err != nil {
		return fmt.Errorf("lock team of set: %w", err)
	}
	row, err := q.LockSet(ctx, dbgen.LockSetParams{ID: set, UserID: user})
	if err != nil {
		return notFoundOr("lock set", err)
	}
	if row.OwnerID != user && (asOwner || !canEdit(row.Role)) {
		return ErrForbidden
	}
	return nil
}

// canEdit reports whether a member with this role can change the sets of the team.
func canEdit(role dbgen.NullTeamRole) bool {
	return role.TeamRole == dbgen.TeamRoleOwner || role.TeamRole == dbgen.TeamRoleEditor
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

func toSet(viewer uuid.UUID, row dbgen.GetSetRow) Set {
	set := Set{
		ID:          row.ID,
		SetInput:    SetInput{Name: row.Name, Description: row.Description},
		LineupCount: int(row.LineupCount),
		Team:        SetTeam{ID: row.TeamID.UUID, Name: row.TeamName.String},
		Editable:    row.OwnerID == viewer || canEdit(row.TeamRole),
		CopiedFrom:  row.CopiedFromOwner.String,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}
	if row.OwnerID != viewer {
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

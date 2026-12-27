// Package strats stores the plans of a team for one side of a map. Every user can read and copy
// all of them, but only the owner and admins can change one.
package strats

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
)

const (
	maxNameLength        = 120
	maxDescriptionLength = 4000
)

var (
	// ErrInvalidInput means the data does not meet the rules; the error text says which.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound means there is no strat with this id.
	ErrNotFound = errors.New("not found")
	// ErrForbidden means that the strat belongs to somebody else, so the user cannot change it.
	ErrForbidden = errors.New("you are not allowed to change this strat")
	// ErrOutdated means that the strat was changed since the version a change is based on.
	ErrOutdated = errors.New("the strat was changed in the meantime")
)

// DB is the database access the service needs: queries and transactions.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Text is the name and the description of a strat.
type Text struct {
	Name        string
	Description string
}

// New is what a user provides to create a strat. The map is named by its slug.
type New struct {
	Map  string
	Side dbgen.TeamSide
	Text
}

// Update is a change of a strat, based on the version that the user has seen.
type Update struct {
	Version int
	Text
	Plan stratplan.Plan
}

// Strat is a plan for a team on one side of a map, without the plan itself.
type Strat struct {
	ID uuid.UUID
	New
	Version    int
	PhaseCount int
	// Owner is the name of the owner, empty when it is the one who reads the strat.
	Owner string
	// Editable says whether the reader can change the strat.
	Editable bool
	// CopiedFrom is the name of the user whose strat this is a copy of, or empty.
	CopiedFrom string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Filter says which strats to list. An empty field does not filter.
type Filter struct {
	// Map is the slug of a map; an unknown one has no strats.
	Map  string
	Side dbgen.TeamSide
}

// Service stores strats in the database.
type Service struct {
	db DB
	q  *dbgen.Queries
}

// NewService returns a Service on top of db.
func NewService(db DB) *Service {
	return &Service{db: db, q: dbgen.New(db)}
}

// Create stores a new strat of the owner. A strat without a finished plan starts with stratplan.New.
func (s *Service) Create(ctx context.Context, owner uuid.UUID, in New, plan stratplan.Plan) (Strat, error) {
	text, err := in.normalized()
	if err != nil {
		return Strat{}, err
	}
	if !in.Side.Valid() {
		return Strat{}, invalid("unknown side %q", in.Side)
	}
	if !isText(in.Map) {
		return Strat{}, invalid("the map is not valid text")
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Strat, error) {
		m, err := q.GetActiveMapBySlug(ctx, in.Map)
		if errors.Is(err, pgx.ErrNoRows) {
			return Strat{}, invalid("unknown map %q", in.Map)
		}
		if err != nil {
			return Strat{}, fmt.Errorf("find map: %w", err)
		}
		lineups, err := preparePlan(ctx, q, m.ID, plan)
		if err != nil {
			return Strat{}, err
		}
		id, err := q.CreateStrat(ctx, dbgen.CreateStratParams{
			OwnerID: owner, MapID: m.ID, Side: in.Side, Name: text.Name, Description: text.Description, Plan: plan,
		})
		if err != nil {
			return Strat{}, fmt.Errorf("create strat: %w", err)
		}
		if err := q.AddStratLineups(ctx, dbgen.AddStratLineupsParams{StratID: id, LineupIds: lineups, MapID: m.ID}); err != nil {
			return Strat{}, fmt.Errorf("store lineups: %w", err)
		}
		strat, _, err := read(ctx, q, access.User{ID: owner}, id)
		return strat, err
	})
}

// List returns the strats of all users that match the filter as the viewer sees them, the
// newest first.
func (s *Service) List(ctx context.Context, viewer access.User, filter Filter) ([]Strat, error) {
	if filter.Side != "" && !filter.Side.Valid() {
		return nil, invalid("unknown side %q", filter.Side)
	}
	if !isText(filter.Map) {
		return nil, invalid("the map is not valid text")
	}
	rows, err := s.q.ListStrats(ctx, dbgen.ListStratsParams{Map: filter.Map, Side: string(filter.Side)})
	if err != nil {
		return nil, fmt.Errorf("list strats: %w", err)
	}
	strats := make([]Strat, len(rows))
	for i, row := range rows {
		strats[i] = toStrat(viewer, row)
	}
	return strats, nil
}

// Get returns a strat and its plan as the viewer sees them. The throws are as their lineups are now.
func (s *Service) Get(ctx context.Context, viewer access.User, id uuid.UUID) (Strat, stratplan.Plan, error) {
	return read(ctx, s.q, viewer, id)
}

// Update replaces the name, the description and the plan of a strat that the user can change. A throw whose
// lineup was deleted in the meantime becomes one without a lineup.
func (s *Service) Update(ctx context.Context, user access.User, id uuid.UUID, in Update) (Strat, stratplan.Plan, error) {
	text, err := in.normalized()
	if err != nil {
		return Strat{}, stratplan.Plan{}, err
	}
	var plan stratplan.Plan
	strat, err := inTx(ctx, s, func(q *dbgen.Queries) (Strat, error) {
		stored, err := lock(ctx, q, user, id)
		if err != nil {
			return Strat{}, err
		}
		if int(stored.Version) != in.Version {
			return Strat{}, ErrOutdated
		}
		lineups, err := preparePlan(ctx, q, stored.MapID, in.Plan)
		if err != nil {
			return Strat{}, err
		}
		if err := q.UpdateStrat(ctx, dbgen.UpdateStratParams{ID: id, Name: text.Name, Description: text.Description, Plan: in.Plan}); err != nil {
			return Strat{}, fmt.Errorf("update strat: %w", err)
		}
		if err := q.ClearStratLineups(ctx, id); err != nil {
			return Strat{}, fmt.Errorf("clear lineups: %w", err)
		}
		if err := q.AddStratLineups(ctx, dbgen.AddStratLineupsParams{StratID: id, LineupIds: lineups, MapID: stored.MapID}); err != nil {
			return Strat{}, fmt.Errorf("store lineups: %w", err)
		}
		var strat Strat
		strat, plan, err = read(ctx, q, user, id)
		return strat, err
	})
	if err != nil {
		return Strat{}, stratplan.Plan{}, err
	}
	return strat, plan, nil
}

// Delete removes a strat that the user can change. The lineups in it stay.
func (s *Service) Delete(ctx context.Context, user access.User, id uuid.UUID) error {
	_, err := inTx(ctx, s, func(q *dbgen.Queries) (struct{}, error) {
		if _, err := lock(ctx, q, user, id); err != nil {
			return struct{}{}, err
		}
		if err := q.DeleteStrat(ctx, id); err != nil {
			return struct{}{}, fmt.Errorf("delete strat: %w", err)
		}
		return struct{}{}, nil
	})
	return err
}

// Copy stores a copy of any strat that belongs to the user. It is independent of its source and
// uses the same lineups.
func (s *Service) Copy(ctx context.Context, user, source uuid.UUID) (Strat, error) {
	return inTx(ctx, s, func(q *dbgen.Queries) (Strat, error) {
		id, err := q.CopyStrat(ctx, dbgen.CopyStratParams{OwnerID: user, SourceID: source})
		if err != nil {
			return Strat{}, notFoundOr("copy strat", err)
		}
		if err := q.CopyStratLineups(ctx, dbgen.CopyStratLineupsParams{CopyID: id, SourceID: source}); err != nil {
			return Strat{}, fmt.Errorf("copy lineups: %w", err)
		}
		strat, _, err := read(ctx, q, access.User{ID: user}, id)
		return strat, err
	})
}

// lock makes sure that the user can change the strat and that nobody else changes it until the end of
// the transaction.
func lock(ctx context.Context, q *dbgen.Queries, user access.User, id uuid.UUID) (dbgen.LockStratRow, error) {
	stored, err := q.LockStrat(ctx, id)
	if err != nil {
		return stored, notFoundOr("lock strat", err)
	}
	if !user.CanChange(stored.OwnerID) {
		return stored, ErrForbidden
	}
	return stored, nil
}

// preparePlan checks a plan before it is stored. It returns the lineups that the plan uses.
func preparePlan(ctx context.Context, q *dbgen.Queries, mapID uuid.UUID, plan stratplan.Plan) ([]uuid.UUID, error) {
	lineups, err := useLineups(ctx, q, mapID, plan)
	if err != nil {
		return nil, err
	}
	return lineups, validate(ctx, q, mapID, plan)
}

// useLineups brings the throws of the plan up to date with their lineups and returns the ids of
// those that exist. They stay as they are until the end of the transaction.
func useLineups(ctx context.Context, q *dbgen.Queries, mapID uuid.UUID, plan stratplan.Plan) ([]uuid.UUID, error) {
	rows, err := q.LockLineupsForStrat(ctx, plan.LineupIDs())
	if err != nil {
		return nil, fmt.Errorf("find lineups: %w", err)
	}
	ids := make([]uuid.UUID, len(rows))
	lineups := make(map[uuid.UUID]stratplan.Lineup, len(rows))
	for i, row := range rows {
		if row.MapID != mapID {
			return nil, invalid("the lineup %q is on another map than the strat", row.Title)
		}
		ids[i] = row.ID
		lineups[row.ID] = toPlanLineup(row)
	}
	plan.UseLineups(lineups)
	return ids, nil
}

func validate(ctx context.Context, q *dbgen.Queries, mapID uuid.UUID, plan stratplan.Plan) error {
	layers, err := q.ListLayersByMap(ctx, mapID)
	if err != nil {
		return fmt.Errorf("list layers: %w", err)
	}
	slugs := make([]string, len(layers))
	for i, l := range layers {
		slugs[i] = l.Slug
	}
	isGrenade := func(t string) bool { return dbgen.GrenadeType(t).Valid() }
	if err := plan.Validate(slugs, isGrenade); err != nil {
		return invalid("%v", err)
	}
	return nil
}

func read(ctx context.Context, q *dbgen.Queries, viewer access.User, id uuid.UUID) (Strat, stratplan.Plan, error) {
	row, err := q.GetStrat(ctx, id)
	if err != nil {
		return Strat{}, stratplan.Plan{}, notFoundOr("get strat", err)
	}
	rows, err := q.ListLineupsOfStrat(ctx, id)
	if err != nil {
		return Strat{}, stratplan.Plan{}, fmt.Errorf("list lineups of the strat: %w", err)
	}
	lineups := make(map[uuid.UUID]stratplan.Lineup, len(rows))
	for _, l := range rows {
		lineups[l.ID] = toPlanLineup(dbgen.LockLineupsForStratRow(l))
	}
	row.Plan.UseLineups(lineups)
	return toStrat(viewer, dbgen.ListStratsRow{
		ID: row.ID, OwnerID: row.OwnerID, Side: row.Side, Name: row.Name, Description: row.Description,
		Version: row.Version, CopiedFromOwner: row.CopiedFromOwner, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		MapSlug: row.MapSlug, OwnerName: row.OwnerName, PhaseCount: row.PhaseCount,
	}), row.Plan, nil
}

func toPlanLineup(row dbgen.LockLineupsForStratRow) stratplan.Lineup {
	return stratplan.Lineup{
		Title:       row.Title,
		GrenadeType: string(row.GrenadeType),
		From:        stratplan.Point{X: row.ThrowX, Y: row.ThrowY, Layer: row.ThrowLayerSlug},
		To:          stratplan.Point{X: row.TargetX, Y: row.TargetY, Layer: row.TargetLayerSlug},
	}
}

func toStrat(viewer access.User, row dbgen.ListStratsRow) Strat {
	strat := Strat{
		ID:         row.ID,
		New:        New{Map: row.MapSlug, Side: row.Side, Text: Text{Name: row.Name, Description: row.Description}},
		Version:    int(row.Version),
		PhaseCount: int(row.PhaseCount),
		Editable:   viewer.CanChange(row.OwnerID),
		CopiedFrom: row.CopiedFromOwner.String,
		CreatedAt:  row.CreatedAt.Time,
		UpdatedAt:  row.UpdatedAt.Time,
	}
	if row.OwnerID != viewer.ID {
		strat.Owner = row.OwnerName
	}
	return strat
}

// normalized checks the text against the rules and returns it with the name trimmed.
func (t Text) normalized() (Text, error) {
	t.Name = strings.TrimSpace(t.Name)
	switch {
	case t.Name == "":
		return t, invalid("the name must not be empty")
	case utf8.RuneCountInString(t.Name) > maxNameLength:
		return t, invalid("the name must have at most %d characters", maxNameLength)
	case utf8.RuneCountInString(t.Description) > maxDescriptionLength:
		return t, invalid("the description must have at most %d characters", maxDescriptionLength)
	case !isText(t.Name) || !isText(t.Description):
		return t, invalid("the name and the description must be valid text")
	}
	return t, nil
}

// isText reports whether PostgreSQL accepts s as text.
func isText(s string) bool {
	return utf8.ValidString(s) && !strings.Contains(s, "\x00")
}

// notFoundOr turns a missing row into ErrNotFound and wraps every other error.
func notFoundOr(action string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", action, err)
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

// inTx runs fn in a transaction and commits it if fn succeeds.
func inTx[T any](ctx context.Context, s *Service, fn func(q *dbgen.Queries) (T, error)) (T, error) {
	var none T
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return none, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := fn(s.q.WithTx(tx))
	if err != nil {
		return none, err
	}
	if err := tx.Commit(ctx); err != nil {
		return none, fmt.Errorf("commit: %w", err)
	}
	return result, nil
}

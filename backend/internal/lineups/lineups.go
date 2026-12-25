// Package lineups creates, reads, changes and deletes lineups. Everything is
// scoped to the owner: another user's lineup does not exist as far as a caller
// can tell.
package lineups

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

const (
	maxTitleLength       = 120
	maxDescriptionLength = 4000
	maxCoordinate        = 100000.0
	maxTags              = 10
)

var (
	// ErrInvalidInput means the data does not meet the rules; the error text says which.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound means there is no lineup with this id for this owner.
	ErrNotFound = errors.New("lineup not found")

	// The same rule as the check constraint of the tags table.
	tagPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9 _-]{0,30}[a-z0-9])?$`)
)

// DB is the database access the service needs: queries and transactions.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Position is a game position. Z is nil when the altitude is not known, e.g. for a
// position picked on the radar.
type Position struct {
	X, Y float64
	Z    *float64
}

// Input is what a caller provides to create or replace a lineup. Map and layers
// are named by their slugs.
type Input struct {
	Map         string
	ThrowLayer  string
	TargetLayer string

	Title       string
	Description string

	GrenadeType dbgen.GrenadeType
	Side        dbgen.TeamSide
	Technique   dbgen.ThrowTechnique
	Strength    dbgen.ThrowStrength

	Throw  Position
	Target Position
	// Pitch and Yaw are the view angles in degrees.
	Pitch float64
	Yaw   float64

	Tags []string
}

// Lineup is a stored lineup. Its tags are normalized and sorted.
type Lineup struct {
	ID      uuid.UUID
	OwnerID uuid.UUID
	Input
	// Media are the screenshots in display order.
	Media     []Media
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Service stores lineups in the database and their images in files.
type Service struct {
	db    DB
	q     *dbgen.Queries
	files Files

	normalizing sync.Mutex
	normalize   func(data []byte) ([]byte, error)
}

// NewService returns a Service on top of db and files. normalize brings an uploaded
// image into the stored format (imaging.Normalize).
func NewService(db DB, files Files, normalize func(data []byte) ([]byte, error)) *Service {
	return &Service{db: db, q: dbgen.New(db), files: files, normalize: normalize}
}

// Create stores a new lineup of the owner.
func (s *Service) Create(ctx context.Context, owner uuid.UUID, in Input) (Lineup, error) {
	in, err := in.normalized()
	if err != nil {
		return Lineup{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Lineup, error) {
		ids, err := resolve(ctx, q, in)
		if err != nil {
			return Lineup{}, err
		}
		id, err := q.CreateLineup(ctx, dbgen.CreateLineupParams{
			OwnerID: owner, MapID: ids.mapID, ThrowLayerID: ids.throwLayerID, TargetLayerID: ids.targetLayerID,
			Title: in.Title, Description: in.Description,
			GrenadeType: in.GrenadeType, Side: in.Side, Technique: in.Technique, Strength: in.Strength,
			ThrowX: in.Throw.X, ThrowY: in.Throw.Y, ThrowZ: toFloat8(in.Throw.Z),
			TargetX: in.Target.X, TargetY: in.Target.Y, TargetZ: toFloat8(in.Target.Z),
			Pitch: in.Pitch, Yaw: in.Yaw,
		})
		if err != nil {
			return Lineup{}, fmt.Errorf("create lineup: %w", err)
		}
		return finish(ctx, q, owner, id, in.Tags)
	})
}

// Update replaces all data of a lineup of the owner.
func (s *Service) Update(ctx context.Context, owner, id uuid.UUID, in Input) (Lineup, error) {
	in, err := in.normalized()
	if err != nil {
		return Lineup{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Lineup, error) {
		ids, err := resolve(ctx, q, in)
		if err != nil {
			return Lineup{}, err
		}
		_, err = q.UpdateLineup(ctx, dbgen.UpdateLineupParams{
			ID: id, OwnerID: owner,
			MapID: ids.mapID, ThrowLayerID: ids.throwLayerID, TargetLayerID: ids.targetLayerID,
			Title: in.Title, Description: in.Description,
			GrenadeType: in.GrenadeType, Side: in.Side, Technique: in.Technique, Strength: in.Strength,
			ThrowX: in.Throw.X, ThrowY: in.Throw.Y, ThrowZ: toFloat8(in.Throw.Z),
			TargetX: in.Target.X, TargetY: in.Target.Y, TargetZ: toFloat8(in.Target.Z),
			Pitch: in.Pitch, Yaw: in.Yaw,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return Lineup{}, ErrNotFound
		}
		if err != nil {
			return Lineup{}, fmt.Errorf("update lineup: %w", err)
		}
		return finish(ctx, q, owner, id, in.Tags)
	})
}

// Get returns a lineup of the owner.
func (s *Service) Get(ctx context.Context, owner, id uuid.UUID) (Lineup, error) {
	row, err := s.q.GetLineup(ctx, dbgen.GetLineupParams{ID: id, OwnerID: owner})
	if errors.Is(err, pgx.ErrNoRows) {
		return Lineup{}, ErrNotFound
	}
	if err != nil {
		return Lineup{}, fmt.Errorf("get lineup: %w", err)
	}
	tags, err := s.q.ListTagsOfLineups(ctx, []uuid.UUID{id})
	if err != nil {
		return Lineup{}, fmt.Errorf("list tags: %w", err)
	}
	media, err := mediaOf(ctx, s.q, []uuid.UUID{id})
	if err != nil {
		return Lineup{}, err
	}
	return toLineup(row.Lineup, row.MapSlug, row.ThrowLayerSlug, row.TargetLayerSlug, tagNames(tags), media[id]), nil
}

// List returns the lineups of the owner, the newest first.
func (s *Service) List(ctx context.Context, owner uuid.UUID) ([]Lineup, error) {
	rows, err := s.q.ListLineupsByOwner(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("list lineups: %w", err)
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.Lineup.ID
	}
	tags, err := s.q.ListTagsOfLineups(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	media, err := mediaOf(ctx, s.q, ids)
	if err != nil {
		return nil, err
	}

	byLineup := make(map[uuid.UUID][]string)
	for _, t := range tags {
		byLineup[t.LineupID] = append(byLineup[t.LineupID], t.Name)
	}
	lineups := make([]Lineup, len(rows))
	for i, row := range rows {
		lineups[i] = toLineup(row.Lineup, row.MapSlug, row.ThrowLayerSlug, row.TargetLayerSlug, byLineup[row.Lineup.ID], media[row.Lineup.ID])
	}
	return lineups, nil
}

// Delete removes a lineup of the owner and its images.
func (s *Service) Delete(ctx context.Context, owner, id uuid.UUID) error {
	names, err := inTx(ctx, s, func(q *dbgen.Queries) ([]string, error) {
		if err := lock(ctx, q, owner, id); err != nil {
			return nil, err
		}
		names, err := q.ListMediaPaths(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("list media: %w", err)
		}
		if err := q.DeleteLineup(ctx, dbgen.DeleteLineupParams{ID: id, OwnerID: owner}); err != nil {
			return nil, fmt.Errorf("delete lineup: %w", err)
		}
		return names, nil
	})
	if err != nil {
		return err
	}
	s.removeFiles(ctx, names...)
	return nil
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

type resolved struct {
	mapID, throwLayerID, targetLayerID uuid.UUID
}

// resolve turns the slugs of the input into ids. An unknown map or a layer that
// the map does not have is invalid input.
func resolve(ctx context.Context, q *dbgen.Queries, in Input) (resolved, error) {
	m, err := q.GetActiveMapBySlug(ctx, in.Map)
	if errors.Is(err, pgx.ErrNoRows) {
		return resolved{}, invalid("unknown map %q", in.Map)
	}
	if err != nil {
		return resolved{}, fmt.Errorf("find map: %w", err)
	}
	layers, err := q.ListLayersByMap(ctx, m.ID)
	if err != nil {
		return resolved{}, fmt.Errorf("list layers: %w", err)
	}

	find := func(slug string) (uuid.UUID, bool) {
		i := slices.IndexFunc(layers, func(l dbgen.MapLayer) bool { return l.Slug == slug })
		if i < 0 {
			return uuid.Nil, false
		}
		return layers[i].ID, true
	}
	throwLayer, ok := find(in.ThrowLayer)
	if !ok {
		return resolved{}, invalid("the map %q has no layer %q", in.Map, in.ThrowLayer)
	}
	targetLayer, ok := find(in.TargetLayer)
	if !ok {
		return resolved{}, invalid("the map %q has no layer %q", in.Map, in.TargetLayer)
	}
	return resolved{mapID: m.ID, throwLayerID: throwLayer, targetLayerID: targetLayer}, nil
}

// finish stores the tags and reads the lineup back inside the transaction.
func finish(ctx context.Context, q *dbgen.Queries, owner, id uuid.UUID, tags []string) (Lineup, error) {
	if err := q.ClearLineupTags(ctx, id); err != nil {
		return Lineup{}, fmt.Errorf("clear tags: %w", err)
	}
	for _, name := range tags {
		tagID, err := q.UpsertTag(ctx, name)
		if err != nil {
			return Lineup{}, fmt.Errorf("store tag: %w", err)
		}
		if err := q.AddLineupTag(ctx, dbgen.AddLineupTagParams{LineupID: id, TagID: tagID}); err != nil {
			return Lineup{}, fmt.Errorf("attach tag: %w", err)
		}
	}
	row, err := q.GetLineup(ctx, dbgen.GetLineupParams{ID: id, OwnerID: owner})
	if err != nil {
		return Lineup{}, fmt.Errorf("read lineup: %w", err)
	}
	media, err := mediaOf(ctx, q, []uuid.UUID{id})
	if err != nil {
		return Lineup{}, err
	}
	return toLineup(row.Lineup, row.MapSlug, row.ThrowLayerSlug, row.TargetLayerSlug, tags, media[id]), nil
}

func toLineup(l dbgen.Lineup, mapSlug, throwLayer, targetLayer string, tags []string, media []Media) Lineup {
	if tags == nil {
		tags = []string{}
	}
	return Lineup{
		ID:      l.ID,
		OwnerID: l.OwnerID,
		Input: Input{
			Map: mapSlug, ThrowLayer: throwLayer, TargetLayer: targetLayer,
			Title: l.Title, Description: l.Description,
			GrenadeType: l.GrenadeType, Side: l.Side, Technique: l.Technique, Strength: l.Strength,
			Throw:  Position{X: l.ThrowX, Y: l.ThrowY, Z: fromFloat8(l.ThrowZ)},
			Target: Position{X: l.TargetX, Y: l.TargetY, Z: fromFloat8(l.TargetZ)},
			Pitch:  l.Pitch, Yaw: l.Yaw,
			Tags: tags,
		},
		Media:     media,
		CreatedAt: l.CreatedAt.Time,
		UpdatedAt: l.UpdatedAt.Time,
	}
}

func toFloat8(v *float64) pgtype.Float8 {
	if v == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *v, Valid: true}
}

func fromFloat8(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	return &v.Float64
}

func tagNames(rows []dbgen.ListTagsOfLineupsRow) []string {
	names := make([]string, len(rows))
	for i, r := range rows {
		names[i] = r.Name
	}
	return names
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, fmt.Sprintf(format, args...))
}

// normalized checks the input against the rules and returns it with the title
// trimmed and the tags normalized.
func (in Input) normalized() (Input, error) {
	in.Title = strings.TrimSpace(in.Title)
	switch {
	case in.Title == "":
		return in, invalid("the title must not be empty")
	case utf8.RuneCountInString(in.Title) > maxTitleLength:
		return in, invalid("the title must have at most %d characters", maxTitleLength)
	case utf8.RuneCountInString(in.Description) > maxDescriptionLength:
		return in, invalid("the description must have at most %d characters", maxDescriptionLength)
	case !in.GrenadeType.Valid():
		return in, invalid("unknown grenade type %q", in.GrenadeType)
	case !in.Side.Valid():
		return in, invalid("unknown side %q", in.Side)
	case !in.Technique.Valid():
		return in, invalid("unknown technique %q", in.Technique)
	case !in.Strength.Valid():
		return in, invalid("unknown throw strength %q", in.Strength)
	case !(in.Pitch >= -90 && in.Pitch <= 90):
		return in, invalid("the pitch must be between -90 and 90 degrees")
	case !(in.Yaw >= -180 && in.Yaw <= 180):
		return in, invalid("the yaw must be between -180 and 180 degrees")
	}
	coordinates := []float64{in.Throw.X, in.Throw.Y, in.Target.X, in.Target.Y}
	for _, z := range []*float64{in.Throw.Z, in.Target.Z} {
		if z != nil {
			coordinates = append(coordinates, *z)
		}
	}
	for _, v := range coordinates {
		if !(v >= -maxCoordinate && v <= maxCoordinate) {
			return in, invalid("coordinates must be numbers between -%d and %d", int(maxCoordinate), int(maxCoordinate))
		}
	}

	tags, err := normalizeTags(in.Tags)
	if err != nil {
		return in, err
	}
	in.Tags = tags
	return in, nil
}

// normalizeTags lowercases and trims the tags, drops duplicates and sorts them.
func normalizeTags(tags []string) ([]string, error) {
	seen := make(map[string]bool, len(tags))
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		name := strings.ToLower(strings.TrimSpace(t))
		if !tagPattern.MatchString(name) {
			return nil, invalid("the tag %q must have 1 to 32 characters: letters, digits, spaces, hyphens and underscores, starting and ending with a letter or digit", t)
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	if len(out) > maxTags {
		return nil, invalid("a lineup can have at most %d tags", maxTags)
	}
	slices.Sort(out)
	return out, nil
}

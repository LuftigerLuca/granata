// Package lineups creates, reads, changes and deletes lineups. Every
// user can read all of them, but only the owner and admins can change one.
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

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

const (
	maxTitleLength       = 120
	maxDescriptionLength = 4000
	maxCoordinate        = 100000.0
	maxTags              = 10
	maxSearchLength      = 100
	maxPageSize          = 200

	// DefaultPageSize is the size of a page when the caller does not name one.
	DefaultPageSize = 50
)

var (
	// ErrInvalidInput means the data does not meet the rules; the error text says which.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound means there is no lineup or set with this id, or no lineup that the
	// user can change.
	ErrNotFound = errors.New("not found")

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

// MaxBatch is how many lineups can be created at a time.
const MaxBatch = 50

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
	// Owner is the name of the owner, empty when it is the one who reads the lineup.
	Owner string
	// Editable says whether the reader can change the lineup.
	Editable bool
	Input
	// CopiedFrom is the name of the user whose shared lineup this is a copy of, or empty.
	CopiedFrom string
	// Favorite says whether it is one of the reader's; nil in content shared by link.
	Favorite *bool
	// Media are the screenshots in display order.
	Media     []Media
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Filter says which lineups to list. A zero field does not filter.
type Filter struct {
	// Map is the slug of a map; an unknown one has no lineups.
	Map string
	// GrenadeTypes matches lineups of any of the types.
	GrenadeTypes []dbgen.GrenadeType
	Side         dbgen.TeamSide
	// Tags matches lineups that have all of the tags.
	Tags []string
	// Search is text in the title or the description, in upper or lower case.
	Search string
	// Mine leaves out the lineups of other users.
	Mine bool
	// Favorite leaves out what the viewer has not marked as a favorite.
	Favorite bool

	// Limit is the size of the page, Offset the number of lineups before it.
	Limit, Offset int
}

// Page is a part of a list.
type Page struct {
	Lineups []Lineup
	// HasMore says whether there are matching lineups after this page.
	HasMore bool
}

// Service stores lineups in the database and their images in files.
type Service struct {
	db    DB
	q     *dbgen.Queries
	files Files

	// copying has a place for every copy that may run at the same time.
	copying chan struct{}

	normalizing sync.Mutex
	normalize   func(data []byte) ([]byte, error)
}

// NewService returns a Service on top of db and files. normalize brings an uploaded
// image into the stored format (imaging.Normalize).
func NewService(db DB, files Files, normalize func(data []byte) ([]byte, error)) *Service {
	return &Service{db: db, q: dbgen.New(db), files: files, copying: make(chan struct{}, maxCopies), normalize: normalize}
}

// Create stores a new lineup of the owner.
func (s *Service) Create(ctx context.Context, owner uuid.UUID, in Input) (Lineup, error) {
	return inTx(ctx, s, func(q *dbgen.Queries) (Lineup, error) { return create(ctx, q, owner, in) })
}

// CreateAll stores up to MaxBatch new lineups of the owner. When one of them is not valid,
// none is stored.
func (s *Service) CreateAll(ctx context.Context, owner uuid.UUID, inputs []Input) ([]Lineup, error) {
	if len(inputs) == 0 || len(inputs) > MaxBatch {
		return nil, invalid("between 1 and %d lineups can be created at a time", MaxBatch)
	}
	return inTx(ctx, s, func(q *dbgen.Queries) ([]Lineup, error) {
		created := make([]Lineup, len(inputs))
		for i, in := range inputs {
			var err error
			if created[i], err = create(ctx, q, owner, in); err != nil {
				return nil, fmt.Errorf("lineup %d: %w", i+1, err)
			}
		}
		return created, nil
	})
}

func create(ctx context.Context, q *dbgen.Queries, owner uuid.UUID, in Input) (Lineup, error) {
	in, err := in.normalized()
	if err != nil {
		return Lineup{}, err
	}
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
	return finish(ctx, q, access.User{ID: owner}, id, in.Tags)
}

// Update replaces all data of a lineup that the user can change. While the lineup is in a set or a
// strat, its map has to stay the same.
func (s *Service) Update(ctx context.Context, user access.User, id uuid.UUID, in Input) (Lineup, error) {
	in, err := in.normalized()
	if err != nil {
		return Lineup{}, err
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Lineup, error) {
		ids, err := resolve(ctx, q, in)
		if err != nil {
			return Lineup{}, err
		}
		if err := lock(ctx, q, user, id); err != nil {
			return Lineup{}, err
		}
		err = q.UpdateLineup(ctx, dbgen.UpdateLineupParams{
			ID: id, MapID: ids.mapID, ThrowLayerID: ids.throwLayerID, TargetLayerID: ids.targetLayerID,
			Title: in.Title, Description: in.Description,
			GrenadeType: in.GrenadeType, Side: in.Side, Technique: in.Technique, Strength: in.Strength,
			ThrowX: in.Throw.X, ThrowY: in.Throw.Y, ThrowZ: toFloat8(in.Throw.Z),
			TargetX: in.Target.X, TargetY: in.Target.Y, TargetZ: toFloat8(in.Target.Z),
			Pitch: in.Pitch, Yaw: in.Yaw,
		})
		if violates(err, setItemLineupKey) {
			return Lineup{}, ErrInSet
		}
		if violates(err, stratLineupKey) {
			return Lineup{}, ErrInStrat
		}
		if err != nil {
			return Lineup{}, fmt.Errorf("update lineup: %w", err)
		}
		return finish(ctx, q, user, id, in.Tags)
	})
}

// Get returns a lineup as the viewer sees it.
func (s *Service) Get(ctx context.Context, viewer access.User, id uuid.UUID) (Lineup, error) {
	row, err := s.q.GetLineup(ctx, id)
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
	favorites, err := favoritesOf(ctx, s.q, viewer.ID, []uuid.UUID{id})
	if err != nil {
		return Lineup{}, err
	}
	return toLineup(viewer, row.OwnerName, row.Lineup, row.MapSlug, row.ThrowLayerSlug, row.TargetLayerSlug, tagNames(tags), media[id], favorites[id]), nil
}

// List returns a page of the lineups that match the filter, the newest first.
func (s *Service) List(ctx context.Context, viewer access.User, filter Filter) (Page, error) {
	filter, err := filter.normalized()
	if err != nil {
		return Page{}, err
	}
	types := make([]string, len(filter.GrenadeTypes))
	for i, t := range filter.GrenadeTypes {
		types[i] = string(t)
	}
	rows, err := s.q.ListLineups(ctx, dbgen.ListLineupsParams{
		ViewerID: viewer.ID, Mine: filter.Mine, Favorite: filter.Favorite, Map: filter.Map, GrenadeTypes: types, Side: string(filter.Side),
		Search: filter.Search, Tags: filter.Tags,
		// One more than asked for tells whether there is another page.
		MaxRows: int64(filter.Limit) + 1, SkipRows: int64(filter.Offset),
	})
	if err != nil {
		return Page{}, fmt.Errorf("list lineups: %w", err)
	}
	hasMore := len(rows) > filter.Limit
	if hasMore {
		rows = rows[:filter.Limit]
	}
	lineups, err := s.complete(ctx, viewer, rows)
	if err != nil {
		return Page{}, err
	}
	return Page{Lineups: lineups, HasMore: hasMore}, nil
}

// complete adds the tags, the media and the favorites of the viewer to the lineups.
func (s *Service) complete(ctx context.Context, viewer access.User, rows []dbgen.ListLineupsRow) ([]Lineup, error) {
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
	favorites, err := favoritesOf(ctx, s.q, viewer.ID, ids)
	if err != nil {
		return nil, err
	}

	byLineup := make(map[uuid.UUID][]string)
	for _, t := range tags {
		byLineup[t.LineupID] = append(byLineup[t.LineupID], t.Name)
	}
	lineups := make([]Lineup, len(rows))
	for i, row := range rows {
		lineups[i] = toLineup(viewer, row.OwnerName, row.Lineup, row.MapSlug, row.ThrowLayerSlug, row.TargetLayerSlug, byLineup[row.Lineup.ID], media[row.Lineup.ID], favorites[row.Lineup.ID])
	}
	return lineups, nil
}

// Tags returns the tags that the lineups have in alphabetical order, on one map or,
// without a slug, on all.
func (s *Service) Tags(ctx context.Context, mapSlug string) ([]string, error) {
	if !isText(mapSlug) {
		return nil, nil // no map has such a slug
	}
	tags, err := s.q.ListTags(ctx, mapSlug)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	return tags, nil
}

// Delete removes a lineup that the user can change and its images.
func (s *Service) Delete(ctx context.Context, user access.User, id uuid.UUID) error {
	names, err := inTx(ctx, s, func(q *dbgen.Queries) ([]string, error) {
		if err := lock(ctx, q, user, id); err != nil {
			return nil, err
		}
		names, err := q.ListMediaPaths(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("list media: %w", err)
		}
		if err := q.DeleteLineup(ctx, id); err != nil {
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
	// Not canceled any more: the commit could go through while its answer is lost, and the
	// caller would remove files that the rows need.
	if err := tx.Commit(context.WithoutCancel(ctx)); err != nil {
		return none, fmt.Errorf("commit: %w", err)
	}
	return result, nil
}

type resolved struct {
	mapID, throwLayerID, targetLayerID uuid.UUID
}

// findMap returns the active map with the slug. An unknown one is invalid input.
func findMap(ctx context.Context, q *dbgen.Queries, slug string) (dbgen.Map, error) {
	if !isText(slug) {
		return dbgen.Map{}, invalid("the map is not valid text")
	}
	m, err := q.GetActiveMapBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return dbgen.Map{}, invalid("unknown map %q", slug)
	}
	if err != nil {
		return dbgen.Map{}, fmt.Errorf("find map: %w", err)
	}
	return m, nil
}

// resolve turns the slugs of the input into ids. An unknown map or a layer that
// the map does not have is invalid input.
func resolve(ctx context.Context, q *dbgen.Queries, in Input) (resolved, error) {
	m, err := findMap(ctx, q, in.Map)
	if err != nil {
		return resolved{}, err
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
func finish(ctx context.Context, q *dbgen.Queries, user access.User, id uuid.UUID, tags []string) (Lineup, error) {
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
	row, err := q.GetLineup(ctx, id)
	if err != nil {
		return Lineup{}, fmt.Errorf("read lineup: %w", err)
	}
	media, err := mediaOf(ctx, q, []uuid.UUID{id})
	if err != nil {
		return Lineup{}, err
	}
	favorites, err := favoritesOf(ctx, q, user.ID, []uuid.UUID{id})
	if err != nil {
		return Lineup{}, err
	}
	return toLineup(user, row.OwnerName, row.Lineup, row.MapSlug, row.ThrowLayerSlug, row.TargetLayerSlug, tags, media[id], favorites[id]), nil
}

func toLineup(viewer access.User, ownerName string, l dbgen.Lineup, mapSlug, throwLayer, targetLayer string, tags []string, media []Media, favorite bool) Lineup {
	if tags == nil {
		tags = []string{}
	}
	if l.OwnerID == viewer.ID {
		ownerName = ""
	}
	return Lineup{
		Owner:    ownerName,
		Editable: viewer.CanChange(l.OwnerID),
		ID:       l.ID,
		OwnerID:  l.OwnerID,
		Input: Input{
			Map: mapSlug, ThrowLayer: throwLayer, TargetLayer: targetLayer,
			Title: l.Title, Description: l.Description,
			GrenadeType: l.GrenadeType, Side: l.Side, Technique: l.Technique, Strength: l.Strength,
			Throw:  Position{X: l.ThrowX, Y: l.ThrowY, Z: fromFloat8(l.ThrowZ)},
			Target: Position{X: l.TargetX, Y: l.TargetY, Z: fromFloat8(l.TargetZ)},
			Pitch:  l.Pitch, Yaw: l.Yaw,
			Tags: tags,
		},
		CopiedFrom: l.CopiedFromOwner.String,
		Favorite:   &favorite,
		Media:      media,
		CreatedAt:  l.CreatedAt.Time,
		UpdatedAt:  l.UpdatedAt.Time,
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

// normalized checks the filter against the rules and returns it with the search
// trimmed and the tags normalized.
func (f Filter) normalized() (Filter, error) {
	f.Search = strings.TrimSpace(f.Search)
	switch {
	case !isText(f.Map):
		return f, invalid("the map is not valid text")
	case !isText(f.Search):
		return f, invalid("the search is not valid text")
	case utf8.RuneCountInString(f.Search) > maxSearchLength:
		return f, invalid("the search must have at most %d characters", maxSearchLength)
	case f.Side != "" && !f.Side.Valid():
		return f, invalid("unknown side %q", f.Side)
	case f.Limit < 1 || f.Limit > maxPageSize:
		return f, invalid("the limit must be between 1 and %d", maxPageSize)
	case f.Offset < 0:
		return f, invalid("the offset must not be negative")
	}
	for _, t := range f.GrenadeTypes {
		if !t.Valid() {
			return f, invalid("unknown grenade type %q", t)
		}
	}
	tags, err := normalizeTags(f.Tags)
	if err != nil {
		return f, err
	}
	f.Tags = tags
	return f, nil
}

// isText reports whether PostgreSQL accepts s as text. A query string can carry
// any bytes.
func isText(s string) bool {
	return utf8.ValidString(s) && !strings.Contains(s, "\x00")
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

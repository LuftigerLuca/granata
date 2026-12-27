// Package demos takes uploaded CS2 demos and processes them in the background.
//
// A demo is much larger than the 10 MB that Next.js lets through in one request, so it is
// uploaded in parts. When the last part has arrived the demo waits in the table
// demo_imports, which is the queue: Run takes one after the other.
package demos

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
)

const (
	// MaxSize is the size limit of a demo in bytes.
	MaxSize = 600_000_000
	// MaxPartSize is the size limit of one part in bytes.
	MaxPartSize = 8_000_000
	// MaxUnfinished is how many demos of a user can be uploaded or processed at a time.
	MaxUnfinished = 3

	maxFileName = 255
	// minSize is the size of what comes before the content of a demo.
	minSize = 16
)

// magic is how every CS2 demo starts. CS:GO demos start with "HL2DEMO".
var magic = []byte("PBDEMS2\x00")

// Errors of the service. ErrInvalidInput is wrapped and explains what is wrong.
var (
	ErrInvalidInput = errors.New("invalid demo")
	ErrNotFound     = errors.New("there is no such demo")
	ErrTooLarge     = fmt.Errorf("a demo can have at most %d MB", MaxSize/1_000_000)
	ErrTooMany      = fmt.Errorf("at most %d demos can be uploaded or processed at a time", MaxUnfinished)
	ErrNotADemo     = errors.New("the file is not a CS2 demo (.dem)")
	ErrWrongOffset  = errors.New("the part does not continue the upload")
)

// DB is what the service needs from the database; a *pgxpool.Pool satisfies it.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Files stores the demos until they are processed.
type Files interface {
	WriteAt(name string, data []byte, offset int64) error
	Open(name string) (io.ReadCloser, error)
	Names() ([]string, error)
	// Remove deletes a file; a missing file is not an error.
	Remove(name string) error
}

// Import is an uploaded demo and the state of its processing.
type Import struct {
	ID       uuid.UUID
	FileName string
	Size     int64
	// Received is the number of bytes that have arrived, which is the offset of the next part.
	Received int64
	Status   dbgen.DemoStatus
	// Problem says why the import failed, or why a demo that is done has only the throws
	// up to some point. It is empty when everything is fine.
	Problem dbgen.DemoProblem
	// Map is the slug of the map and Throws the number of grenade throws that were found.
	// Both are empty until the demo is done.
	Map    string
	Throws int
	// Rounds is the number of rounds that can become a strat. It is nil until the demo is done, and
	// for a demo that was processed before Granata read rounds.
	Rounds    *int
	CreatedAt time.Time
}

// Service stores demos and processes them.
type Service struct {
	db      DB
	q       *dbgen.Queries
	files   Files
	process Process
	wake    chan struct{}
}

// Process reads a demo (demofile.Parse). It returns demofile.ErrIncomplete or
// demofile.ErrDamaged and what it has found so far when the file cannot be read to its end.
type Process func(ctx context.Context, demo io.Reader) (demofile.Demo, error)

// NewService returns a Service on top of db and files.
func NewService(db DB, files Files, process Process) *Service {
	return &Service{db: db, q: dbgen.New(db), files: files, process: process, wake: make(chan struct{}, 1)}
}

// Create starts the upload of a demo.
func (s *Service) Create(ctx context.Context, owner uuid.UUID, fileName string, size int64) (Import, error) {
	fileName = strings.TrimSpace(fileName)
	switch {
	case fileName == "" || utf8.RuneCountInString(fileName) > maxFileName || strings.ContainsFunc(fileName, unicode.IsControl):
		return Import{}, fmt.Errorf("%w: the file name must have 1 to %d printable characters", ErrInvalidInput, maxFileName)
	case size < minSize:
		return Import{}, ErrNotADemo
	case size > MaxSize:
		return Import{}, ErrTooLarge
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Import{}, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	// Otherwise parallel requests could pass the limit together.
	if err := q.LockUser(ctx, owner); err != nil {
		return Import{}, fmt.Errorf("lock user: %w", err)
	}
	count, err := q.CountUnfinishedDemos(ctx, owner)
	if err != nil {
		return Import{}, fmt.Errorf("count demos: %w", err)
	}
	if count >= MaxUnfinished {
		return Import{}, ErrTooMany
	}
	row, err := q.CreateDemo(ctx, dbgen.CreateDemoParams{OwnerID: owner, FileName: fileName, Size: size})
	if err != nil {
		return Import{}, fmt.Errorf("create demo: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Import{}, fmt.Errorf("commit: %w", err)
	}
	return toImport(row), nil
}

// List returns the demos of the owner, the newest first.
func (s *Service) List(ctx context.Context, owner uuid.UUID) ([]Import, error) {
	rows, err := s.q.ListDemos(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("list demos: %w", err)
	}
	imports := make([]Import, len(rows))
	for i, row := range rows {
		imports[i] = withResult(row.DemoImport, row.Map, row.Throws)
	}
	return imports, nil
}

// OwnedImport is a demo as the admins see it, with the name of its owner.
type OwnedImport struct {
	Import
	Owner string
}

// ListAll returns the demos of all users without their results, the newest first.
func (s *Service) ListAll(ctx context.Context) ([]OwnedImport, error) {
	rows, err := s.q.ListAllDemos(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all demos: %w", err)
	}
	imports := make([]OwnedImport, len(rows))
	for i, row := range rows {
		imports[i] = OwnedImport{Import: toImport(row.DemoImport), Owner: row.OwnerName}
	}
	return imports, nil
}

// Get returns a demo of the owner.
func (s *Service) Get(ctx context.Context, owner, id uuid.UUID) (Import, error) {
	row, err := s.q.GetDemo(ctx, dbgen.GetDemoParams{ID: id, OwnerID: owner})
	if errors.Is(err, pgx.ErrNoRows) {
		return Import{}, ErrNotFound
	}
	if err != nil {
		return Import{}, fmt.Errorf("get demo: %w", err)
	}
	return withResult(row.DemoImport, row.Map, row.Throws), nil
}

// Throw is a grenade throw of a demo, a candidate for a lineup.
type Throw struct {
	ID uuid.UUID
	demofile.Throw
	// ThrowLayer and TargetLayer are slugs of layers of the map.
	ThrowLayer, TargetLayer string
	// Match is the lineup of the library that the throw repeats, or nil if there is none.
	Match *Match
}

// Throws returns the throws of a demo of the owner in the order of the match. Their path
// is left out. They are compared with the lineups that are in the library now, and nothing of
// that is stored: only the owner of the demo learns that a lineup occurs in it.
func (s *Service) Throws(ctx context.Context, owner, id uuid.UUID) ([]Throw, error) {
	if _, err := s.Get(ctx, owner, id); err != nil {
		return nil, err
	}
	rows, err := s.q.ListDemoThrows(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list throws: %w", err)
	}
	known, err := s.q.ListLineupsOnMapOfDemo(ctx, dbgen.ListLineupsOnMapOfDemoParams{DemoID: id, ViewerID: owner})
	if err != nil {
		return nil, fmt.Errorf("list lineups: %w", err)
	}
	lineups := candidates(known)
	throws := make([]Throw, len(rows))
	for i, row := range rows {
		t := row.DemoThrow
		throws[i] = Throw{
			ID: t.ID, ThrowLayer: row.ThrowLayerSlug, TargetLayer: row.TargetLayerSlug,
			Throw: demofile.Throw{
				Round: int(t.Round), Tick: int(t.Tick), Player: t.Player, PlayerID: int(t.PlayerID.Int32),
				GrenadeType: t.GrenadeType, Side: t.Side, Technique: t.Technique, Strength: t.Strength,
				Position: demofile.Position{X: t.ThrowX, Y: t.ThrowY, Z: t.ThrowZ},
				Target:   demofile.Position{X: t.TargetX, Y: t.TargetY, Z: t.TargetZ},
				Pitch:    t.Pitch, Yaw: t.Yaw,
			},
		}
		throws[i].Match = findMatch(throws[i].Throw, row.ThrowLayerSlug, row.TargetLayerSlug, lineups)
	}
	return throws, nil
}

// AddPart stores the next part of a demo. With the last one the demo waits for its
// processing. A file that is not a demo is refused with its first part and forgotten.
func (s *Service) AddPart(ctx context.Context, owner, id uuid.UUID, offset int64, data []byte) (Import, error) {
	demo, err := s.Get(ctx, owner, id)
	if err != nil {
		return Import{}, err
	}
	size := int64(len(data))
	switch {
	case demo.Status != dbgen.DemoStatusUploading || demo.Received != offset:
		return Import{}, ErrWrongOffset
	case size == 0 || size > demo.Size-offset:
		return Import{}, fmt.Errorf("%w: the part is empty or longer than the rest of the demo", ErrInvalidInput)
	case offset == 0 && !bytes.HasPrefix(data, magic):
		if err := s.Delete(ctx, owner, id); err != nil {
			return Import{}, err
		}
		return Import{}, ErrNotADemo
	}

	// Before the row, which must not promise bytes that were not written.
	if err := s.files.WriteAt(id.String(), data, offset); err != nil {
		return Import{}, fmt.Errorf("store part: %w", err)
	}
	row, err := s.q.AddDemoPart(ctx, dbgen.AddDemoPartParams{PartSize: size, ID: id, OwnerID: owner, PartOffset: offset})
	if errors.Is(err, pgx.ErrNoRows) {
		return Import{}, ErrWrongOffset
	}
	if err != nil {
		return Import{}, fmt.Errorf("add part: %w", err)
	}
	if row.Status == dbgen.DemoStatusWaiting {
		select {
		case s.wake <- struct{}{}:
		default: // Run is going to look anyway
		}
	}
	return toImport(row), nil
}

// Delete forgets a demo of the owner, whatever its status is.
func (s *Service) Delete(ctx context.Context, owner, id uuid.UUID) error {
	deleted, err := s.q.DeleteDemo(ctx, dbgen.DeleteDemoParams{ID: id, OwnerID: owner})
	return s.deleted(ctx, id, deleted, err)
}

// DeleteAny forgets the demo of any user, for admins.
func (s *Service) DeleteAny(ctx context.Context, id uuid.UUID) error {
	deleted, err := s.q.DeleteAnyDemo(ctx, id)
	return s.deleted(ctx, id, deleted, err)
}

// deleted removes the file after the row was deleted.
func (s *Service) deleted(ctx context.Context, id uuid.UUID, deleted int64, err error) error {
	if err != nil {
		return fmt.Errorf("delete demo: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	s.removeFile(ctx, id.String())
	return nil
}

// removeFile deletes a file that is not needed anymore. A failure is only logged: the
// next cleanup tries it again.
func (s *Service) removeFile(ctx context.Context, name string) {
	if err := s.files.Remove(name); err != nil {
		slog.ErrorContext(ctx, "a demo file could not be removed", "file", name, "error", err)
	}
}

func toImport(row dbgen.DemoImport) Import {
	demo := Import{
		ID: row.ID, FileName: row.FileName, Size: row.Size, Received: row.Received,
		Status: row.Status, Problem: row.Problem.DemoProblem, CreatedAt: row.CreatedAt.Time,
	}
	if row.Rounds.Valid {
		demo.Rounds = new(int(row.Rounds.Int32))
	}
	return demo
}

func withResult(row dbgen.DemoImport, mapSlug string, throws int64) Import {
	demo := toImport(row)
	demo.Map, demo.Throws = mapSlug, int(throws)
	return demo
}

package demos_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
	"github.com/LuftigerLuca/granata/backend/internal/storage"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

var (
	alice   = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	bobby   = uuid.MustParse("00000000-0000-0000-0000-0000000000b2")
	errDisk = errors.New("disk failure")
)

// validDemo is accepted by the upload; its content does not matter to the fake processing.
var validDemo = "PBDEMS2\x00" + strings.Repeat("content ", 130)

var testThrow = demofile.Throw{
	Round: 3, Tick: 4000, Player: "s1mple", PlayerID: 7,
	GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT,
	Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthLeftClick,
	Position: demofile.Position{X: 1, Y: 2, Z: -100}, Target: demofile.Position{X: 4, Y: 5, Z: -600},
	Pitch: -12.5, Yaw: 90,
	Path: []demofile.Position{{X: 1, Y: 2, Z: -36}, {X: 4, Y: 5, Z: -600}},
}

// testRound is the round of testThrow: ten seconds in which a player goes downstairs and plants.
var testRound = demofile.Round{
	Number: 3, Start: 2880, FreezeEnd: 3840, End: 4480,
	Plant: &demofile.Plant{Tick: 4160, Position: demofile.Position{X: 640, Z: -600}},
	Players: []demofile.RoundPlayer{
		{ID: 7, Name: "s1mple", Side: dbgen.TeamSideT, Died: 4320, Carried: []demofile.Span{{From: 3840, To: 4160}}, Track: []demofile.TrackPoint{
			{Tick: 3840, Position: demofile.Position{X: 0, Z: -100}, Yaw: 90.4},
			{Tick: 4000, Position: demofile.Position{X: 320, Z: -100}, Yaw: 90},
			{Tick: 4160, Position: demofile.Position{X: 640, Z: -600}, Yaw: 90},
			{Tick: 4320, Position: demofile.Position{X: 640, Z: -600}, Yaw: 90},
		}},
		{ID: 8, Name: "ropz", Side: dbgen.TeamSideCt, Track: []demofile.TrackPoint{{Tick: 3840}}},
	},
}

// nothing finds no throws in any demo.
func nothing(context.Context, io.Reader) (demofile.Demo, error) {
	return demofile.Demo{Map: "de_nuke"}, nil
}

// oneThrow finds the same throw and the same round in every demo.
func oneThrow(context.Context, io.Reader) (demofile.Demo, error) {
	return demofile.Demo{Map: "de_nuke", Throws: []demofile.Throw{testThrow}, Rounds: []demofile.Round{testRound}}, nil
}

// testFiles is a real directory whose operations can fail.
type testFiles struct {
	*storage.Dir
	writeErr, namesErr, removeErr error
}

func (f *testFiles) WriteAt(name string, data []byte, offset int64) error {
	return errors.Join(f.writeErr, f.Dir.WriteAt(name, data, offset))
}

func (f *testFiles) Names() ([]string, error) {
	names, err := f.Dir.Names()
	return names, errors.Join(f.namesErr, err)
}

func (f *testFiles) Remove(name string) error {
	if f.removeErr != nil {
		return f.removeErr
	}
	return f.Dir.Remove(name)
}

func (f *testFiles) names(t *testing.T) []string {
	t.Helper()
	names, err := f.Dir.Names()
	if err != nil {
		t.Fatal(err)
	}
	return names
}

type fixture struct {
	*demos.Service
	pool  *pgxpool.Pool
	files *testFiles
}

// newFixture is a database with two users and an empty directory.
func newFixture(t *testing.T, process demos.Process) fixture {
	t.Helper()
	ctx := context.Background()
	pool, err := db.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	for id, name := range map[uuid.UUID]string{alice: "alice", bobby: "bobby"} {
		if _, err := pool.Exec(ctx, `INSERT INTO users (id, username, password_hash) VALUES ($1, $2, 'hash')`, id, name); err != nil {
			t.Fatal(err)
		}
	}
	dir, err := storage.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dir.Close() })
	files := &testFiles{Dir: dir}
	return fixture{demos.NewService(pool, files, process), pool, files}
}

func (f fixture) create(t *testing.T, content string) demos.Import {
	t.Helper()
	demo, err := f.Create(context.Background(), alice, "match.dem", int64(len(content)))
	if err != nil {
		t.Fatalf("Create() = %v", err)
	}
	return demo
}

// upload uploads a demo in one part, so that it waits.
func (f fixture) upload(t *testing.T, content string) uuid.UUID {
	t.Helper()
	demo := f.create(t, content)
	if _, err := f.AddPart(context.Background(), alice, demo.ID, 0, []byte(content)); err != nil {
		t.Fatalf("AddPart() = %v", err)
	}
	return demo.ID
}

func (f fixture) get(t *testing.T, id uuid.UUID) demos.Import {
	t.Helper()
	demo, err := f.Get(context.Background(), alice, id)
	if err != nil {
		t.Fatalf("Get() = %v", err)
	}
	return demo
}

func (f fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func TestADemoIsUploadedInPartsAndProcessed(t *testing.T) {
	ctx := context.Background()
	var processed string
	f := newFixture(t, func(_ context.Context, r io.Reader) (demofile.Demo, error) {
		data, err := io.ReadAll(r)
		processed = string(data)
		return demofile.Demo{Map: "de_nuke", Throws: []demofile.Throw{testThrow}}, err
	})

	demo, err := f.Create(ctx, alice, "  match.dem ", int64(len(validDemo)))
	if err != nil || demo.FileName != "match.dem" || demo.Size != int64(len(validDemo)) || demo.Received != 0 ||
		demo.Status != dbgen.DemoStatusUploading || time.Since(demo.CreatedAt).Abs() > time.Minute {
		t.Fatalf("Create() = %+v, %v", demo, err)
	}
	for offset := 0; offset < len(validDemo); offset += 400 {
		part := validDemo[offset:min(offset+400, len(validDemo))]
		demo, err = f.AddPart(ctx, alice, demo.ID, int64(offset), []byte(part))
		if err != nil || demo.Received != int64(offset+len(part)) {
			t.Fatalf("AddPart(%d) = %+v, %v", offset, demo, err)
		}
	}
	if demo.Status != dbgen.DemoStatusWaiting {
		t.Errorf("status after the last part = %s, want waiting", demo.Status)
	}

	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, demo.ID); got.Status != dbgen.DemoStatusDone || got.Problem != "" || got.Map != "nuke" || got.Throws != 1 {
		t.Errorf("after the processing = %+v, want done with one throw on Nuke", got)
	}
	if processed != validDemo {
		t.Errorf("processed %d bytes that differ from the %d uploaded ones", len(processed), len(validDemo))
	}
	if left := f.files.names(t); len(left) != 0 {
		t.Errorf("files after the processing = %v, want none", left)
	}
}

func TestCreateRefusesUnusableFiles(t *testing.T) {
	f := newFixture(t, nothing)
	for name, tc := range map[string]struct {
		fileName string
		size     int64
		want     error
	}{
		"no name":            {" ", 100, demos.ErrInvalidInput},
		"a long name":        {strings.Repeat("ä", 256), 100, demos.ErrInvalidInput},
		"control characters": {"a\x00b", 100, demos.ErrInvalidInput},
		"too small":          {"a.dem", 15, demos.ErrNotADemo},
		"too large":          {"a.dem", demos.MaxSize + 1, demos.ErrTooLarge},
	} {
		if _, err := f.Create(context.Background(), alice, tc.fileName, tc.size); !errors.Is(err, tc.want) {
			t.Errorf("%s: Create() = %v, want %v", name, err, tc.want)
		}
	}
	if _, err := f.Create(context.Background(), alice, strings.Repeat("ä", 255), demos.MaxSize); err != nil {
		t.Errorf("Create() at the limits = %v", err)
	}
}

func TestUnfinishedDemosAreLimited(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)

	// Also for parallel requests.
	var wg sync.WaitGroup
	results := make([]error, 8)
	for i := range results {
		wg.Go(func() { _, results[i] = f.Create(ctx, alice, "a.dem", 100) })
	}
	wg.Wait()
	refused := 0
	for _, err := range results {
		if errors.Is(err, demos.ErrTooMany) {
			refused++
		} else if err != nil {
			t.Errorf("Create() = %v", err)
		}
	}
	if refused != len(results)-demos.MaxUnfinished {
		t.Errorf("%d of %d were refused, want all but %d", refused, len(results), demos.MaxUnfinished)
	}

	if _, err := f.Create(ctx, bobby, "b.dem", 100); err != nil {
		t.Errorf("another user is limited as well: %v", err)
	}
	f.exec(t, `UPDATE demo_imports SET status = 'done'`)
	if _, err := f.Create(ctx, alice, "a.dem", 100); err != nil {
		t.Errorf("Create() after the others are done = %v", err)
	}
}

func TestPartsHaveToContinueTheUpload(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	demo := f.create(t, validDemo)
	add := func(offset int64, data string) error {
		_, err := f.AddPart(ctx, alice, demo.ID, offset, []byte(data))
		return err
	}

	for name, tc := range map[string]struct {
		offset int64
		data   string
		want   error
	}{
		"a gap":    {5, "x", demos.ErrWrongOffset},
		"empty":    {0, "", demos.ErrInvalidInput},
		"too long": {0, validDemo + "x", demos.ErrInvalidInput},
	} {
		if err := add(tc.offset, tc.data); !errors.Is(err, tc.want) {
			t.Errorf("%s: AddPart() = %v, want %v", name, err, tc.want)
		}
	}
	if err := add(0, validDemo[:100]); err != nil {
		t.Fatal(err)
	}
	if err := add(0, validDemo[:100]); !errors.Is(err, demos.ErrWrongOffset) {
		t.Errorf("the same part again: %v, want %v", err, demos.ErrWrongOffset)
	}
	if err := add(100, validDemo[100:]); err != nil {
		t.Fatal(err)
	}
	if err := add(int64(len(validDemo)), "x"); !errors.Is(err, demos.ErrWrongOffset) {
		t.Errorf("a part after the end: %v, want %v", err, demos.ErrWrongOffset)
	}
}

func TestTheSamePartInParallelCountsOnce(t *testing.T) {
	f := newFixture(t, nothing)
	demo := f.create(t, validDemo)

	var wg sync.WaitGroup
	results := make([]error, 6)
	for i := range results {
		wg.Go(func() {
			_, results[i] = f.AddPart(context.Background(), alice, demo.ID, 0, []byte(validDemo[:100]))
		})
	}
	wg.Wait()
	stored := 0
	for _, err := range results {
		if err == nil {
			stored++
		} else if !errors.Is(err, demos.ErrWrongOffset) {
			t.Errorf("AddPart() = %v", err)
		}
	}
	if got := f.get(t, demo.ID).Received; stored != 1 || got != 100 {
		t.Errorf("%d parts were stored and %d bytes received, want 1 and 100", stored, got)
	}
}

func TestAPartThatOvertakesAnotherIsRefused(t *testing.T) {
	f := newFixture(t, nothing)
	demo := f.create(t, validDemo)
	// Another request adds a part while this one is writing.
	overtaking := demos.NewService(f.pool, overtaken{f.files, func() {
		f.exec(t, `UPDATE demo_imports SET received = 100`)
	}}, nothing)

	if _, err := overtaking.AddPart(context.Background(), alice, demo.ID, 0, []byte(validDemo[:100])); !errors.Is(err, demos.ErrWrongOffset) {
		t.Errorf("AddPart() = %v, want %v", err, demos.ErrWrongOffset)
	}
}

type overtaken struct {
	*testFiles
	during func()
}

func (o overtaken) WriteAt(name string, data []byte, offset int64) error {
	o.during()
	return o.testFiles.WriteAt(name, data, offset)
}

func TestAFileThatIsNoDemoIsForgotten(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	demo := f.create(t, strings.Repeat("x", 100))

	if _, err := f.AddPart(ctx, alice, demo.ID, 0, []byte(strings.Repeat("x", 100))); !errors.Is(err, demos.ErrNotADemo) {
		t.Errorf("AddPart() = %v, want %v", err, demos.ErrNotADemo)
	}
	if _, err := f.Get(ctx, alice, demo.ID); !errors.Is(err, demos.ErrNotFound) {
		t.Errorf("Get() = %v, want %v", err, demos.ErrNotFound)
	}
}

func TestAPartThatCannotBeWrittenDoesNotCount(t *testing.T) {
	f := newFixture(t, nothing)
	demo := f.create(t, validDemo)
	f.files.writeErr = errDisk

	if _, err := f.AddPart(context.Background(), alice, demo.ID, 0, []byte(validDemo)); !errors.Is(err, errDisk) {
		t.Errorf("AddPart() = %v, want %v", err, errDisk)
	}
	if got := f.get(t, demo.ID); got.Received != 0 || got.Status != dbgen.DemoStatusUploading {
		t.Errorf("after the failure = %+v, want nothing received", got)
	}
}

func TestDemosBelongToTheirOwner(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	demo := f.create(t, validDemo)

	_, getErr := f.Get(ctx, bobby, demo.ID)
	_, partErr := f.AddPart(ctx, bobby, demo.ID, 0, []byte(validDemo))
	for name, err := range map[string]error{"Get": getErr, "AddPart": partErr, "Delete": f.Delete(ctx, bobby, demo.ID)} {
		if !errors.Is(err, demos.ErrNotFound) {
			t.Errorf("%s() by another user = %v, want %v", name, err, demos.ErrNotFound)
		}
	}
	if list, err := f.List(ctx, bobby); err != nil || len(list) != 0 {
		t.Errorf("List() of another user = %v, %v", list, err)
	}
}

func TestListShowsTheNewestFirst(t *testing.T) {
	f := newFixture(t, nothing)
	first, second := f.create(t, validDemo), f.create(t, validDemo)
	f.exec(t, `UPDATE demo_imports SET created_at = now() - interval '1 hour' WHERE id = $1`, first.ID)

	list, err := f.List(context.Background(), alice)
	if err != nil || len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Errorf("List() = %+v, %v", list, err)
	}
}

func TestDeleteAlsoRemovesTheFile(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	id := f.upload(t, validDemo)
	if got := f.files.names(t); !slices.Equal(got, []string{id.String()}) {
		t.Fatalf("files = %v, want the demo", got)
	}
	if err := f.Delete(ctx, alice, id); err != nil {
		t.Fatal(err)
	}
	if got := f.files.names(t); len(got) != 0 {
		t.Errorf("files after deleting = %v", got)
	}
	if err := f.Delete(ctx, alice, id); !errors.Is(err, demos.ErrNotFound) {
		t.Errorf("Delete() again = %v, want %v", err, demos.ErrNotFound)
	}
}

func TestDatabaseFailuresSurface(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, oneThrow)
	content := []byte(validDemo)
	done := f.upload(t, validDemo)
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	notADemo := []byte(strings.Repeat("x", len(content)))

	for name, op := range map[string]func(s *demos.Service) error{
		"create": func(s *demos.Service) error {
			f.exec(t, `DELETE FROM demo_imports WHERE id <> $1`, done)
			_, err := s.Create(ctx, alice, "a.dem", 100)
			return err
		},
		"list": func(s *demos.Service) error { _, err := s.List(ctx, alice); return err },
		"list the throws": func(s *demos.Service) error {
			f.exec(t, `DELETE FROM demo_imports WHERE id <> $1`, done)
			_, err := s.Throws(ctx, alice, f.create(t, validDemo).ID)
			return err
		},
		"list the rounds": func(s *demos.Service) error { _, err := s.Rounds(ctx, alice, done); return err },
		"get a round":     func(s *demos.Service) error { _, err := s.Round(ctx, alice, done, 3); return err },
		"add a part": func(s *demos.Service) error {
			f.exec(t, `DELETE FROM demo_imports WHERE id <> $1`, done)
			_, err := s.AddPart(ctx, alice, f.create(t, validDemo).ID, 0, content)
			return err
		},
		"refuse a file": func(s *demos.Service) error {
			f.exec(t, `DELETE FROM demo_imports WHERE id <> $1`, done)
			_, err := s.AddPart(ctx, alice, f.create(t, validDemo).ID, 0, notADemo)
			if errors.Is(err, demos.ErrNotADemo) {
				return nil
			}
			return err
		},
		"process": func(s *demos.Service) error {
			f.exec(t, `DELETE FROM demo_imports WHERE id <> $1`, done)
			f.upload(t, validDemo)
			return s.ProcessWaiting(ctx)
		},
	} {
		t.Run(name, func(t *testing.T) {
			testutil.SweepDBFaults(t, f.pool, func(db *testutil.FaultDB) error {
				return op(demos.NewService(db, f.files, oneThrow))
			})
		})
	}
}

func TestAdminsSeeAndDeleteAllDemos(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	first := f.create(t, validDemo)
	if _, err := f.AddPart(ctx, alice, first.ID, 0, []byte(validDemo[:100])); err != nil {
		t.Fatal(err)
	}
	second, err := f.Create(ctx, bobby, "bobby.dem", 100)
	if err != nil {
		t.Fatal(err)
	}

	list, err := f.ListAll(ctx)
	if err != nil || len(list) != 2 || list[0].ID != second.ID || list[0].Owner != "bobby" || list[1].ID != first.ID || list[1].Owner != "alice" {
		t.Fatalf("ListAll() = %+v, %v, want both, the newest first", list, err)
	}
	if err := f.DeleteAny(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if files := f.files.names(t); len(files) != 0 {
		t.Errorf("files = %v, want none", files)
	}
	if err := f.DeleteAny(ctx, first.ID); !errors.Is(err, demos.ErrNotFound) {
		t.Errorf("DeleteAny() again = %v, want ErrNotFound", err)
	}
	testutil.SweepDBFaults(t, f.pool, func(db *testutil.FaultDB) error {
		svc := demos.NewService(db, f.files, nothing)
		_, err := svc.ListAll(ctx)
		if err != nil {
			return err
		}
		return svc.DeleteAny(ctx, second.ID)
	})
}

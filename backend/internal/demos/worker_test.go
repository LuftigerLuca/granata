package demos_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
)

func TestTheOutcomeOfTheProcessing(t *testing.T) {
	nuke := func(throws int, err error) demos.Process {
		return func(context.Context, io.Reader) (demofile.Demo, error) {
			return demofile.Demo{Map: "de_nuke", Throws: slices.Repeat([]demofile.Throw{testThrow}, throws)}, err
		}
	}
	for name, tc := range map[string]struct {
		process demos.Process
		status  dbgen.DemoStatus
		problem dbgen.DemoProblem
		throws  int
	}{
		"throws":                   {nuke(2, nil), dbgen.DemoStatusDone, "", 2},
		"no throws":                {nuke(0, nil), dbgen.DemoStatusDone, "", 0},
		"incomplete":               {nuke(0, demofile.ErrIncomplete), dbgen.DemoStatusFailed, dbgen.DemoProblemIncomplete, 0},
		"incomplete, after throws": {nuke(1, demofile.ErrIncomplete), dbgen.DemoStatusDone, dbgen.DemoProblemIncomplete, 1},
		"incomplete, after a round": {func(context.Context, io.Reader) (demofile.Demo, error) {
			return demofile.Demo{Map: "de_nuke", Rounds: []demofile.Round{testRound}}, demofile.ErrIncomplete
		}, dbgen.DemoStatusDone, dbgen.DemoProblemIncomplete, 0},
		"damaged":                  {nuke(0, demofile.ErrDamaged), dbgen.DemoStatusFailed, dbgen.DemoProblemDamaged, 0},
		"damaged, after throws":    {nuke(1, demofile.ErrDamaged), dbgen.DemoStatusDone, dbgen.DemoProblemDamaged, 1},
		"unexpected, after throws": {nuke(1, errDisk), dbgen.DemoStatusFailed, dbgen.DemoProblemInternal, 0},
		"a panic":                  {func(context.Context, io.Reader) (demofile.Demo, error) { panic("boom") }, dbgen.DemoStatusFailed, dbgen.DemoProblemInternal, 0},
		"an unknown map": {func(context.Context, io.Reader) (demofile.Demo, error) {
			return demofile.Demo{Map: "aim_redline", Throws: []demofile.Throw{testThrow}}, nil
		}, dbgen.DemoStatusFailed, dbgen.DemoProblemUnknownMap, 0},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, tc.process)
			id := f.upload(t, validDemo)
			if err := f.ProcessWaiting(context.Background()); err != nil {
				t.Fatal(err)
			}
			wantMap := ""
			if tc.status == dbgen.DemoStatusDone {
				wantMap = "nuke"
			}
			if got := f.get(t, id); got.Status != tc.status || got.Problem != tc.problem || got.Throws != tc.throws || got.Map != wantMap {
				t.Errorf("demo = %+v, want %s with the problem %q and %d throws", got, tc.status, tc.problem, tc.throws)
			}
			if left := f.files.names(t); len(left) != 0 {
				t.Errorf("files = %v, want none", left)
			}
		})
	}
}

func TestThrowsAreStoredWithTheLayersOfTheMap(t *testing.T) {
	f := newFixture(t, oneThrow)
	id := f.upload(t, validDemo)
	if err := f.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}

	var got demofile.Throw
	var path []float64
	var demo uuid.UUID
	var throwLayer, targetLayer string
	if err := f.pool.QueryRow(context.Background(), `
		SELECT demo_id, round, tick, player, player_id, grenade_type, side, technique, strength,
			throw_x, throw_y, throw_z, target_x, target_y, target_z, pitch, yaw, path, a.slug, b.slug
		FROM demo_throws JOIN map_layers a ON a.id = throw_layer_id JOIN map_layers b ON b.id = target_layer_id`).Scan(
		&demo, &got.Round, &got.Tick, &got.Player, &got.PlayerID, &got.GrenadeType, &got.Side, &got.Technique, &got.Strength,
		&got.Position.X, &got.Position.Y, &got.Position.Z, &got.Target.X, &got.Target.Y, &got.Target.Z,
		&got.Pitch, &got.Yaw, &path, &throwLayer, &targetLayer); err != nil {
		t.Fatal(err)
	}
	got.Path = testThrow.Path
	if demo != id || !reflect.DeepEqual(got, testThrow) || !slices.Equal(path, []float64{1, 2, -36, 4, 5, -600}) {
		t.Errorf("stored %+v with the path %v for %v, want %+v", got, path, demo, testThrow)
	}
	if throwLayer != "default" || targetLayer != "lower" {
		t.Errorf("layers = %s, %s, want default, lower", throwLayer, targetLayer)
	}
}

func TestADemoThatIsDeletedWhileItRunsLeavesNothing(t *testing.T) {
	var f fixture
	f = newFixture(t, func(ctx context.Context, r io.Reader) (demofile.Demo, error) {
		f.exec(t, `DELETE FROM demo_imports`)
		return oneThrow(ctx, r)
	})
	f.upload(t, validDemo)
	if err := f.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	var throws int
	if err := f.pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM demo_throws) + (SELECT count(*) FROM demo_rounds)`).Scan(&throws); err != nil || throws != 0 {
		t.Errorf("%d throws and rounds are left, %v", throws, err)
	}
}

func TestAMissingFileFailsTheDemo(t *testing.T) {
	f := newFixture(t, nothing)
	id := f.upload(t, validDemo)
	if err := f.files.Dir.Remove(id.String()); err != nil {
		t.Fatal(err)
	}
	if err := f.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, id); got.Problem != dbgen.DemoProblemInternal {
		t.Errorf("demo = %+v, want an internal problem", got)
	}
}

func TestDemosAreProcessedInTheOrderOfTheirArrival(t *testing.T) {
	var order []string
	f := newFixture(t, func(ctx context.Context, r io.Reader) (demofile.Demo, error) {
		data, _ := io.ReadAll(r)
		order = append(order, string(data[len(data)-1:]))
		return nothing(ctx, r)
	})
	for _, name := range []string{"1", "2", "3"} {
		f.upload(t, validDemo+name)
	}
	if err := f.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(order, []string{"1", "2", "3"}) {
		t.Errorf("order = %v", order)
	}
}

func TestADemoSurvivesTheStopOfTheServer(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	f := newFixture(t, func(ctx context.Context, _ io.Reader) (demofile.Demo, error) {
		stop() // in the middle of the processing
		return demofile.Demo{}, ctx.Err()
	})
	id := f.upload(t, validDemo)
	if err := f.ProcessWaiting(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("ProcessWaiting() = %v, want %v", err, context.Canceled)
	}
	if got := f.get(t, id); got.Status != dbgen.DemoStatusRunning {
		t.Fatalf("status after the stop = %s, want running", got.Status)
	}

	restarted := demos.NewService(f.pool, f.files, nothing)
	if err := restarted.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, id); got.Status != dbgen.DemoStatusDone {
		t.Errorf("status after the restart = %s, want done", got.Status)
	}
}

func TestADemoThatNeverEndsIsGivenUp(t *testing.T) {
	f := newFixture(t, nothing)
	id := f.upload(t, validDemo)
	f.exec(t, `UPDATE demo_imports SET status = 'running', attempts = 3`)

	if err := f.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, id); got.Status != dbgen.DemoStatusFailed || got.Problem != dbgen.DemoProblemInternal {
		t.Errorf("demo = %+v, want failed", got)
	}
}

func TestLeftoversAreCleanedUp(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, nothing)
	abandoned, active := f.create(t, validDemo), f.create(t, validDemo)
	for _, demo := range []demos.Import{abandoned, active} {
		if _, err := f.AddPart(ctx, alice, demo.ID, 0, []byte(validDemo[:100])); err != nil {
			t.Fatal(err)
		}
	}
	f.exec(t, `UPDATE demo_imports SET updated_at = now() - interval '25 hours' WHERE id = $1`, abandoned.ID)
	if err := f.files.WriteAt(uuid.NewString(), []byte("leftover"), 0); err != nil {
		t.Fatal(err)
	}

	// A file that cannot be removed does not stop the work; the next run tries it again.
	f.files.removeErr = errDisk
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.files.names(t); len(got) != 3 {
		t.Fatalf("files = %v, want all three", got)
	}
	f.files.removeErr = nil
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.files.names(t); !slices.Equal(got, []string{active.ID.String()}) {
		t.Errorf("files = %v, want only the active upload", got)
	}
	if _, err := f.Get(ctx, alice, abandoned.ID); !errors.Is(err, demos.ErrNotFound) {
		t.Errorf("the abandoned upload: %v, want %v", err, demos.ErrNotFound)
	}
}

func TestRunProcessesDemosAsTheyArrive(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	f := newFixture(t, nothing)
	f.files.namesErr = errDisk // the first round fails, which must not end Run
	started := f.upload(t, validDemo)

	done := make(chan struct{})
	go func() {
		defer close(done)
		f.Run(ctx)
	}()
	time.Sleep(100 * time.Millisecond)
	if got := f.get(t, started); got.Status != dbgen.DemoStatusWaiting {
		t.Errorf("status while the disk fails = %s, want waiting", got.Status)
	}
	stop()
	<-done

	f.files.namesErr = nil
	ctx, stop = context.WithCancel(context.Background())
	done = make(chan struct{})
	go func() {
		defer close(done)
		f.Run(ctx)
	}()
	waitFor := func(id uuid.UUID) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); f.get(t, id).Status != dbgen.DemoStatusDone; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("the demo is still %s", f.get(t, id).Status)
			}
		}
	}
	waitFor(started)
	waitFor(f.upload(t, validDemo)) // wakes Run up
	waitFor(f.upload(t, validDemo))
	stop()
	<-done
}

func TestThrowsOfADemo(t *testing.T) {
	ctx := context.Background()
	first, second := testThrow, testThrow
	first.Tick, first.Player = 100, "ropz"
	f := newFixture(t, func(context.Context, io.Reader) (demofile.Demo, error) {
		return demofile.Demo{Map: "de_nuke", Throws: []demofile.Throw{second, first}}, nil
	})
	id := f.upload(t, validDemo)
	if got, err := f.Throws(ctx, alice, id); err != nil || len(got) != 0 {
		t.Errorf("Throws() of a waiting demo = %v, %v, want none", got, err)
	}
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}

	got, err := f.Throws(ctx, alice, id)
	if err != nil || len(got) != 2 {
		t.Fatalf("Throws() = %v, %v, want two", got, err)
	}
	first.Path, second.Path = nil, nil
	for i, want := range []demofile.Throw{first, second} {
		if !reflect.DeepEqual(got[i].Throw, want) || got[i].ID == uuid.Nil || got[i].ThrowLayer != "default" || got[i].TargetLayer != "lower" {
			t.Errorf("throw %d = %+v, want %+v from default to lower", i, got[i], want)
		}
	}
	if _, err := f.Throws(ctx, bobby, id); !errors.Is(err, demos.ErrNotFound) {
		t.Errorf("Throws() for another user = %v, want %v", err, demos.ErrNotFound)
	}
}

func TestThrowsAreComparedWithTheLibrary(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t, oneThrow)
	id := f.upload(t, validDemo)
	if err := f.ProcessWaiting(ctx); err != nil {
		t.Fatal(err)
	}
	match := func() *demos.Match {
		t.Helper()
		throws, err := f.Throws(ctx, alice, id)
		if err != nil || len(throws) != 1 {
			t.Fatalf("Throws() = %v, %v, want one", throws, err)
		}
		return throws[0].Match
	}
	// store adds the lineup of testThrow, days after the first one.
	store := func(owner uuid.UUID, mapSlug, title string, days int) {
		t.Helper()
		f.exec(t, `INSERT INTO lineups (owner_id, map_id, throw_layer_id, target_layer_id, title, grenade_type, side, technique, strength,
			throw_x, throw_y, target_x, target_y, pitch, yaw, created_at)
			SELECT $1, m.id, a.id, b.id, $3, 'smoke', 't', 'jump', 'left_click', 1, 2, 4, 105, -12.5, 90, now() + make_interval(days => $4)
			FROM maps m JOIN map_layers a ON a.map_id = m.id AND a.slug = 'default' JOIN map_layers b ON b.map_id = m.id
			WHERE m.slug = $2 ORDER BY b.slug = 'lower' DESC LIMIT 1`, owner, mapSlug, title, days)
	}

	store(alice, "mirage", "on another map", 0)
	if got := match(); got != nil {
		t.Errorf("match without lineups on the map = %+v", got)
	}

	// Lineups that are stored after the import count as well, those of everybody.
	store(bobby, "nuke", "newer", 2)
	store(bobby, "nuke", "older", 1)
	got := match()
	if got == nil || got.Title != "older" || !got.Hit || got.Distance != 100 || got.OtherLevel || got.LineupID == uuid.Nil {
		t.Errorf("match = %+v, want a hit of the older one", got)
	}
	store(alice, "nuke", "own", 3)
	if got := match(); got == nil || got.Title != "own" {
		t.Errorf("match = %+v, want the own one", got)
	}
	if got, err := f.Round(ctx, alice, id, 3); err != nil || len(got.Throws) != 1 || got.Throws[0].Match == nil || got.Throws[0].Match.Title != "own" {
		t.Errorf("Round() = %+v, %v, want the match of its throw", got, err)
	}

	f.exec(t, `UPDATE lineups SET yaw = 0`)
	if got := match(); got != nil {
		t.Errorf("match after a change of the lineups = %+v", got)
	}
	f.exec(t, `UPDATE lineups SET yaw = 90`)
	f.exec(t, `UPDATE maps SET active = false WHERE slug = 'nuke'`)
	if got := match(); got != nil {
		t.Errorf("match on an inactive map = %+v", got)
	}
}

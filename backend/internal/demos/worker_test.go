package demos_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demos"
)

func TestFailuresAreRecordedWithTheirReason(t *testing.T) {
	for name, tc := range map[string]struct {
		process func(io.Reader) error
		want    dbgen.DemoProblem
	}{
		"incomplete": {func(io.Reader) error { return demos.ErrIncomplete }, dbgen.DemoProblemIncomplete},
		"damaged":    {func(io.Reader) error { return demos.ErrDamaged }, dbgen.DemoProblemDamaged},
		"unexpected": {func(io.Reader) error { return errDisk }, dbgen.DemoProblemInternal},
		"a panic":    {func(io.Reader) error { panic("boom") }, dbgen.DemoProblemInternal},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, tc.process)
			id := f.upload(t, validDemo)
			if err := f.ProcessWaiting(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := f.get(t, id); got.Status != dbgen.DemoStatusFailed || got.Problem != tc.want {
				t.Errorf("status = %s, problem = %s, want failed, %s", got.Status, got.Problem, tc.want)
			}
			if left := f.files.names(t); len(left) != 0 {
				t.Errorf("files = %v, want none", left)
			}
		})
	}
}

func TestAMissingFileFailsTheDemo(t *testing.T) {
	f := newFixture(t, demos.Check)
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
	f := newFixture(t, func(r io.Reader) error {
		data, err := io.ReadAll(r)
		order = append(order, string(data[len(data)-1:]))
		return err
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
	f := newFixture(t, func(r io.Reader) error {
		stop() // in the middle of the processing
		_, err := io.ReadAll(r)
		return err
	})
	id := f.upload(t, validDemo)
	if err := f.ProcessWaiting(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("ProcessWaiting() = %v, want %v", err, context.Canceled)
	}
	if got := f.get(t, id); got.Status != dbgen.DemoStatusRunning {
		t.Fatalf("status after the stop = %s, want running", got.Status)
	}

	restarted := demos.NewService(f.pool, f.files, demos.Check)
	if err := restarted.ProcessWaiting(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, id); got.Status != dbgen.DemoStatusDone {
		t.Errorf("status after the restart = %s, want done", got.Status)
	}
}

func TestADemoThatNeverEndsIsGivenUp(t *testing.T) {
	f := newFixture(t, demos.Check)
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
	f := newFixture(t, demos.Check)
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
	f := newFixture(t, demos.Check)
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

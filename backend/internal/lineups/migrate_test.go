package lineups_test

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"slices"
	"testing"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

// oldFiles is the storage before the migration.
type oldFiles map[string]string

func (f oldFiles) Read(name string) ([]byte, error) {
	data, ok := f[name]
	if !ok {
		return nil, fs.ErrNotExist
	}
	if data == "" {
		return nil, errDisk
	}
	return []byte(data), nil
}

// newStorage is the storage after it. afterWrite runs when a file arrived.
type newStorage struct {
	*fakeFiles
	existsErr  error
	afterWrite func()
}

func (f newStorage) Exists(_ context.Context, name string) (bool, error) {
	_, ok := f.files[name]
	return ok, f.existsErr
}

func (f newStorage) Write(ctx context.Context, name string, data []byte) error {
	defer f.afterWrite()
	return f.fakeFiles.Write(ctx, name, data)
}

func TestMigrateMediaCopiesWhatIsNotThereYet(t *testing.T) {
	svc, files, pool, lineup := mediaFixture(t)
	ctx := context.Background()
	for _, data := range []string{"one", "two", "three"} {
		mustAdd(t, svc, lineup.ID, data)
	}
	names := slices.Sorted(maps.Keys(files.files))
	old := oldFiles{"unknown": "not in the database"}
	maps.Copy(old, files.files)
	delete(old, names[2])
	before := maps.Clone(old)
	to := newStorage{fakeFiles: newFakeFiles(), afterWrite: func() {}}
	to.files[names[0]] = "already there"

	got, err := lineups.MigrateMedia(ctx, pool, old, to)
	if err != nil || got.Copied != 1 || got.Skipped != 1 || !slices.Equal(got.Missing, names[2:]) {
		t.Errorf("MigrateMedia() = %+v, %v", got, err)
	}
	want := map[string]string{names[0]: "already there", names[1]: old[names[1]]}
	if !maps.Equal(to.files, want) || !maps.Equal(old, before) {
		t.Errorf("new = %v, want %v; old = %v, want it unchanged", to.files, want, old)
	}

	got, err = lineups.MigrateMedia(ctx, pool, old, to)
	if err != nil || got.Copied != 0 || got.Skipped != 2 || !maps.Equal(to.files, want) {
		t.Errorf("the second MigrateMedia() = %+v, %v", got, err)
	}
}

func TestMigrateMediaLeavesNoFileOfADeletedScreenshot(t *testing.T) {
	svc, files, pool, lineup := mediaFixture(t)
	ctx := context.Background()
	media := mustAdd(t, svc, lineup.ID, "one")
	old := oldFiles(maps.Clone(files.files))
	to := newStorage{fakeFiles: newFakeFiles(), afterWrite: func() {
		if err := svc.DeleteMedia(ctx, member(alice), lineup.ID, media.ID); err != nil {
			t.Error(err)
		}
	}}

	got, err := lineups.MigrateMedia(ctx, pool, old, to)
	if err != nil || got.Copied != 0 || len(to.files) != 0 {
		t.Errorf("MigrateMedia() = %+v, %v with the files %v, want none", got, err, to.files)
	}

	media = mustAdd(t, svc, lineup.ID, "two")
	old = maps.Clone(files.files)
	to.removeErr = errDisk
	if _, err := lineups.MigrateMedia(ctx, pool, old, to); !errors.Is(err, errDisk) {
		t.Errorf("a file that stays = %v, want its error", err)
	}
}

func TestMigrateMediaStopsAtAFailure(t *testing.T) {
	svc, files, pool, lineup := mediaFixture(t)
	mustAdd(t, svc, lineup.ID, "one")
	old := oldFiles(maps.Clone(files.files))
	broken := oldFiles{}
	for name := range old {
		broken[name] = ""
	}
	fresh := func() newStorage { return newStorage{fakeFiles: newFakeFiles(), afterWrite: func() {}} }
	noWrite, noExists := fresh(), fresh()
	noWrite.writeErr, noExists.existsErr = errDisk, errDisk

	for name, tc := range map[string]struct {
		from oldFiles
		to   newStorage
	}{
		"reading":  {broken, fresh()},
		"writing":  {old, noWrite},
		"checking": {old, noExists},
	} {
		if got, err := lineups.MigrateMedia(context.Background(), pool, tc.from, tc.to); !errors.Is(err, errDisk) || got.Copied != 0 {
			t.Errorf("%s fails: MigrateMedia() = %+v, %v", name, got, err)
		}
	}
	testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
		_, err := lineups.MigrateMedia(context.Background(), db, old, fresh())
		return err
	})
}

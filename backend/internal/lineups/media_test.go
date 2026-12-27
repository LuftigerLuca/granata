package lineups_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

var (
	picture    = []byte("picture")
	errNoFile  = errors.New("no such file")
	errDisk    = errors.New("disk failure")
	errPicture = errors.New("not a picture")
)

// fakeFiles keeps files in memory and can fail.
type fakeFiles struct {
	files               map[string]string
	writeErr, removeErr error
}

func newFakeFiles() *fakeFiles { return &fakeFiles{files: map[string]string{}} }

func (f *fakeFiles) Write(name string, data []byte) error {
	f.files[name] = string(data) // a failed write can leave a part behind
	return f.writeErr
}

func (f *fakeFiles) Read(name string) ([]byte, error) {
	data, ok := f.files[name]
	if !ok {
		return nil, errNoFile
	}
	return []byte(data), nil
}

func (f *fakeFiles) Remove(name string) error {
	if f.removeErr == nil {
		delete(f.files, name)
	}
	return f.removeErr
}

// lockedFiles makes fakeFiles safe for parallel uploads.
type lockedFiles struct {
	*fakeFiles
	mu sync.Mutex
}

func (f *lockedFiles) Write(name string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fakeFiles.Write(name, data)
}

func (f *lockedFiles) Remove(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fakeFiles.Remove(name)
}

// newService returns a service whose normalization only marks the data.
func newService(db lineups.DB, files lineups.Files) *lineups.Service {
	return lineups.NewService(db, files, func(data []byte) ([]byte, error) {
		if len(data) == 0 {
			return nil, errPicture
		}
		return append([]byte("normalized "), data...), nil
	})
}

func mediaFixture(t *testing.T) (*lineups.Service, *fakeFiles, *pgxpool.Pool, lineups.Lineup) {
	t.Helper()
	_, pool := fixture(t)
	files := newFakeFiles()
	svc := newService(pool, files)
	return svc, files, pool, mustCreate(t, svc, alice, valid())
}

func mustAdd(t *testing.T, svc *lineups.Service, lineup uuid.UUID, data string) lineups.Media {
	t.Helper()
	m, err := svc.AddMedia(context.Background(), member(alice), lineup, []byte(data))
	if err != nil {
		t.Fatalf("AddMedia() = %v", err)
	}
	return m
}

func TestMediaAreStoredNormalizedAndListedInOrder(t *testing.T) {
	svc, files, _, lineup := mediaFixture(t)
	ctx := context.Background()
	other := mustCreate(t, svc, alice, valid())

	first := mustAdd(t, svc, lineup.ID, "one")
	second := mustAdd(t, svc, lineup.ID, "two")
	want := []lineups.Media{first, second}

	if data, err := svc.ReadMedia(ctx, lineup.ID, second.ID); err != nil || string(data) != "normalized two" {
		t.Errorf("ReadMedia() = %q, %v", data, err)
	}
	if got, err := svc.Get(ctx, member(alice), lineup.ID); err != nil || !slices.Equal(got.Media, want) {
		t.Errorf("Get().Media = %v, %v, want %v", got.Media, err, want)
	}
	if got, err := svc.Update(ctx, member(alice), lineup.ID, valid()); err != nil || !slices.Equal(got.Media, want) {
		t.Errorf("Update().Media = %v, %v, want them kept", got.Media, err)
	}
	list, err := svc.List(ctx, member(alice), everything)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range list.Lineups {
		if l.ID == lineup.ID && !slices.Equal(l.Media, want) || l.ID == other.ID && len(l.Media) != 0 {
			t.Errorf("List(): lineup %v has media %v", l.ID, l.Media)
		}
	}
	if len(files.files) != 2 {
		t.Errorf("files = %v, want one for each screenshot", files.files)
	}
}

func TestDeletingMediaRemovesTheFile(t *testing.T) {
	svc, files, _, lineup := mediaFixture(t)
	ctx := context.Background()
	first := mustAdd(t, svc, lineup.ID, "one")
	second := mustAdd(t, svc, lineup.ID, "two")

	if err := svc.DeleteMedia(ctx, member(alice), lineup.ID, first.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.ReadMedia(ctx, lineup.ID, first.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("ReadMedia() = %v, want ErrNotFound", err)
	}
	third := mustAdd(t, svc, lineup.ID, "three")
	if got, _ := svc.Get(ctx, member(alice), lineup.ID); !slices.Equal(got.Media, []lineups.Media{second, third}) {
		t.Errorf("media = %v, want the new one at the end", got.Media)
	}

	if err := svc.Delete(ctx, member(alice), lineup.ID); err != nil {
		t.Fatal(err)
	}
	if len(files.files) != 0 {
		t.Errorf("files after deleting the lineup = %v, want none", files.files)
	}
}

func TestMediaBelongToTheOwnerOfTheLineup(t *testing.T) {
	svc, files, _, lineup := mediaFixture(t)
	ctx := context.Background()
	media := mustAdd(t, svc, lineup.ID, "one")
	another := mustCreate(t, svc, alice, valid())

	if _, err := svc.AddMedia(ctx, member(bobby), lineup.ID, picture); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("AddMedia() to a foreign lineup = %v, want ErrNotFound", err)
	}
	if err := svc.DeleteMedia(ctx, member(bobby), lineup.ID, media.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("DeleteMedia() by another user = %v, want ErrNotFound", err)
	}
	for name, tc := range map[string]struct{ owner, lineup, media uuid.UUID }{
		"another lineup":      {alice, another.ID, media.ID},
		"an unknown image id": {alice, lineup.ID, uuid.New()},
	} {
		if _, err := svc.ReadMedia(ctx, tc.lineup, tc.media); !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("%s: ReadMedia() = %v, want ErrNotFound", name, err)
		}
		if err := svc.DeleteMedia(ctx, member(tc.owner), tc.lineup, tc.media); !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("%s: DeleteMedia() = %v, want ErrNotFound", name, err)
		}
	}
	if len(files.files) != 1 {
		t.Errorf("files = %v, want only the one of the owner", files.files)
	}
}

func TestTheNumberOfMediaIsLimited(t *testing.T) {
	_, files, pool, lineup := mediaFixture(t)
	svc := newService(pool, &lockedFiles{fakeFiles: files})

	// All at once: the limit must also hold for uploads that run in parallel.
	var wg sync.WaitGroup
	errs := make([]error, lineups.MaxMedia+3)
	for i := range errs {
		wg.Go(func() { _, errs[i] = svc.AddMedia(context.Background(), member(alice), lineup.ID, picture) })
	}
	wg.Wait()

	refused := 0
	for _, err := range errs {
		if errors.Is(err, lineups.ErrMediaLimit) {
			refused++
		} else if err != nil {
			t.Errorf("AddMedia() = %v", err)
		}
	}
	if refused != 3 || len(files.files) != lineups.MaxMedia {
		t.Errorf("refused = %d, files = %d, want 3 and %d", refused, len(files.files), lineups.MaxMedia)
	}
}

func TestAFailedUploadLeavesNothingBehind(t *testing.T) {
	svc, files, _, lineup := mediaFixture(t)
	ctx := context.Background()

	if _, err := svc.AddMedia(ctx, member(alice), lineup.ID, nil); !errors.Is(err, errPicture) {
		t.Errorf("AddMedia() of a bad image = %v, want the error of the normalization", err)
	}
	files.writeErr = errDisk
	if _, err := svc.AddMedia(ctx, member(alice), lineup.ID, picture); !errors.Is(err, errDisk) {
		t.Errorf("AddMedia() without disk = %v, want the error of the disk", err)
	}

	if got, _ := svc.Get(ctx, member(alice), lineup.ID); len(got.Media) != 0 || len(files.files) != 0 {
		t.Errorf("media = %v, files = %v, want nothing", got.Media, files.files)
	}
}

func TestFileProblemsAfterTheUpload(t *testing.T) {
	svc, files, _, lineup := mediaFixture(t)
	ctx := context.Background()
	media := mustAdd(t, svc, lineup.ID, "one")

	files.removeErr = errDisk
	if err := svc.DeleteMedia(ctx, member(alice), lineup.ID, media.ID); err != nil {
		t.Errorf("DeleteMedia() = %v, want nil: the screenshot is gone, only its file is left", err)
	}

	media = mustAdd(t, svc, lineup.ID, "two")
	clear(files.files)
	if _, err := svc.ReadMedia(ctx, lineup.ID, media.ID); !errors.Is(err, errNoFile) {
		t.Errorf("ReadMedia() of a lost file = %v, want the error of the storage", err)
	}
}

func TestFilesOfDeletedLineupsAreRemoved(t *testing.T) {
	svc, files, _, lineup := mediaFixture(t)
	mustAdd(t, svc, lineup.ID, "picture")
	var names []string
	for name := range files.files {
		names = append(names, name)
	}

	svc.RemoveFiles(context.Background(), names)

	if len(names) != 1 || len(files.files) != 0 {
		t.Errorf("files = %v, want none of %v", files.files, names)
	}
}

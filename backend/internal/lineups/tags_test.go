package lineups_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

func TestAdminsManageTags(t *testing.T) {
	ctx := context.Background()
	svc, pool := fixture(t)
	both, one := valid(), valid()
	both.Tags, one.Tags = []string{"exec", "execute"}, []string{"exec"}
	first, second := mustCreate(t, svc, alice, both), mustCreate(t, svc, bobby, one)
	list := func() map[string]lineups.TagUsage {
		t.Helper()
		tags, err := svc.AllTags(ctx)
		if err != nil {
			t.Fatal(err)
		}
		byName := make(map[string]lineups.TagUsage, len(tags))
		for _, tag := range tags {
			byName[tag.Name] = tag
		}
		return byName
	}
	tagsOf := func(l lineups.Lineup) []string {
		t.Helper()
		got, err := svc.Get(ctx, member(alice), l.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got.Tags
	}

	tags := list()
	exec, execute := tags["exec"], tags["execute"]
	if len(tags) != 2 || exec.Lineups != 2 || execute.Lineups != 1 {
		t.Fatalf("AllTags() = %+v", tags)
	}

	if err := svc.RenameTag(ctx, exec.ID, " Rush ", false); err != nil {
		t.Fatal(err)
	}
	if got := tagsOf(second); !slices.Equal(got, []string{"rush"}) {
		t.Errorf("tags after renaming = %v", got)
	}
	if err := svc.RenameTag(ctx, exec.ID, "rush", false); err != nil {
		t.Errorf("RenameTag() to its own name = %v, want nil", err)
	}

	if err := svc.RenameTag(ctx, exec.ID, "execute", false); !errors.Is(err, lineups.ErrTagExists) {
		t.Errorf("RenameTag() to another tag = %v, want ErrTagExists", err)
	}
	if err := svc.RenameTag(ctx, exec.ID, "execute", true); err != nil {
		t.Fatal(err)
	}
	for _, l := range []lineups.Lineup{first, second} {
		if got := tagsOf(l); !slices.Equal(got, []string{"execute"}) {
			t.Errorf("tags after merging = %v", got)
		}
	}
	if tags = list(); len(tags) != 1 || tags["execute"].Lineups != 2 || tags["execute"].ID != execute.ID {
		t.Errorf("AllTags() after merging = %+v", tags)
	}

	if err := svc.DeleteTag(ctx, execute.ID); err != nil {
		t.Fatal(err)
	}
	if got := tagsOf(first); len(got) != 0 {
		t.Errorf("tags after deleting = %v", got)
	}
	if err := svc.DeleteTag(ctx, execute.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("DeleteTag() again = %v, want ErrNotFound", err)
	}
	if err := svc.RenameTag(ctx, uuid.New(), "new", true); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("RenameTag() of an unknown tag = %v, want ErrNotFound", err)
	}
	if err := svc.RenameTag(ctx, execute.ID, "-", true); !errors.Is(err, lineups.ErrInvalidInput) {
		t.Errorf("RenameTag() to an invalid name = %v, want ErrInvalidInput", err)
	}

	mustCreate(t, svc, alice, both)
	tags = list()
	for name, op := range map[string]func(*lineups.Service) error{
		"list":   func(s *lineups.Service) error { _, err := s.AllTags(ctx); return err },
		"rename": func(s *lineups.Service) error { return s.RenameTag(ctx, tags["exec"].ID, "exec", false) },
	} {
		t.Run(name, func(t *testing.T) {
			testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error { return op(newService(db, newFakeFiles())) })
		})
	}
	t.Run("merge and delete", func(t *testing.T) {
		testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
			return newService(db, newFakeFiles()).RenameTag(ctx, tags["exec"].ID, "execute", true)
		})
		testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error {
			return newService(db, newFakeFiles()).DeleteTag(ctx, tags["execute"].ID)
		})
	})
}

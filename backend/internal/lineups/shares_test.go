package lineups_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

// shareOps are the same operations for a lineup and for a set.
type shareOps struct {
	id      uuid.UUID
	get     func(ctx context.Context, owner, id uuid.UUID) (string, error)
	share   func(ctx context.Context, owner, id uuid.UUID) (string, error)
	unshare func(ctx context.Context, owner, id uuid.UUID) error
	read    func(token string) error
	media   func(token string) error
}

// shareFixture is a set of Alice whose only lineup has one screenshot.
func shareFixture(t *testing.T) (*lineups.Service, lineups.Lineup, lineups.Set, lineups.Media, map[string]shareOps) {
	t.Helper()
	ctx := context.Background()
	svc, _, _, lineup := mediaFixture(t)
	media := mustAdd(t, svc, lineup.ID, "picture")
	set := mustCreateSet(t, svc, alice, "Execute")
	if err := svc.AddToSet(ctx, member(alice), set.ID, lineup.ID); err != nil {
		t.Fatal(err)
	}
	return svc, lineup, set, media, map[string]shareOps{
		"lineup": {
			lineup.ID, svc.LineupShare, svc.ShareLineup, svc.UnshareLineup,
			func(token string) error { _, _, err := svc.SharedLineup(ctx, bobby, token); return err },
			func(token string) error { _, err := svc.SharedLineupMedia(ctx, token, media.ID); return err },
		},
		"set": {
			set.ID, svc.SetShare, svc.ShareSet, svc.UnshareSet,
			func(token string) error { _, _, _, err := svc.SharedSet(ctx, bobby, token); return err },
			func(token string) error { _, err := svc.SharedSetMedia(ctx, token, media.ID); return err },
		},
	}
}

func TestSharingAndRevoking(t *testing.T) {
	ctx := context.Background()
	_, _, _, _, kinds := shareFixture(t)

	for name, ops := range kinds {
		if token, err := ops.get(ctx, alice, ops.id); err != nil || token != "" {
			t.Errorf("%s: a new one has the token %q, %v, want it to be private", name, token, err)
		}
		token, err := ops.share(ctx, alice, ops.id)
		if err != nil || len(token) < 26 {
			t.Fatalf("%s: share = %q, %v", name, token, err)
		}
		if again, err := ops.share(ctx, alice, ops.id); err != nil || again != token {
			t.Errorf("%s: sharing again = %q, %v, want the same token", name, again, err)
		}
		if stored, err := ops.get(ctx, alice, ops.id); err != nil || stored != token {
			t.Errorf("%s: the stored token = %q, %v, want %q", name, stored, err, token)
		}
		if err := errors.Join(ops.read(token), ops.media(token)); err != nil {
			t.Errorf("%s: reading with the token = %v", name, err)
		}

		if err := ops.unshare(ctx, alice, ops.id); err != nil {
			t.Fatal(err)
		}
		renewed, err := ops.share(ctx, alice, ops.id)
		if err != nil || renewed == token {
			t.Errorf("%s: sharing after revoking = %q, %v, want a new token", name, renewed, err)
		}
		for _, dead := range []string{token, "", "unknown", "a\x00b", "\xff"} {
			if err := ops.read(dead); !errors.Is(err, lineups.ErrNotFound) {
				t.Errorf("%s: reading with %q = %v, want ErrNotFound", name, dead, err)
			}
			if err := ops.media(dead); !errors.Is(err, lineups.ErrNotFound) {
				t.Errorf("%s: the image with %q = %v, want ErrNotFound", name, dead, err)
			}
		}
	}
}

func TestOnlyTheOwnerCanShare(t *testing.T) {
	ctx := context.Background()
	_, _, _, _, kinds := shareFixture(t)

	for name, ops := range kinds {
		token, err := ops.share(ctx, alice, ops.id)
		if err != nil {
			t.Fatal(err)
		}
		for who, target := range map[string][2]uuid.UUID{"somebody else": {bobby, ops.id}, "an unknown id": {alice, uuid.New()}} {
			_, getErr := ops.get(ctx, target[0], target[1])
			_, shareErr := ops.share(ctx, target[0], target[1])
			for op, err := range map[string]error{"get": getErr, "share": shareErr, "unshare": ops.unshare(ctx, target[0], target[1])} {
				if !errors.Is(err, lineups.ErrNotFound) {
					t.Errorf("%s: %s by %s = %v, want ErrNotFound", name, op, who, err)
				}
			}
		}
		if err := ops.read(token); err != nil {
			t.Errorf("%s: the link after foreign attempts = %v, want it to work", name, err)
		}
	}
}

func TestSharedContent(t *testing.T) {
	ctx := context.Background()
	svc, lineup, set, media, _ := shareFixture(t)
	lineupToken, err := svc.ShareLineup(ctx, alice, lineup.ID)
	if err != nil {
		t.Fatal(err)
	}
	setToken, err := svc.ShareSet(ctx, alice, set.ID)
	if err != nil {
		t.Fatal(err)
	}

	share, got, err := svc.SharedLineup(ctx, bobby, lineupToken)
	if err != nil || share.Owner != "alice" || got.ID != lineup.ID || got.Title != lineup.Title || len(got.Media) != 1 {
		t.Errorf("SharedLineup() = %+v, %+v, %v", share, got, err)
	}
	share, gotSet, list, err := svc.SharedSet(ctx, bobby, setToken)
	if err != nil || share.Owner != "alice" || gotSet.ID != set.ID || len(list) != 1 || list[0].ID != lineup.ID {
		t.Errorf("SharedSet() = %+v, %+v, %v, %v", share, gotSet, titles(list), err)
	}
	for name, read := range map[string]func() ([]byte, error){
		"lineup": func() ([]byte, error) { return svc.SharedLineupMedia(ctx, lineupToken, media.ID) },
		"set":    func() ([]byte, error) { return svc.SharedSetMedia(ctx, setToken, media.ID) },
	} {
		if data, err := read(); err != nil || string(data) != "normalized picture" {
			t.Errorf("image of the shared %s = %q, %v", name, data, err)
		}
	}

	// A token only leads to its own content.
	other := mustCreate(t, svc, alice, valid())
	secret := mustAdd(t, svc, other.ID, "secret")
	_, lineupErr := svc.SharedLineupMedia(ctx, lineupToken, secret.ID)
	_, setErr := svc.SharedSetMedia(ctx, setToken, secret.ID)
	_, _, crossErr := svc.SharedLineup(ctx, bobby, setToken)
	_, _, _, crossSetErr := svc.SharedSet(ctx, bobby, lineupToken)
	for name, err := range map[string]error{
		"image of another lineup": lineupErr, "image outside of the set": setErr,
		"set token for a lineup": crossErr, "lineup token for a set": crossSetErr,
	} {
		if !errors.Is(err, lineups.ErrNotFound) {
			t.Errorf("%s = %v, want ErrNotFound", name, err)
		}
	}

	// Taking a lineup out of the set takes its image out of the share.
	if err := svc.RemoveFromSet(ctx, member(alice), set.ID, lineup.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SharedSetMedia(ctx, setToken, media.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("image of a removed lineup = %v, want ErrNotFound", err)
	}
}

func TestADatabaseFailureOfAShareIsReported(t *testing.T) {
	ctx := context.Background()
	_, files, pool, lineup := mediaFixture(t)
	seed := newService(pool, files)
	media := mustAdd(t, seed, lineup.ID, "picture")
	set := mustCreateSet(t, seed, alice, "Execute")
	lineupToken, lineupErr := seed.ShareLineup(ctx, alice, lineup.ID)
	setToken, setErr := seed.ShareSet(ctx, alice, set.ID)
	if err := errors.Join(lineupErr, setErr, seed.AddToSet(ctx, member(alice), set.ID, lineup.ID)); err != nil {
		t.Fatal(err)
	}

	// Reading comes first, because it needs the tokens.
	for _, step := range []struct {
		name string
		op   func(*lineups.Service) error
	}{
		{"shared lineup", func(s *lineups.Service) error { _, _, err := s.SharedLineup(ctx, bobby, lineupToken); return err }},
		{"shared set", func(s *lineups.Service) error { _, _, _, err := s.SharedSet(ctx, bobby, setToken); return err }},
		{"lineup image", func(s *lineups.Service) error { _, err := s.SharedLineupMedia(ctx, lineupToken, media.ID); return err }},
		{"set image", func(s *lineups.Service) error { _, err := s.SharedSetMedia(ctx, setToken, media.ID); return err }},
		{"lineup share", func(s *lineups.Service) error { _, err := s.LineupShare(ctx, alice, lineup.ID); return err }},
		{"set share", func(s *lineups.Service) error { _, err := s.SetShare(ctx, alice, set.ID); return err }},
		{"share lineup", func(s *lineups.Service) error { _, err := s.ShareLineup(ctx, alice, lineup.ID); return err }},
		{"share set", func(s *lineups.Service) error { _, err := s.ShareSet(ctx, alice, set.ID); return err }},
		{"unshare lineup", func(s *lineups.Service) error { return s.UnshareLineup(ctx, alice, lineup.ID) }},
		{"unshare set", func(s *lineups.Service) error { return s.UnshareSet(ctx, alice, set.ID) }},
	} {
		t.Run(step.name, func(t *testing.T) {
			testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error { return step.op(newService(db, files)) })
		})
	}
}

package auth

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
)

// memoryFiles stands in for the storage of the screenshots.
type memoryFiles struct{ names []string }

func (f *memoryFiles) Write(_ context.Context, name string, _ []byte) error {
	f.names = append(f.names, name)
	return nil
}
func (f *memoryFiles) Read(context.Context, string) ([]byte, error) { return []byte("picture"), nil }
func (f *memoryFiles) Remove(context.Context, ...string) error      { return nil }

// accountsFixture has the admin alice and the users bobby and carol.
type accountsFixture struct {
	*Service
	pool                *pgxpool.Pool
	files               *memoryFiles
	lineups             *lineups.Service
	strats              *strats.Service
	alice, bobby, carol User
}

func newAccountsFixture(t *testing.T) accountsFixture {
	t.Helper()
	ctx := context.Background()
	svc, pool := newService(t)
	if err := db.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}
	files := &memoryFiles{}
	keep := func(data []byte) ([]byte, error) { return data, nil }
	f := accountsFixture{Service: svc, pool: pool, files: files, lineups: lineups.NewService(pool, files, keep), strats: strats.NewService(pool)}
	f.alice, _ = register(t, svc, "alice")
	f.bobby, _ = register(t, svc, "bobby")
	f.carol, _ = register(t, svc, "carol")
	if err := svc.MakeAdmin(ctx, " Alice "); err != nil {
		t.Fatal(err)
	}
	return f
}

func must[T any](t *testing.T) func(v T, err error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func (f accountsFixture) account(t *testing.T, id uuid.UUID) *Account {
	t.Helper()
	accounts := must[[]Account](t)(f.Accounts(context.Background()))
	if i := slices.IndexFunc(accounts, func(a Account) bool { return a.ID == id }); i >= 0 {
		return &accounts[i]
	}
	return nil
}

func (f accountsFixture) lineup(t *testing.T, owner User, title string) lineups.Lineup {
	t.Helper()
	return must[lineups.Lineup](t)(f.lineups.Create(context.Background(), owner.ID, lineups.Input{
		Map: "nuke", ThrowLayer: "default", TargetLayer: "default", Title: title,
		GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT, Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthLeftClick,
	}))
}

func (f accountsFixture) set(t *testing.T, owner User, items ...uuid.UUID) lineups.Set {
	t.Helper()
	ctx := context.Background()
	set := must[lineups.Set](t)(f.lineups.CreateSet(ctx, owner.ID, "nuke", lineups.SetInput{Name: "Execute"}))
	for _, id := range items {
		if err := f.lineups.AddToSet(ctx, owner.Access(), set.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	return set
}

func TestMakeAdmin(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	_, session := register(t, svc, "alice")

	if err := svc.MakeAdmin(ctx, "nobody"); !errors.Is(err, ErrNotFound) {
		t.Errorf("MakeAdmin() of an unknown user = %v, want ErrNotFound", err)
	}
	sweep(t, pool, func(s *Service) error { return s.MakeAdmin(ctx, "alice") })
	if user, err := svc.Authenticate(ctx, session.Token); err != nil || !user.Admin || user.Access() != (access.User{ID: user.ID, Admin: true}) {
		t.Errorf("Authenticate() = %+v, %v, want an admin", user, err)
	}
}

func TestAccounts(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	code := must[Invitation](t)(f.CreateInvitation(ctx, uuid.NullUUID{UUID: f.bobby.ID, Valid: true})).Code
	dave, _, err := f.Register(ctx, testClient, "dave", goodPassword, code)
	if err != nil {
		t.Fatal(err)
	}
	lineup := f.lineup(t, f.bobby, "Vent")
	f.lineup(t, f.bobby, "Ramp")
	f.set(t, f.bobby, lineup.ID)
	must[strats.Strat](t)(f.strats.Create(ctx, f.bobby.ID, strats.New{Map: "nuke", Side: "t", Text: strats.Text{Name: "Rush"}}, stratplan.New()))

	if got := f.account(t, f.alice.ID); !got.Admin || got.Blocked || got.InvitedBy != "" || time.Since(got.CreatedAt) > time.Minute {
		t.Errorf("alice = %+v", got)
	}
	if got := f.account(t, f.bobby.ID); got.Admin || got.Lineups != 2 || got.Sets != 1 || got.Strats != 1 {
		t.Errorf("bobby = %+v", got)
	}
	if got := f.account(t, dave.ID); got.InvitedBy != "bobby" {
		t.Errorf("dave = %+v, want invited by bobby", got)
	}
	sweep(t, f.pool, func(s *Service) error { _, err := s.Accounts(ctx); return err })
}

func TestChangeAccount(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)

	if err := f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Username: new(" Robert ")}); err != nil {
		t.Fatal(err)
	}
	if got := f.account(t, f.bobby.ID); got.Username != "robert" {
		t.Errorf("name = %q, want robert", got.Username)
	}
	for name, want := range map[string]error{"alice": ErrUsernameTaken, "no": ErrInvalidInput} {
		if err := f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Username: new(name)}); !errors.Is(err, want) {
			t.Errorf("renaming to %q = %v, want %v", name, err, want)
		}
	}
	if err := f.ChangeAccount(ctx, uuid.New(), AccountChange{Admin: new(true)}); !errors.Is(err, ErrNotFound) {
		t.Errorf("changing an unknown account = %v, want ErrNotFound", err)
	}

	for name, change := range map[string]AccountChange{"demote": {Admin: new(false)}, "block": {Blocked: new(true)}} {
		if err := f.ChangeAccount(ctx, f.alice.ID, change); !errors.Is(err, ErrLastAdmin) {
			t.Errorf("%s the last admin = %v, want ErrLastAdmin", name, err)
		}
	}
	// A blocked admin does not count.
	if err := f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Admin: new(true), Blocked: new(true)}); err != nil {
		t.Fatal(err)
	}
	if err := f.ChangeAccount(ctx, f.alice.ID, AccountChange{Admin: new(false)}); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("demoting the last admin who can log in = %v, want ErrLastAdmin", err)
	}
	if err := f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Blocked: new(false)}); err != nil {
		t.Fatal(err)
	}
	if err := f.ChangeAccount(ctx, f.alice.ID, AccountChange{Admin: new(false)}); err != nil {
		t.Errorf("demoting one of two admins = %v", err)
	}

	everything := func(blocked bool) AccountChange {
		return AccountChange{Username: new("carola"), Admin: new(true), Blocked: new(blocked)}
	}
	sweep(t, f.pool, func(s *Service) error { return s.ChangeAccount(ctx, f.carol.ID, everything(true)) })
	sweep(t, f.pool, func(s *Service) error { return s.ChangeAccount(ctx, f.carol.ID, everything(false)) })
}

func TestTwoAdminsCannotRemoveEachOtherAtTheSameTime(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	for range 10 {
		for _, id := range []uuid.UUID{f.alice.ID, f.bobby.ID} {
			if err := f.ChangeAccount(ctx, id, AccountChange{Admin: new(true), Blocked: new(false)}); err != nil {
				t.Fatal(err)
			}
		}
		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Go(func() { errs[0] = f.ChangeAccount(ctx, f.alice.ID, AccountChange{Admin: new(false)}) })
		wg.Go(func() { errs[1] = f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Blocked: new(true)}) })
		wg.Wait()
		if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs...), ErrLastAdmin) {
			t.Fatalf("errors = %v, want exactly one ErrLastAdmin", errs)
		}
	}
}

func TestABlockedUserIsLockedOut(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	_, session, err := f.Login(ctx, testClient, "bobby", goodPassword)
	if err != nil {
		t.Fatal(err)
	}
	lineup := f.lineup(t, f.bobby, "Vent")
	open := must[Invitation](t)(f.CreateInvitation(ctx, uuid.NullUUID{UUID: f.bobby.ID, Valid: true}))

	if err := f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Blocked: new(true)}); err != nil {
		t.Fatal(err)
	}
	if !f.account(t, f.bobby.ID).Blocked {
		t.Error("the account is not blocked")
	}
	if _, err := f.Authenticate(ctx, session.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("Authenticate() = %v, want ErrUnauthenticated", err)
	}
	if _, _, err := f.Login(ctx, testClient, "bobby", goodPassword); !errors.Is(err, ErrBlocked) {
		t.Errorf("Login() = %v, want ErrBlocked", err)
	}
	if _, _, err := f.Login(ctx, testClient, "bobby", "not the password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("Login() with a wrong password = %v, want ErrInvalidCredentials", err)
	}
	if _, _, err := f.Register(ctx, testClient, "dave", goodPassword, open.Code); !errors.Is(err, ErrInvalidInvitation) {
		t.Errorf("Register() with an invitation of a blocked user = %v, want ErrInvalidInvitation", err)
	}
	if _, err := f.lineups.Get(ctx, f.alice.Access(), lineup.ID); err != nil {
		t.Errorf("the lineup is gone: %v", err)
	}

	if err := f.ChangeAccount(ctx, f.bobby.ID, AccountChange{Blocked: new(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Authenticate(ctx, session.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("the old session after unblocking = %v, want ErrUnauthenticated", err)
	}
	if _, _, err := f.Login(ctx, testClient, "bobby", goodPassword); err != nil {
		t.Errorf("Login() after unblocking = %v", err)
	}
}

func TestNoSessionStartsAfterTheAccountChanged(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	// What a login has read before the password changes.
	row, err := f.q.GetUserByUsername(ctx, "bobby")
	if err != nil {
		t.Fatal(err)
	}
	link := must[PasswordReset](t)(f.CreatePasswordReset(ctx, f.bobby.ID))
	must[uuid.UUID](t)(f.ResetPassword(ctx, testClient, link.Token, newPassword))

	if _, err := f.createSession(ctx, f.q, row); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("createSession() = %v, want ErrInvalidCredentials", err)
	}
}

func TestDeletingAnAccountWithItsContent(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	mine, theirs := f.lineup(t, f.bobby, "Vent"), f.lineup(t, f.carol, "Ramp")
	must[lineups.Media](t)(f.lineups.AddMedia(ctx, f.bobby.Access(), mine.ID, []byte("picture")))
	set := f.set(t, f.carol, mine.ID, theirs.ID)
	f.set(t, f.bobby)
	strat := must[strats.Strat](t)(f.strats.Create(ctx, f.bobby.ID, strats.New{Map: "nuke", Side: "t", Text: strats.Text{Name: "Rush"}}, stratplan.New()))
	open := must[Invitation](t)(f.CreateInvitation(ctx, uuid.NullUUID{UUID: f.bobby.ID, Valid: true}))

	left, err := f.DeleteAccount(ctx, f.bobby.ID, uuid.NullUUID{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(left.Files, f.files.names) || len(left.Files) != 1 || !slices.Equal(left.Strats, []uuid.UUID{strat.ID}) {
		t.Errorf("leftovers = %+v, want the screenshot %v and the strat", left, f.files.names)
	}
	if f.account(t, f.bobby.ID) != nil {
		t.Error("the account is still there")
	}
	if _, inSet, err := f.lineups.GetSet(ctx, f.carol.Access(), set.ID); err != nil || len(inSet) != 1 || inSet[0].ID != theirs.ID {
		t.Errorf("the set of carol = %+v, %v, want only her lineup", inSet, err)
	}
	if _, _, err := f.Register(ctx, testClient, "dave", goodPassword, open.Code); !errors.Is(err, ErrInvalidInvitation) {
		t.Errorf("Register() with an invitation of a deleted user = %v, want ErrInvalidInvitation", err)
	}

	if _, err := f.DeleteAccount(ctx, f.bobby.ID, uuid.NullUUID{}); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteAccount() again = %v, want ErrNotFound", err)
	}
	if _, err := f.DeleteAccount(ctx, f.alice.ID, uuid.NullUUID{}); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("DeleteAccount() of the last admin = %v, want ErrLastAdmin", err)
	}
	sweep(t, f.pool, func(s *Service) error { _, err := s.DeleteAccount(ctx, f.carol.ID, uuid.NullUUID{}); return err })
}

func TestDeletingAnAccountTransfersItsContent(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	// Both bobby and carol have a copy of a set of alice with one lineup.
	original := f.lineup(t, f.alice, "Vent")
	originalSet := f.set(t, f.alice, original.ID)
	setToken := must[string](t)(f.lineups.ShareSet(ctx, f.alice.ID, originalSet.ID))
	copySet := func(user User, token string) uuid.UUID {
		t.Helper()
		id, _, err := f.lineups.CopySharedSet(ctx, user.ID, token)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	bobbysSet, carolsSet := copySet(f.bobby, setToken), copySet(f.carol, setToken)
	// Carol also has a copy of a set of bobby, and uses his lineup in a set of her own.
	own := f.lineup(t, f.bobby, "Ramp")
	must[lineups.Media](t)(f.lineups.AddMedia(ctx, f.bobby.Access(), own.ID, []byte("picture")))
	ownSet := f.set(t, f.bobby, own.ID)
	ownToken := must[string](t)(f.lineups.ShareSet(ctx, f.bobby.ID, ownSet.ID))
	copySet(f.carol, ownToken)
	using := f.set(t, f.carol, own.ID)
	strat := must[strats.Strat](t)(f.strats.Create(ctx, f.bobby.ID, strats.New{Map: "nuke", Side: "t", Text: strats.Text{Name: "Rush"}}, stratplan.New()))

	for name, recipient := range map[string]uuid.UUID{"the account itself": f.bobby.ID, "an unknown account": uuid.New()} {
		if _, err := f.DeleteAccount(ctx, f.bobby.ID, uuid.NullUUID{UUID: recipient, Valid: true}); !errors.Is(err, ErrInvalidRecipient) {
			t.Errorf("transferring to %s = %v, want ErrInvalidRecipient", name, err)
		}
	}
	to := uuid.NullUUID{UUID: f.carol.ID, Valid: true}
	left, err := f.DeleteAccount(ctx, f.bobby.ID, to)
	if err != nil || len(left.Files) != 0 || !slices.Equal(left.Strats, []uuid.UUID{strat.ID}) {
		t.Fatalf("DeleteAccount() = %+v, %v, want no files and the strat", left, err)
	}

	carol := f.carol.Access()
	if got, err := f.lineups.Get(ctx, carol, own.ID); err != nil || got.OwnerID != f.carol.ID || len(got.Media) != 1 {
		t.Errorf("the lineup = %+v, %v, want it to belong to carol with its screenshot", got, err)
	}
	if _, inSet, err := f.lineups.GetSet(ctx, carol, using.ID); err != nil || len(inSet) != 1 {
		t.Errorf("the set of carol = %+v, %v, want the lineup in it", inSet, err)
	}
	if got, _, err := f.strats.Get(ctx, carol, strat.ID); err != nil || got.Owner != "" {
		t.Errorf("the strat = %+v, %v, want it to belong to carol", got, err)
	}
	// Carol had the copy first, so only hers still names its origin.
	for id, want := range map[uuid.UUID]string{carolsSet: "alice", bobbysSet: ""} {
		set, inSet, err := f.lineups.GetSet(ctx, carol, id)
		if err != nil || set.Owner != "" || set.CopiedFrom != want || inSet[0].CopiedFrom != want {
			t.Errorf("set = %+v, lineups = %+v, %v, want copied from %q", set, inSet, err, want)
		}
	}

	// Carol now has both the original and a copy of it. The original counts.
	share, _, _, err := f.lineups.SharedSet(ctx, f.carol.ID, ownToken)
	if err != nil || share.LibraryID.UUID != ownSet.ID {
		t.Errorf("SharedSet() = %+v, %v, want the original set", share, err)
	}
	mixed := f.set(t, f.alice, own.ID)
	mixedCopy := copySet(f.carol, must[string](t)(f.lineups.ShareSet(ctx, f.alice.ID, mixed.ID)))
	if _, inSet, err := f.lineups.GetSet(ctx, carol, mixedCopy); err != nil || len(inSet) != 1 || inSet[0].ID != own.ID {
		t.Errorf("the copy has %+v, %v, want only the original", inSet, err)
	}

	sweep(t, f.pool, func(s *Service) error {
		_, err := s.DeleteAccount(ctx, f.carol.ID, uuid.NullUUID{UUID: f.alice.ID, Valid: true})
		return err
	})
}

func TestInvitations(t *testing.T) {
	ctx := context.Background()
	f := newAccountsFixture(t)
	by := uuid.NullUUID{UUID: f.bobby.ID, Valid: true}
	f.now = func() time.Time { return time.Now().Add(-InvitationTTL - time.Minute) }
	must[Invitation](t)(f.CreateInvitation(ctx, by))
	f.now = time.Now
	used := must[Invitation](t)(f.CreateInvitation(ctx, by))
	if _, _, err := f.Register(ctx, testClient, "dave", goodPassword, used.Code); err != nil {
		t.Fatal(err)
	}
	open := must[Invitation](t)(f.CreateInvitation(ctx, by))

	list := must[[]IssuedInvitation](t)(f.Invitations(ctx))
	if len(list) != 6 {
		t.Fatalf("%d invitations, want 6", len(list))
	}
	type summary struct {
		status        InvitationStatus
		by, usedBy    string
		expiresLikeIt bool
	}
	want := []summary{{InvitationOpen, "bobby", "", true}, {InvitationUsed, "bobby", "dave", false}, {InvitationExpired, "bobby", "", false}, {InvitationUsed, "", "carol", false}}
	for i, w := range want {
		got := list[i]
		same := got.ExpiresAt.Sub(open.ExpiresAt).Abs() < time.Millisecond
		if (summary{got.Status, got.CreatedBy, got.UsedBy, same}) != w || time.Since(got.CreatedAt) > time.Minute {
			t.Errorf("invitation %d = %+v, want %+v", i, got, w)
		}
	}

	if err := f.RevokeInvitation(ctx, list[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Register(ctx, testClient, "erin", goodPassword, open.Code); !errors.Is(err, ErrInvalidInvitation) {
		t.Errorf("Register() with a revoked code = %v, want ErrInvalidInvitation", err)
	}
	for i, id := range []uuid.UUID{list[0].ID, list[1].ID, list[2].ID} {
		if err := f.RevokeInvitation(ctx, id); !errors.Is(err, ErrNotFound) {
			t.Errorf("revoking invitation %d, which is not open = %v, want ErrNotFound", i, err)
		}
	}
	sweep(t, f.pool, func(s *Service) error {
		_, err := s.Invitations(ctx)
		return errors.Join(err, ignore(s.RevokeInvitation(ctx, uuid.New()), ErrNotFound))
	})
}

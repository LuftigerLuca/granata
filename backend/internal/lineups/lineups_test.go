package lineups_test

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

var (
	alice = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	bobby = uuid.MustParse("00000000-0000-0000-0000-0000000000b2")
)

// everything is the filter that matches all lineups.
var (
	everything = lineups.Filter{Limit: 200}
	mine       = lineups.Filter{Limit: 200, Mine: true}
)

// fixture is a seeded database with two users.
func fixture(t *testing.T) (*lineups.Service, *pgxpool.Pool) {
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
	return newService(pool, newFakeFiles()), pool
}

// member is a user without the admin role.
func member(id uuid.UUID) access.User { return access.User{ID: id} }

// valid is a lineup on Nuke that throws from the upper to the lower level.
func valid() lineups.Input {
	return lineups.Input{
		Map: "nuke", ThrowLayer: "default", TargetLayer: "lower",
		Title:       "Vent smoke",
		Description: "Aim at the pipe, jump throw.",
		GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT,
		Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthLeftClick,
		Throw:  lineups.Position{X: 100.5, Y: -200, Z: new(10.0)},
		Target: lineups.Position{X: -300, Y: 400.25, Z: new(-600.0)},
		Pitch:  -12.5, Yaw: 90,
		Tags: []string{"b-site", "Retake"},
	}
}

func mustCreate(t *testing.T, svc *lineups.Service, owner uuid.UUID, in lineups.Input) lineups.Lineup {
	t.Helper()
	l, err := svc.Create(context.Background(), owner, in)
	if err != nil {
		t.Fatalf("Create() = %v", err)
	}
	return l
}

func samePosition(a, b lineups.Position) bool {
	sameZ := (a.Z == nil) == (b.Z == nil) && (a.Z == nil || *a.Z == *b.Z)
	return a.X == b.X && a.Y == b.Y && sameZ
}

func TestCreate(t *testing.T) {
	svc, _ := fixture(t)

	got := mustCreate(t, svc, alice, valid())

	if got.ID == uuid.Nil || got.OwnerID != alice {
		t.Errorf("id/owner = %v/%v", got.ID, got.OwnerID)
	}
	want := valid()
	want.Tags = []string{"b-site", "retake"} // lower case and sorted
	if got.Title != want.Title || got.Map != "nuke" || got.ThrowLayer != "default" || got.TargetLayer != "lower" ||
		got.GrenadeType != want.GrenadeType || got.Side != want.Side || got.Technique != want.Technique || got.Strength != want.Strength ||
		!samePosition(got.Throw, want.Throw) || !samePosition(got.Target, want.Target) || got.Pitch != want.Pitch || got.Yaw != want.Yaw ||
		got.Description != want.Description || !slices.Equal(got.Tags, want.Tags) {
		t.Errorf("Create() = %+v, want %+v", got, want)
	}
	if got.CreatedAt.IsZero() || time.Since(got.CreatedAt) > time.Minute || !got.UpdatedAt.Equal(got.CreatedAt) {
		t.Errorf("timestamps = %v / %v", got.CreatedAt, got.UpdatedAt)
	}
}

func TestCreateAll(t *testing.T) {
	svc, _ := fixture(t)
	ctx := context.Background()
	flash := valid()
	flash.Title, flash.GrenadeType = "Ramp flash", dbgen.GrenadeTypeFlash

	got, err := svc.CreateAll(ctx, alice, []lineups.Input{valid(), flash})
	if err != nil || len(got) != 2 || got[0].Title != "Vent smoke" || got[1].Title != "Ramp flash" || got[1].OwnerID != alice {
		t.Fatalf("CreateAll() = %+v, %v, want both in their order", got, err)
	}

	noTitle := valid()
	noTitle.Title = ""
	for name, tc := range map[string]struct {
		inputs []lineups.Input
		want   string
	}{
		"one is not valid": {[]lineups.Input{valid(), noTitle}, "lineup 2: "},
		"none":             {nil, "between 1 and 50"},
		"too many":         {slices.Repeat([]lineups.Input{valid()}, 51), "between 1 and 50"},
	} {
		if _, err := svc.CreateAll(ctx, alice, tc.inputs); !errors.Is(err, lineups.ErrInvalidInput) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: CreateAll() = %v, want ErrInvalidInput containing %q", name, err, tc.want)
		}
	}
	page, err := svc.List(ctx, member(alice), everything)
	if err != nil || len(page.Lineups) != 2 {
		t.Errorf("%d lineups are stored, %v, want only the first two", len(page.Lineups), err)
	}
}

func TestCreateTrimsTheTitleAndKeepsNoTagsAsAnEmptyList(t *testing.T) {
	svc, _ := fixture(t)
	in := valid()
	in.Title = "  Vent smoke \n"
	in.Tags = nil

	got := mustCreate(t, svc, alice, in)

	if got.Title != "Vent smoke" || got.Tags == nil || len(got.Tags) != 0 {
		t.Errorf("title %q, tags %#v, want a trimmed title and an empty, non-nil tag list", got.Title, got.Tags)
	}
}

func TestAnUnknownAltitudeStaysUnknown(t *testing.T) {
	svc, _ := fixture(t)
	in := valid()
	in.Throw.Z = nil

	created := mustCreate(t, svc, alice, in)
	stored, err := svc.Get(context.Background(), member(alice), created.ID)

	if err != nil {
		t.Fatal(err)
	}
	if !samePosition(stored.Throw, in.Throw) || !samePosition(stored.Target, in.Target) {
		t.Errorf("throw = %+v, target = %+v, want only the altitude of the throw to be unknown", stored.Throw, stored.Target)
	}
}

func TestTagsAreSharedBetweenLineups(t *testing.T) {
	svc, pool := fixture(t)
	mustCreate(t, svc, alice, valid())
	mustCreate(t, svc, bobby, valid())

	var tags, links int
	if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM tags), (SELECT count(*) FROM lineup_tags)`).Scan(&tags, &links); err != nil {
		t.Fatal(err)
	}
	if tags != 2 || links != 4 {
		t.Errorf("tags = %d, links = %d, want 2 shared tags and 4 links", tags, links)
	}
}

func TestGet(t *testing.T) {
	svc, _ := fixture(t)
	created := mustCreate(t, svc, alice, valid())

	got, err := svc.Get(context.Background(), member(alice), created.ID)

	if err != nil {
		t.Fatal(err)
	}
	if got.ID != created.ID || got.Title != created.Title || !slices.Equal(got.Tags, created.Tags) || got.Map != "nuke" || got.TargetLayer != "lower" {
		t.Errorf("Get() = %+v, want %+v", got, created)
	}
}

func TestAnotherUsersLineupCanOnlyBeRead(t *testing.T) {
	svc, _ := fixture(t)
	ctx := context.Background()
	created := mustCreate(t, svc, alice, valid())

	if got, err := svc.Get(ctx, member(bobby), created.ID); err != nil || got.Owner != "alice" || got.Title != created.Title {
		t.Errorf("Get() = %+v, %v, want the lineup of alice", got, err)
	}
	if _, err := svc.Update(ctx, member(bobby), created.ID, valid()); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("Update() = %v, want ErrNotFound", err)
	}
	if err := svc.Delete(ctx, member(bobby), created.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("Delete() = %v, want ErrNotFound", err)
	}

	// and nothing happened to it
	still, err := svc.Get(ctx, member(alice), created.ID)
	if err != nil || still.Title != created.Title || !still.UpdatedAt.Equal(created.UpdatedAt) {
		t.Errorf("the lineup changed: %+v, %v", still, err)
	}
}

func TestUnknownLineup(t *testing.T) {
	svc, _ := fixture(t)
	ctx := context.Background()
	id := uuid.New()

	if _, err := svc.Get(ctx, member(alice), id); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("Get() = %v, want ErrNotFound", err)
	}
	if _, err := svc.Update(ctx, member(alice), id, valid()); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("Update() = %v, want ErrNotFound", err)
	}
	if err := svc.Delete(ctx, member(alice), id); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("Delete() = %v, want ErrNotFound", err)
	}
}

func TestList(t *testing.T) {
	svc, _ := fixture(t)
	ctx := context.Background()

	empty, err := svc.List(ctx, member(alice), everything)
	if err != nil || empty.Lineups == nil || len(empty.Lineups) != 0 || empty.HasMore {
		t.Fatalf("List() of nobody = %#v, %v, want an empty, non-nil list", empty, err)
	}

	first := valid()
	first.Title = "First"
	first.Tags = []string{"a-site"}
	second := valid()
	second.Title = "Second"
	second.Tags = nil
	mustCreate(t, svc, alice, first)
	mustCreate(t, svc, alice, second)
	mustCreate(t, svc, bobby, valid())

	all, err := svc.List(ctx, member(alice), everything)
	if err != nil || len(all.Lineups) != 3 || all.Lineups[0].Owner != "bobby" || all.Lineups[1].Owner != "" {
		t.Errorf("List() = %+v, %v, want the lineups of everybody with the names of the others", all.Lineups, err)
	}
	page, err := svc.List(ctx, member(alice), mine)
	if err != nil {
		t.Fatal(err)
	}
	got := page.Lineups
	if len(got) != 2 || got[0].Title != "Second" || got[1].Title != "First" {
		t.Fatalf("titles = %v, want the newest first and only the own lineups", titles(got))
	}
	if len(got[0].Tags) != 0 || !slices.Equal(got[1].Tags, []string{"a-site"}) {
		t.Errorf("tags = %v / %v, want each lineup with its own tags", got[0].Tags, got[1].Tags)
	}
}

// filterFixture has four lineups of Alice (created in this order) and one of Bobby.
func filterFixture(t *testing.T) *lineups.Service {
	t.Helper()
	svc, _ := fixture(t)
	add := func(owner uuid.UUID, title, mapSlug, description string, grenade dbgen.GrenadeType, side dbgen.TeamSide, tags ...string) {
		in := valid()
		in.Title, in.Map, in.TargetLayer, in.Description = title, mapSlug, "default", description
		in.GrenadeType, in.Side, in.Tags = grenade, side, tags
		mustCreate(t, svc, owner, in)
	}
	add(alice, "Window", "mirage", "Aim at 100% of the antenna", dbgen.GrenadeTypeSmoke, dbgen.TeamSideT, "mid", "exec")
	add(alice, "Short", "mirage", "", dbgen.GrenadeTypeFlash, dbgen.TeamSideCt, "mid")
	add(alice, "Ramp", "mirage", "Below the WINDOW", dbgen.GrenadeTypeMolotov, dbgen.TeamSideT, "exec")
	add(alice, "Vent", "nuke", "", dbgen.GrenadeTypeSmoke, dbgen.TeamSideT, "outside")
	add(bobby, "Window of Bobby", "mirage", "", dbgen.GrenadeTypeSmoke, dbgen.TeamSideT, "secret")
	return svc
}

func TestListFilters(t *testing.T) {
	svc := filterFixture(t)
	smoke, flash, molotov, he := dbgen.GrenadeTypeSmoke, dbgen.GrenadeTypeFlash, dbgen.GrenadeTypeMolotov, dbgen.GrenadeTypeHe

	tests := map[string]struct {
		filter lineups.Filter
		want   []string
	}{
		"nothing":                       {lineups.Filter{}, []string{"Vent", "Ramp", "Short", "Window"}},
		"map":                           {lineups.Filter{Map: "mirage"}, []string{"Ramp", "Short", "Window"}},
		"unknown map":                   {lineups.Filter{Map: "atlantis"}, []string{}},
		"one type":                      {lineups.Filter{GrenadeTypes: []dbgen.GrenadeType{smoke}}, []string{"Vent", "Window"}},
		"any of two types":              {lineups.Filter{GrenadeTypes: []dbgen.GrenadeType{flash, molotov}}, []string{"Ramp", "Short"}},
		"a type without lineups":        {lineups.Filter{GrenadeTypes: []dbgen.GrenadeType{he}}, []string{}},
		"side":                          {lineups.Filter{Side: dbgen.TeamSideCt}, []string{"Short"}},
		"tag, normalized":               {lineups.Filter{Tags: []string{" MID "}}, []string{"Short", "Window"}},
		"all of two tags":               {lineups.Filter{Tags: []string{"exec", "mid"}}, []string{"Window"}},
		"the same tag twice":            {lineups.Filter{Tags: []string{"mid", "mid"}}, []string{"Short", "Window"}},
		"unknown tag":                   {lineups.Filter{Tags: []string{"mid", "nope"}}, []string{}},
		"a tag of somebody else":        {lineups.Filter{Tags: []string{"secret"}}, []string{}},
		"text in title or description":  {lineups.Filter{Search: " window "}, []string{"Ramp", "Window"}},
		"wildcards are plain text":      {lineups.Filter{Search: "100%"}, []string{"Window"}},
		"an underscore is no wildcard":  {lineups.Filter{Search: "W_ndow"}, []string{}},
		"map and type":                  {lineups.Filter{Map: "mirage", GrenadeTypes: []dbgen.GrenadeType{smoke}}, []string{"Window"}},
		"type and side without a match": {lineups.Filter{GrenadeTypes: []dbgen.GrenadeType{flash}, Side: dbgen.TeamSideT}, []string{}},
		"side, tag and text":            {lineups.Filter{Side: dbgen.TeamSideT, Tags: []string{"exec"}, Search: "below"}, []string{"Ramp"}},
		"everything at once": {lineups.Filter{
			Map: "mirage", GrenadeTypes: []dbgen.GrenadeType{smoke, he}, Side: dbgen.TeamSideT, Tags: []string{"mid"}, Search: "antenna",
		}, []string{"Window"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			tt.filter.Limit, tt.filter.Mine = 200, true
			page, err := svc.List(context.Background(), member(alice), tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if got := titles(page.Lineups); !slices.Equal(got, tt.want) || page.HasMore {
				t.Errorf("titles = %v (more: %v), want %v", got, page.HasMore, tt.want)
			}
		})
	}
}

func TestListPages(t *testing.T) {
	svc := filterFixture(t)

	for name, tt := range map[string]struct {
		filter lineups.Filter
		want   []string
		more   bool
	}{
		"first page":           {lineups.Filter{Limit: 2}, []string{"Vent", "Ramp"}, true},
		"last page":            {lineups.Filter{Limit: 2, Offset: 2}, []string{"Short", "Window"}, false},
		"behind the end":       {lineups.Filter{Limit: 2, Offset: 4}, []string{}, false},
		"of the filtered ones": {lineups.Filter{Limit: 1, Offset: 1, Map: "mirage"}, []string{"Short"}, true},
	} {
		t.Run(name, func(t *testing.T) {
			tt.filter.Mine = true
			page, err := svc.List(context.Background(), member(alice), tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if got := titles(page.Lineups); !slices.Equal(got, tt.want) || page.HasMore != tt.more {
				t.Errorf("titles = %v (more: %v), want %v (more: %v)", got, page.HasMore, tt.want, tt.more)
			}
		})
	}
}

func TestInvalidFilters(t *testing.T) {
	// The rules are checked before the database is needed.
	svc := newService(nil, newFakeFiles())

	for name, change := range map[string]func(*lineups.Filter){
		"unknown type":       func(f *lineups.Filter) { f.GrenadeTypes = []dbgen.GrenadeType{"decoy"} },
		"unknown side":       func(f *lineups.Filter) { f.Side = "x" },
		"malformed tag":      func(f *lineups.Filter) { f.Tags = []string{"-"} },
		"search too long":    func(f *lineups.Filter) { f.Search = strings.Repeat("ä", 101) },
		"search with a NUL":  func(f *lineups.Filter) { f.Search = "a\x00b" },
		"map is not UTF-8":   func(f *lineups.Filter) { f.Map = "\xff" },
		"no limit":           func(f *lineups.Filter) { f.Limit = 0 },
		"limit too large":    func(f *lineups.Filter) { f.Limit = 201 },
		"offset is negative": func(f *lineups.Filter) { f.Offset = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			filter := everything
			change(&filter)
			if _, err := svc.List(context.Background(), member(alice), filter); !errors.Is(err, lineups.ErrInvalidInput) {
				t.Errorf("List() = %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestTags(t *testing.T) {
	svc := filterFixture(t)

	for mapSlug, want := range map[string][]string{
		"":         {"exec", "mid", "outside", "secret"},
		"mirage":   {"exec", "mid", "secret"},
		"atlantis": {},
		"\xff":     {},
	} {
		got, err := svc.Tags(context.Background(), mapSlug)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("Tags(%q) = %v, %v, want %v", mapSlug, got, err, want)
		}
	}
}

func titles(ls []lineups.Lineup) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = l.Title
	}
	return out
}

func TestUpdateReplacesEverything(t *testing.T) {
	svc, _ := fixture(t)
	created := mustCreate(t, svc, alice, valid())
	time.Sleep(10 * time.Millisecond)

	in := lineups.Input{
		Map: "mirage", ThrowLayer: "default", TargetLayer: "default",
		Title: "Window flash", GrenadeType: dbgen.GrenadeTypeFlash, Side: dbgen.TeamSideCt,
		Technique: dbgen.ThrowTechniqueRun, Strength: dbgen.ThrowStrengthBothClicks,
		Throw: lineups.Position{X: 1, Y: 2, Z: new(3.0)}, Target: lineups.Position{X: 4, Y: 5, Z: new(6.0)},
		Pitch: 45, Yaw: -170, Tags: []string{"mid"},
	}
	got, err := svc.Update(context.Background(), member(alice), created.ID, in)

	if err != nil {
		t.Fatal(err)
	}
	if got.ID != created.ID || got.OwnerID != alice || got.Map != "mirage" || got.Title != "Window flash" || got.Description != "" ||
		got.GrenadeType != dbgen.GrenadeTypeFlash || got.Side != dbgen.TeamSideCt || got.Technique != dbgen.ThrowTechniqueRun ||
		got.Strength != dbgen.ThrowStrengthBothClicks || !samePosition(got.Throw, in.Throw) || !samePosition(got.Target, in.Target) ||
		got.Pitch != 45 || got.Yaw != -170 || !slices.Equal(got.Tags, []string{"mid"}) {
		t.Errorf("Update() = %+v", got)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("created %v -> %v, updated %v -> %v; want created kept and updated moved forward", created.CreatedAt, got.CreatedAt, created.UpdatedAt, got.UpdatedAt)
	}
	again, _ := svc.Get(context.Background(), member(alice), created.ID)
	if again.Title != "Window flash" || !slices.Equal(again.Tags, []string{"mid"}) {
		t.Errorf("stored lineup = %+v", again)
	}
}

func TestAFailedUpdateChangesNothing(t *testing.T) {
	svc, _ := fixture(t)
	created := mustCreate(t, svc, alice, valid())

	tests := map[string]func(*lineups.Input){
		"a rule of the data is broken (caught before the database)": func(in *lineups.Input) { in.Title = "" },
		"a layer does not exist (caught in the transaction)":        func(in *lineups.Input) { in.TargetLayer = "no-such-layer" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			in := valid()
			in.Title = "Changed"
			change(&in)

			if _, err := svc.Update(context.Background(), member(alice), created.ID, in); !errors.Is(err, lineups.ErrInvalidInput) {
				t.Fatalf("Update() = %v, want ErrInvalidInput", err)
			}

			still, _ := svc.Get(context.Background(), member(alice), created.ID)
			if still.Title != "Vent smoke" {
				t.Errorf("title = %q, want it unchanged", still.Title)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	created := mustCreate(t, svc, alice, valid())

	if err := svc.Delete(ctx, member(alice), created.ID); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Get(ctx, member(alice), created.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("Get() after deleting = %v, want ErrNotFound", err)
	}
	if err := svc.Delete(ctx, member(alice), created.ID); !errors.Is(err, lineups.ErrNotFound) {
		t.Errorf("a second Delete() = %v, want ErrNotFound", err)
	}
	var links, tags int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM lineup_tags), (SELECT count(*) FROM tags)`).Scan(&links, &tags); err != nil {
		t.Fatal(err)
	}
	if links != 0 || tags != 2 {
		t.Errorf("links = %d, tags = %d, want the links gone and the tags kept", links, tags)
	}
}

func TestValidation(t *testing.T) {
	svc, pool := fixture(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE maps SET active = false WHERE slug = 'train'`); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		change func(*lineups.Input)
		want   string
	}{
		{"empty title", func(in *lineups.Input) { in.Title = "" }, "title must not be empty"},
		{"blank title", func(in *lineups.Input) { in.Title = " \t " }, "title must not be empty"},
		{"too long title", func(in *lineups.Input) { in.Title = strings.Repeat("a", 121) }, "at most 120 characters"},
		{"too long description", func(in *lineups.Input) { in.Description = strings.Repeat("a", 4001) }, "at most 4000 characters"},
		{"unknown grenade type", func(in *lineups.Input) { in.GrenadeType = "decoy" }, "unknown grenade type"},
		{"unknown side", func(in *lineups.Input) { in.Side = "both" }, "unknown side"},
		{"unknown technique", func(in *lineups.Input) { in.Technique = "flying" }, "unknown technique"},
		{"unknown strength", func(in *lineups.Input) { in.Strength = "gentle" }, "unknown throw strength"},
		{"pitch too high", func(in *lineups.Input) { in.Pitch = 90.1 }, "pitch must be between"},
		{"pitch too low", func(in *lineups.Input) { in.Pitch = -90.1 }, "pitch must be between"},
		{"pitch is NaN", func(in *lineups.Input) { in.Pitch = math.NaN() }, "pitch must be between"},
		{"yaw too high", func(in *lineups.Input) { in.Yaw = 180.1 }, "yaw must be between"},
		{"yaw too low", func(in *lineups.Input) { in.Yaw = -180.1 }, "yaw must be between"},
		{"throw x too large", func(in *lineups.Input) { in.Throw.X = 100001 }, "coordinates must be numbers"},
		{"throw y is NaN", func(in *lineups.Input) { in.Throw.Y = math.NaN() }, "coordinates must be numbers"},
		{"throw z is infinite", func(in *lineups.Input) { in.Throw.Z = new(math.Inf(1)) }, "coordinates must be numbers"},
		{"target x too small", func(in *lineups.Input) { in.Target.X = -100001 }, "coordinates must be numbers"},
		{"target y is NaN", func(in *lineups.Input) { in.Target.Y = math.NaN() }, "coordinates must be numbers"},
		{"target z is infinite", func(in *lineups.Input) { in.Target.Z = new(math.Inf(-1)) }, "coordinates must be numbers"},
		{"tag with capital letters is fine but one with a symbol is not", func(in *lineups.Input) { in.Tags = []string{"a$"} }, "the tag"},
		{"empty tag", func(in *lineups.Input) { in.Tags = []string{"  "} }, "the tag"},
		{"too long tag", func(in *lineups.Input) { in.Tags = []string{strings.Repeat("a", 33)} }, "the tag"},
		{"too many tags", func(in *lineups.Input) {
			in.Tags = []string{"t01", "t02", "t03", "t04", "t05", "t06", "t07", "t08", "t09", "t10", "t11"}
		}, "at most 10 tags"},
		{"unknown map", func(in *lineups.Input) { in.Map = "atlantis" }, `unknown map "atlantis"`},
		{"inactive map", func(in *lineups.Input) { in.Map = "train"; in.ThrowLayer = "default"; in.TargetLayer = "default" }, `unknown map "train"`},
		{"unknown throw layer", func(in *lineups.Input) { in.ThrowLayer = "cellar" }, `no layer "cellar"`},
		{"unknown target layer", func(in *lineups.Input) { in.TargetLayer = "cellar" }, `no layer "cellar"`},
		{"a layer of another map", func(in *lineups.Input) { in.Map = "mirage"; in.TargetLayer = "lower" }, `no layer "lower"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid()
			tt.change(&in)

			_, err := svc.Create(ctx, alice, in)

			if !errors.Is(err, lineups.ErrInvalidInput) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Create() = %v, want ErrInvalidInput containing %q", err, tt.want)
			}
		})
	}

	t.Run("the boundaries are valid", func(t *testing.T) {
		in := valid()
		in.Title = strings.Repeat("ä", 120) // 120 characters, more than 120 bytes
		in.Description = strings.Repeat("a", 4000)
		in.Pitch, in.Yaw = 90, -180
		in.Throw = lineups.Position{X: 100000, Y: -100000, Z: new(100000.0)}
		in.Target = lineups.Position{X: -100000, Y: 100000, Z: new(-100000.0)}
		in.Tags = []string{"a", strings.Repeat("a", 32), "t01", "t02", "t03", "t04", "t05", "t06", "t07", "t08"}
		if _, err := svc.Create(ctx, alice, in); err != nil {
			t.Errorf("Create() = %v, want nil", err)
		}
	})

	t.Run("tags are normalized, deduplicated and sorted", func(t *testing.T) {
		in := valid()
		in.Tags = []string{" Retake ", "b site", "retake", "A-Execute", "b site"}
		got := mustCreate(t, svc, alice, in)
		if want := []string{"a-execute", "b site", "retake"}; !slices.Equal(got.Tags, want) {
			t.Errorf("tags = %v, want %v", got.Tags, want)
		}
	})
}

func TestADatabaseFailureIsReported(t *testing.T) {
	_, pool := fixture(t)
	ctx := context.Background()
	seed := newService(pool, newFakeFiles())
	existing := mustCreate(t, seed, alice, valid())
	in := valid()

	sweep := func(name string, op func(*lineups.Service) error) {
		t.Run(name, func(t *testing.T) {
			testutil.SweepDBFaults(t, pool, func(db *testutil.FaultDB) error { return op(newService(db, newFakeFiles())) })
		})
	}
	sweep("create", func(s *lineups.Service) error { _, err := s.Create(ctx, alice, in); return err })
	sweep("create several", func(s *lineups.Service) error {
		_, err := s.CreateAll(ctx, alice, []lineups.Input{in, in})
		return err
	})
	sweep("update", func(s *lineups.Service) error { _, err := s.Update(ctx, member(alice), existing.ID, in); return err })
	sweep("get", func(s *lineups.Service) error { _, err := s.Get(ctx, member(alice), existing.ID); return err })
	sweep("list", func(s *lineups.Service) error { _, err := s.List(ctx, member(alice), everything); return err })
	sweep("tags", func(s *lineups.Service) error { _, err := s.Tags(ctx, ""); return err })
	sweep("add media", func(s *lineups.Service) error {
		_, err := s.AddMedia(ctx, member(alice), existing.ID, picture)
		return err
	})
	media, err := seed.AddMedia(ctx, member(alice), existing.ID, picture)
	if err != nil {
		t.Fatal(err)
	}
	sweep("read media", func(s *lineups.Service) error {
		// The services of the sweep start without files, so finding the row is the end.
		_, err := s.ReadMedia(ctx, existing.ID, media.ID)
		if errors.Is(err, lineups.ErrNotFound) {
			return nil
		}
		return err
	})
	sweep("delete media", func(s *lineups.Service) error { return s.DeleteMedia(ctx, member(alice), existing.ID, media.ID) })
	sweep("delete", func(s *lineups.Service) error { return s.Delete(ctx, member(alice), existing.ID) })
}

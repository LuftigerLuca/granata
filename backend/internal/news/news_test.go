package news_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LuftigerLuca/granata/backend/internal/db"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
	"github.com/LuftigerLuca/granata/backend/internal/news"
	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
	"github.com/LuftigerLuca/granata/backend/internal/strats"
	"github.com/LuftigerLuca/granata/backend/internal/testutil"
)

var (
	alice = uuid.MustParse("00000000-0000-0000-0000-0000000000a1")
	bobby = uuid.MustParse("00000000-0000-0000-0000-0000000000b2")
	carol = uuid.MustParse("00000000-0000-0000-0000-0000000000c3")
	ctx   = context.Background()
)

// noFiles stands in for the storage of the lineups, which have no images here.
type noFiles struct{ lineups.Files }

// library is a seeded database with three users, whose last visit has just ended.
type library struct {
	t       *testing.T
	pool    *pgxpool.Pool
	lineups *lineups.Service
	strats  *strats.Service
	// minute is when the next content was added, counted from the end of the last visit.
	minute int
}

func newLibrary(t *testing.T) *library {
	t.Helper()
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
	l := &library{t: t, pool: pool, lineups: lineups.NewService(pool, noFiles{}, nil), strats: strats.NewService(pool)}
	for id, name := range map[uuid.UUID]string{alice: "alice", bobby: "bobby", carol: "carol"} {
		l.exec(`INSERT INTO users (id, username, password_hash) VALUES ($1, $2, 'hash')`, id, name)
	}
	return l
}

func (l *library) exec(sql string, args ...any) {
	l.t.Helper()
	if _, err := l.pool.Exec(ctx, sql, args...); err != nil {
		l.t.Fatal(err)
	}
}

// added dates content a minute after what was added before.
func (l *library) added(table string, id uuid.UUID, err error) uuid.UUID {
	l.t.Helper()
	if err != nil {
		l.t.Fatal(err)
	}
	l.minute++
	l.exec(fmt.Sprintf(`UPDATE %s SET created_at = (SELECT news_since FROM users WHERE id = $1) + $2 * interval '1 minute' WHERE id = $3`, table), alice, l.minute, id)
	return id
}

func (l *library) lineup(owner uuid.UUID, mapSlug, title string) uuid.UUID {
	l.t.Helper()
	created, err := l.lineups.Create(ctx, owner, lineups.Input{
		Map: mapSlug, ThrowLayer: "default", TargetLayer: "default", Title: title,
		GrenadeType: dbgen.GrenadeTypeSmoke, Side: dbgen.TeamSideT, Technique: dbgen.ThrowTechniqueJump, Strength: dbgen.ThrowStrengthLeftClick,
		Throw: lineups.Position{X: 1, Y: 2}, Target: lineups.Position{X: 3, Y: 4},
	})
	return l.added("lineups", created.ID, err)
}

func (l *library) set(owner uuid.UUID, mapSlug, name string) uuid.UUID {
	l.t.Helper()
	created, err := l.lineups.CreateSet(ctx, owner, mapSlug, lineups.SetInput{Name: name})
	return l.added("lineup_sets", created.ID, err)
}

func (l *library) strat(owner uuid.UUID, mapSlug, name string) uuid.UUID {
	l.t.Helper()
	created, err := l.strats.Create(ctx, owner, strats.New{Map: mapSlug, Side: dbgen.TeamSideT, Text: strats.Text{Name: name}}, stratplan.New())
	return l.added("strats", created.ID, err)
}

// expect checks the news of Alice and returns them.
func (l *library) expect(total int, want ...string) news.News {
	l.t.Helper()
	got, err := news.NewService(l.pool).List(ctx, alice)
	if err != nil {
		l.t.Fatal(err)
	}
	texts := []string{}
	for _, e := range got.Entries {
		texts = append(texts, fmt.Sprintf("%s %s x%d %s by %s", e.Kind, e.Title, e.Count, e.Map, e.Owner))
	}
	if got.Total != total || !reflect.DeepEqual(texts, append([]string{}, want...)) {
		l.t.Errorf("news = %d %q, want %d %q", got.Total, texts, total, want)
	}
	return got
}

func TestList(t *testing.T) {
	l := newLibrary(t)
	l.expect(0)

	old := l.set(bobby, "nuke", "Old")
	l.exec(`UPDATE lineup_sets SET created_at = (SELECT news_since FROM users WHERE id = $1) WHERE id = $2`, alice, old)
	l.lineup(alice, "nuke", "Mine")
	l.set(alice, "nuke", "Mine")
	l.strat(alice, "nuke", "Mine")
	l.expect(0)

	set := l.set(bobby, "nuke", "Ramp")
	strat := l.strat(carol, "mirage", "Rush")
	lineup := l.lineup(bobby, "nuke", "Vent smoke")
	got := l.expect(3, "lineup Vent smoke x1 nuke by bobby", "strat Rush x1 mirage by carol", "set Ramp x1 nuke by bobby")
	for i, id := range []uuid.UUID{lineup, strat, set} {
		if got.Entries[i].ID != id || got.Entries[i].CreatedAt.IsZero() {
			t.Errorf("entry %d = %+v, want the id %v and a time", i, got.Entries[i], id)
		}
	}
}

func TestSeveralLineupsAreOneEntry(t *testing.T) {
	l := newLibrary(t)
	l.lineup(bobby, "mirage", "First")
	l.lineup(bobby, "nuke", "Elsewhere")
	l.lineup(carol, "mirage", "Of Carol")
	newest := l.lineup(bobby, "mirage", "Second")

	got := l.expect(3, "lineup Second x2 mirage by bobby", "lineup Of Carol x1 mirage by carol", "lineup Elsewhere x1 nuke by bobby")
	if got.Entries[0].ID != newest {
		t.Errorf("the entry has the id %v, want the newest lineup %v", got.Entries[0].ID, newest)
	}
}

func TestCopiesAreNew(t *testing.T) {
	l := newLibrary(t)
	original := l.strat(alice, "nuke", "Rush")
	created, err := l.strats.Copy(ctx, bobby, original)
	l.added("strats", created.ID, err)
	l.expect(1, "strat Rush x1 nuke by bobby")
}

func TestInactiveMapsHaveNoNews(t *testing.T) {
	l := newLibrary(t)
	l.lineup(bobby, "nuke", "Hidden")
	l.set(bobby, "nuke", "Hidden")
	l.strat(bobby, "nuke", "Hidden")
	l.set(bobby, "mirage", "Shown")
	l.exec(`UPDATE maps SET active = false WHERE slug = 'nuke'`)
	l.expect(1, "set Shown x1 mirage by bobby")
}

func TestOnlyTheNewestEntriesAreListed(t *testing.T) {
	l := newLibrary(t)
	var want []string
	for i := range news.MaxEntries + 2 {
		l.set(bobby, "nuke", fmt.Sprint(i))
		want = append([]string{fmt.Sprintf("set %d x1 nuke by bobby", i)}, want...)
	}
	l.expect(news.MaxEntries+2, want[:news.MaxEntries]...)
}

func TestDatabaseFailures(t *testing.T) {
	l := newLibrary(t)
	testutil.SweepDBFaults(t, l.pool, func(db *testutil.FaultDB) error {
		_, err := news.NewService(db).List(ctx, alice)
		return err
	})
}

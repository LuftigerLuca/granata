package stratplan_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/stratplan"
)

var layers = []string{"default", "lower"}

func isGrenade(t string) bool { return t == "smoke" || t == "flash" }

func at(x, y float64) stratplan.Point { return stratplan.Point{X: x, Y: y, Layer: "default"} }

func smoke(slot int) stratplan.Throw {
	return stratplan.Throw{ID: uuid.New(), Slot: slot, GrenadeType: "smoke", From: at(1, 2), To: at(3, 4)}
}

// full is a plan that uses everything up to the limits.
func full() stratplan.Plan {
	p := stratplan.New()
	phase := stratplan.Phase{
		ID: uuid.New(), Name: strings.Repeat("ä", 60), Note: strings.Repeat("ä", 1000),
		Moves:   []stratplan.Move{{Slot: 1, Note: strings.Repeat("ä", 300), Path: slices.Repeat([]stratplan.Point{at(-100000, 100000)}, 100), View: new(-180.0)}, {Slot: 2, View: new(180.0)}},
		Enemies: []stratplan.Enemy{{ID: uuid.New(), Position: stratplan.Point{Layer: "lower"}, Text: strings.Repeat("ä", 100)}},
		Bomb:    stratplan.Bomb{Carrier: new(5), Planted: new(at(1, 1))},
	}
	for range 10 {
		phase.Throws = append(phase.Throws, smoke(1), smoke(2))
	}
	p.Players[0].Name = strings.Repeat("ä", 40)
	p.Phases = append(p.Phases, phase)
	return p
}

func TestNewIsATeamWithOneEmptyPhase(t *testing.T) {
	p := stratplan.New()
	if len(p.Players) != 5 || p.Players[0].Slot != 1 || p.Players[4].Slot != 5 || len(p.Phases) != 1 || p.Phases[0].ID == uuid.Nil {
		t.Errorf("New() = %+v", p)
	}
	if err := p.Validate(layers, isGrenade); err != nil {
		t.Errorf("Validate() = %v", err)
	}
}

func TestValidPlans(t *testing.T) {
	noPlayers := stratplan.Plan{Phases: []stratplan.Phase{{ID: uuid.New()}}}
	for name, p := range map[string]stratplan.Plan{"full": full(), "without players": noPlayers} {
		if err := p.Validate(layers, isGrenade); err != nil {
			t.Errorf("%s: Validate() = %v", name, err)
		}
	}
}

func TestInvalidPlans(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(p *stratplan.Plan, phase *stratplan.Phase)
		want   string
	}{
		"slot 0":              {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Players[0].Slot = 0 }, "slot of their own"},
		"slot 6":              {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Players[0].Slot = 6 }, "slot of their own"},
		"a slot twice":        {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Players[0].Slot = 2 }, "slot of their own"},
		"a long player name":  {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Players[0].Name += "x" }, "name of a player must have at most 40"},
		"a zero byte":         {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Players[0].Name = "\x00" }, "must be valid text"},
		"broken text":         {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Players[0].Name = "\xff" }, "must be valid text"},
		"no phases":           {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Phases = nil }, "between 1 and 20 phases"},
		"too many phases":     {func(p *stratplan.Plan, _ *stratplan.Phase) { p.Phases = make([]stratplan.Phase, 21) }, "between 1 and 20 phases"},
		"a phase id twice":    {func(p *stratplan.Plan, phase *stratplan.Phase) { phase.ID = p.Phases[0].ID }, "phase 2: invalid plan: the id"},
		"a long phase name":   {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Name += "x" }, "name of a phase"},
		"a long phase note":   {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Note += "x" }, "note of a phase"},
		"two moves":           {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[1].Slot = 1 }, "one path"},
		"a move of nobody":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[1].Slot = 6 }, "no player with the slot 6"},
		"a long move note":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].Note += "x" }, "note of a player"},
		"a long path":         {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].Path = make([]stratplan.Point, 101) }, "at most 100 points"},
		"a point far away":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].Path[3].X = 100001 }, "coordinates"},
		"a point nowhere":     {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].Path[3].Y = math.NaN() }, "coordinates"},
		"an unknown layer":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].Path[3].Layer = "roof" }, `no layer "roof"`},
		"a view above":        {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].View = new(180.5) }, "view"},
		"a view below":        {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Moves[0].View = new(-181.0) }, "view"},
		"too many throws":     {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Throws = append(phase.Throws, smoke(1)) }, "at most 10 grenades"},
		"a throw of nobody":   {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Throws[0].Slot = 6 }, "no player with the slot 6"},
		"a throw id twice":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Throws[0].ID = phase.Throws[1].ID }, "used twice"},
		"an unknown grenade":  {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Throws[0].GrenadeType = "duck" }, `grenade type "duck"`},
		"a throw from afar":   {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Throws[0].From.Layer = "" }, "no layer"},
		"a throw to nowhere":  {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Throws[0].To.Layer = "" }, "no layer"},
		"too many enemies":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Enemies = make([]stratplan.Enemy, 11) }, "at most 10 enemies"},
		"an enemy id twice":   {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Enemies[0].ID = phase.ID }, "used twice"},
		"an enemy nowhere":    {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Enemies[0].Position.Layer = "" }, "no layer"},
		"a long enemy text":   {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Enemies[0].Text += "x" }, "text of an enemy"},
		"the bomb on nobody":  {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Bomb.Carrier = new(6) }, "no player with the slot 6"},
		"the bomb is nowhere": {func(_ *stratplan.Plan, phase *stratplan.Phase) { phase.Bomb.Planted.Layer = "" }, "no layer"},
	} {
		p := full()
		tc.change(&p, &p.Phases[1])
		if err := p.Validate(layers, isGrenade); !errors.Is(err, stratplan.ErrInvalid) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: Validate() = %v, want ErrInvalid containing %q", name, err, tc.want)
		}
	}
}

func TestTheLineupsOfThrows(t *testing.T) {
	a, gone := uuid.New(), uuid.New()
	p := full()
	throws := p.Phases[1].Throws
	throws[0].LineupID = uuid.NullUUID{UUID: a, Valid: true}
	throws[1].LineupID = uuid.NullUUID{UUID: gone, Valid: true}
	throws[2].LineupID = uuid.NullUUID{UUID: a, Valid: true}
	if got := p.LineupIDs(); !slices.Equal(got, []uuid.UUID{a, gone}) {
		t.Errorf("LineupIDs() = %v, want each once", got)
	}

	before := throws[1]
	p.UseLineups(map[uuid.UUID]stratplan.Lineup{a: {Title: "Window", GrenadeType: "flash", From: at(7, 8), To: at(9, 10)}})

	if got := throws[0]; got.LineupTitle != "Window" || got.GrenadeType != "flash" || got.From != at(7, 8) || got.To != at(9, 10) || got.LineupID.UUID != a {
		t.Errorf("the throw with a lineup = %+v, want the data of the lineup", got)
	}
	before.LineupID = uuid.NullUUID{}
	if throws[1] != before {
		t.Errorf("the throw whose lineup is gone = %+v, want %+v", throws[1], before)
	}
}

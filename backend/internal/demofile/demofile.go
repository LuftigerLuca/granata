// Package demofile reads the grenade throws and the rounds from CS2 demos. This file connects
// the parser library, throw.go and round.go have the rules. What a demo contains is described
// in docs/demo-import.md.
package demofile

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/golang/geo/r3"
	dem "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/events"
	"github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs/msg"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// Reasons in the file why a demo cannot be read to its end.
var (
	ErrIncomplete = errors.New("the demo ends too early, the download was probably not finished")
	ErrDamaged    = errors.New("the demo is damaged")
)

const (
	// TicksPerSecond is the same for every CS2 demo.
	TicksPerSecond = 64
	// minDuckAmount is from where on a player counts as crouching, from 0 to 1.
	minDuckAmount = 0.5
)

// Demo is what Granata needs from a demo.
type Demo struct {
	// Map is the name in the game, such as "de_mirage".
	Map    string
	Throws []Throw
	// Rounds are the rounds that were read to their end, without the warmup.
	Rounds []Round
}

// grenadeTypes are the grenades that a lineup can have. Decoys are left out.
var grenadeTypes = map[common.EquipmentType]dbgen.GrenadeType{
	common.EqSmoke:      dbgen.GrenadeTypeSmoke,
	common.EqFlash:      dbgen.GrenadeTypeFlash,
	common.EqHE:         dbgen.GrenadeTypeHe,
	common.EqMolotov:    dbgen.GrenadeTypeMolotov,
	common.EqIncendiary: dbgen.GrenadeTypeMolotov,
}

var sides = map[common.Team]dbgen.TeamSide{
	common.TeamTerrorists:        dbgen.TeamSideT,
	common.TeamCounterTerrorists: dbgen.TeamSideCt,
}

// Parse reads a demo to its end. With ErrIncomplete and ErrDamaged it returns what it
// found before the problem.
func Parse(ctx context.Context, r io.Reader) (Demo, error) {
	p := dem.NewParser(r)
	defer func() { _ = p.Close() }()
	c := collector{
		game:      p.GameState(),
		round:     1,
		histories: map[*common.Player][]sample{},
		flying:    map[common.UniqueID]*flight{},
		ids:       map[*common.Player]int{},
	}
	p.RegisterNetMessageHandler(func(m *msg.CSVCMsg_ServerInfo) { c.mapName = m.GetMapName() })
	p.RegisterEventHandler(c.roundStart)
	p.RegisterEventHandler(c.roundEnd)
	p.RegisterEventHandler(c.bombPlanted)
	p.RegisterEventHandler(c.frameDone)
	p.RegisterEventHandler(c.thrown)
	p.RegisterEventHandler(c.exploded)
	p.RegisterEventHandler(c.fireStarted)
	p.RegisterEventHandler(c.destroyed)

	err := p.ParseToEnd(ctx)
	demo := Demo{Map: c.mapName, Throws: landed(c.flights, c.fires), Rounds: c.rounds}
	switch {
	case errors.Is(err, dem.ErrUnexpectedEndOfDemo):
		return demo, ErrIncomplete
	case errors.Is(err, dem.ErrDecodeFailed), errors.Is(err, dem.ErrInvalidFileType):
		return demo, fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	return demo, err
}

// collector follows the players and their grenades through a demo.
type collector struct {
	game      *dem.GameState
	mapName   string
	round     int
	histories map[*common.Player][]sample
	flying    map[common.UniqueID]*flight
	flights   []*flight
	fires     []fire
	// ids numbers the players.
	ids map[*common.Player]int
	// recorder has the current round, or is nil between two rounds and in the warmup.
	recorder *recorder
	// roundOver says that the round ended in the current frame.
	roundOver bool
	rounds    []Round
}

func (c *collector) roundStart(events.RoundStart) {
	c.round = c.game.TotalRoundsPlayed() + 1
	c.recorder, c.roundOver = nil, false
	if !c.game.IsWarmupPeriod() {
		c.recorder = newRecorder(c.round, c.game.IngameTick())
	}
}

// roundEnd leaves the rest to frameDone: the death that ends a round is only visible in the players
// when the frame is complete.
func (c *collector) roundEnd(events.RoundEnd) { c.roundOver = true }

func (c *collector) bombPlanted(events.BombPlanted) {
	if c.recorder != nil {
		c.recorder.round.Plant = &Plant{Tick: c.game.IngameTick(), Position: toPosition(c.game.Bomb().Position())}
	}
}

// frameDone remembers the state of every player.
func (c *collector) frameDone(events.FrameDone) {
	var states []playerState
	carrier := c.game.Bomb().Carrier
	for _, player := range c.game.Participants().Playing() {
		state := playerState{id: c.id(player), name: player.Name, side: sides[player.Team], bomb: player == carrier}
		if player.IsAlive() && player.PlayerPawnEntity() != nil {
			s := c.sample(player)
			c.histories[player] = remember(c.histories[player], s)
			state.alive = true
			state.point = TrackPoint{Tick: s.tick, Position: s.position, Yaw: normalizeAngle(float64(player.ViewDirectionX()))}
		}
		states = append(states, state)
	}
	if c.recorder != nil && c.recorder.isRunning(c.game.IsFreezetimePeriod()) {
		c.recorder.frame(c.game.IngameTick(), states)
		if c.roundOver {
			c.rounds = addRound(c.rounds, c.recorder.end(c.game.IngameTick()))
			c.recorder = nil
		}
	}
}

// id returns the number of a player, starting with 1.
func (c *collector) id(player *common.Player) int {
	if c.ids[player] == 0 {
		c.ids[player] = len(c.ids) + 1
	}
	return c.ids[player]
}

func (c *collector) sample(player *common.Player) sample {
	s := sample{
		tick:     c.game.IngameTick(),
		position: toPosition(player.Position()),
		onGround: !player.IsAirborne(),
		strength: -1,
	}
	if v, ok := player.PlayerPawnEntity().PropertyValue("m_pMovementServices.m_flDuckAmount"); ok {
		s.ducked = v.Float() > minDuckAmount
	}
	if weapon := player.ActiveWeapon(); weapon != nil && weapon.Class() == common.EqClassGrenade && weapon.Entity != nil {
		if v, ok := weapon.Entity.PropertyValue("m_flThrowStrength"); ok {
			s.strength = float64(v.Float())
		}
		if v, ok := weapon.Entity.PropertyValue("m_bJumpThrow"); ok {
			s.jumpThrow = v.BoolVal()
		}
	}
	return s
}

func (c *collector) thrown(e events.GrenadeProjectileThrow) {
	player, weapon := e.Projectile.Thrower, e.Projectile.WeaponInstance
	if player == nil || weapon == nil {
		return
	}
	grenadeType, isLineup := grenadeTypes[weapon.Type]
	side, isPlaying := sides[player.Team]
	if !isLineup || !isPlaying || player.PlayerPawnEntity() == nil || c.game.IsWarmupPeriod() {
		return
	}
	m := analyze(remember(c.histories[player], c.sample(player)))
	f := &flight{thrower: player, throw: Throw{
		Round: c.round, Tick: c.game.IngameTick(), Player: player.Name, PlayerID: c.id(player),
		GrenadeType: grenadeType, Side: side, Technique: m.technique, Strength: m.strength,
		Position: m.position,
		Pitch:    normalizeAngle(float64(player.ViewDirectionY())),
		Yaw:      normalizeAngle(float64(player.ViewDirectionX())),
	}}
	c.flying[e.Projectile.UniqueID()] = f
	c.flights = append(c.flights, f)
}

// exploded gets smokes, flashbangs and HE grenades at the moment they go off.
func (c *collector) exploded(e events.GrenadeEventIf) {
	base := e.Base()
	switch e.(type) {
	case events.SmokeStart, events.FlashExplode, events.HeExplode:
		if base.Projectile != nil {
			c.ended(base.Projectile, toPosition(base.Position))
		}
	}
}

// destroyed is the end of every other flight: molotovs, and all grenades in the demos of
// the first beta, which lack the other events.
func (c *collector) destroyed(e events.GrenadeProjectileDestroy) {
	if path := e.Projectile.Trajectory; len(path) > 0 {
		c.ended(e.Projectile, toPosition(path[len(path)-1].Position))
	}
	delete(c.flying, e.Projectile.UniqueID())
}

func (c *collector) ended(projectile *common.GrenadeProjectile, target Position) {
	f, ok := c.flying[projectile.UniqueID()]
	if !ok {
		return
	}
	var path []Position
	for _, entry := range projectile.Trajectory {
		// The library reports the start of the flight twice.
		if point := toPosition(entry.Position); len(path) == 0 || point != path[len(path)-1] {
			path = append(path, point)
		}
	}
	f.end(c.game.IngameTick(), target, path)
}

func (c *collector) fireStarted(e events.InfernoStart) {
	c.fires = append(c.fires, fire{thrower: e.Inferno.Thrower(), tick: c.game.IngameTick(), position: toPosition(e.Inferno.Entity.Position())})
}

func toPosition(v r3.Vector) Position { return Position{X: v.X, Y: v.Y, Z: v.Z} }

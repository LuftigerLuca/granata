package demos

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/demoround"
)

// Round is a round of a demo that can become a strat. All times are in seconds since the end of
// the freeze time.
type Round struct {
	Number   int
	Duration float64
	// Planted is when the bomb was planted, or nil.
	Planted *float64
}

// RoundDetails is a round with what everybody did in it.
type RoundDetails struct {
	Round
	// PlantedAt is where the bomb was planted, or nil.
	PlantedAt *RoundPosition
	Players   []RoundPlayer
	Throws    []RoundThrow
}

// RoundPosition is a place seen from above. Layer is the slug of a layer of the map.
type RoundPosition struct {
	X, Y  float64
	Layer string
}

// RoundPlayer is a player in a round. The times are as in demoround.Player.
type RoundPlayer struct {
	ID      int
	Name    string
	Side    dbgen.TeamSide
	Died    *float64
	Carried []RoundSpan
	Path    []RoundPoint
}

// RoundSpan is a time from one moment to another.
type RoundSpan struct{ From, To float64 }

// RoundPoint is where a player was at a moment and where they looked.
type RoundPoint struct {
	Time float64
	RoundPosition
	Yaw float64
}

// RoundThrow is a grenade throw in a round.
type RoundThrow struct {
	PlayerID    int
	Time        float64
	GrenadeType dbgen.GrenadeType
	From, To    RoundPosition
	// Match is the lineup of the library that the throw repeats, or nil if there is none.
	Match *Match
}

// Rounds returns the rounds of a demo of the owner in their order.
func (s *Service) Rounds(ctx context.Context, owner, id uuid.UUID) ([]Round, error) {
	if _, err := s.Get(ctx, owner, id); err != nil {
		return nil, err
	}
	rows, err := s.q.ListDemoRounds(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list rounds: %w", err)
	}
	rounds := make([]Round, len(rows))
	for i, row := range rows {
		rounds[i] = toRound(row)
	}
	return rounds, nil
}

// Round returns a round of a demo of the owner.
func (s *Service) Round(ctx context.Context, owner, id uuid.UUID, number int32) (RoundDetails, error) {
	throws, err := s.Throws(ctx, owner, id)
	if err != nil {
		return RoundDetails{}, err
	}
	found, err := s.q.GetDemoRound(ctx, dbgen.GetDemoRoundParams{DemoID: id, Number: number})
	if errors.Is(err, pgx.ErrNoRows) {
		return RoundDetails{}, ErrNotFound
	}
	if err != nil {
		return RoundDetails{}, fmt.Errorf("get round: %w", err)
	}

	row := found.DemoRound
	seconds := func(tick int) float64 { return secondsSince(row.FreezeEndTick, tick) }
	details := RoundDetails{
		Round: toRound(dbgen.ListDemoRoundsRow{
			Number: row.Number, FreezeEndTick: row.FreezeEndTick, EndTick: row.EndTick, PlantedTick: row.PlantedTick,
		}),
		Players: make([]RoundPlayer, len(row.Players)),
	}
	if row.PlantedTick.Valid {
		details.PlantedAt = &RoundPosition{X: row.PlantedX.Float64, Y: row.PlantedY.Float64, Layer: found.PlantedLayerSlug}
	}
	for i, p := range row.Players {
		player := RoundPlayer{
			ID: p.ID, Name: p.Name, Side: dbgen.TeamSide(p.Side),
			Carried: make([]RoundSpan, len(p.Carried)), Path: make([]RoundPoint, len(p.Path)),
		}
		if p.Died != nil {
			player.Died = new(seconds(*p.Died))
		}
		for j, c := range p.Carried {
			player.Carried[j] = RoundSpan{From: seconds(c.From), To: seconds(c.To)}
		}
		for j, at := range p.Path {
			player.Path[j] = RoundPoint{Time: seconds(at.Tick), RoundPosition: RoundPosition{X: at.X, Y: at.Y, Layer: at.Layer}, Yaw: at.Yaw}
		}
		details.Players[i] = player
	}
	for _, t := range throws {
		// The number of the round is not enough: a grenade can be thrown after the end.
		if t.Tick < int(row.FreezeEndTick) || t.Tick > int(row.EndTick) {
			continue
		}
		details.Throws = append(details.Throws, RoundThrow{
			PlayerID: t.PlayerID, Time: seconds(t.Tick), GrenadeType: t.GrenadeType,
			From:  RoundPosition{X: t.Position.X, Y: t.Position.Y, Layer: t.ThrowLayer},
			To:    RoundPosition{X: t.Target.X, Y: t.Target.Y, Layer: t.TargetLayer},
			Match: t.Match,
		})
	}
	return details, nil
}

func toRound(row dbgen.ListDemoRoundsRow) Round {
	round := Round{Number: int(row.Number), Duration: secondsSince(row.FreezeEndTick, int(row.EndTick))}
	if row.PlantedTick.Valid {
		round.Planted = new(secondsSince(row.FreezeEndTick, int(row.PlantedTick.Int32)))
	}
	return round
}

func secondsSince(start int32, tick int) float64 {
	return float64(tick-int(start)) / demofile.TicksPerSecond
}

// storeRounds stores the rounds with simplified paths on the layers of the map.
func storeRounds(ctx context.Context, q *dbgen.Queries, demo uuid.UUID, layerOf func(float64) dbgen.MapLayer, rounds []demofile.Round) error {
	for _, r := range rounds {
		//nolint:gosec // rounds and ticks are far below the limit
		params := dbgen.CreateDemoRoundParams{
			DemoID: demo, Number: int32(r.Number),
			StartTick: int32(r.Start), FreezeEndTick: int32(r.FreezeEnd), EndTick: int32(r.End),
			Players: make([]demoround.Player, len(r.Players)),
		}
		if r.Plant != nil {
			at := r.Plant.Position
			params.PlantedTick = pgtype.Int4{Int32: int32(r.Plant.Tick), Valid: true} //nolint:gosec // far below the limit
			params.PlantedX = pgtype.Float8{Float64: at.X, Valid: true}
			params.PlantedY = pgtype.Float8{Float64: at.Y, Valid: true}
			params.PlantedZ = pgtype.Float8{Float64: at.Z, Valid: true}
			params.PlantedLayerID = uuid.NullUUID{UUID: layerOf(at.Z).ID, Valid: true}
		}
		for i, p := range r.Players {
			track := make([]demoround.Point, len(p.Track))
			for j, at := range p.Track {
				track[j] = demoround.Point{Tick: at.Tick, X: at.Position.X, Y: at.Position.Y, Yaw: at.Yaw, Layer: layerOf(at.Position.Z).Slug}
			}
			player := demoround.Player{ID: p.ID, Name: p.Name, Side: string(p.Side), Path: demoround.Simplify(track)}
			if p.Died != 0 {
				player.Died = &p.Died
			}
			for _, c := range p.Carried {
				player.Carried = append(player.Carried, demoround.Span(c))
			}
			params.Players[i] = player
		}
		if err := q.CreateDemoRound(ctx, params); err != nil {
			return fmt.Errorf("create round: %w", err)
		}
	}
	return nil
}

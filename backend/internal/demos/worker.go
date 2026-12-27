package demos

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/demofile"
	"github.com/LuftigerLuca/granata/backend/internal/radar"
)

const (
	// interval is how often Run looks for work without being woken up.
	interval = time.Minute
	// processTimeout is far more than the few seconds a large demo takes.
	processTimeout = 10 * time.Minute
	// maxAttempts is how often a demo is started that never comes to an end.
	maxAttempts = 3
	// abandonedAfter is how long an upload can pause.
	abandonedAfter = 24 * time.Hour
)

// Run processes the waiting demos one after the other until ctx is cancelled. Only one Run
// may be active: it takes demos that are marked as running for leftovers of a crash.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := s.ProcessWaiting(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "demos could not be processed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
		case <-ticker.C:
		}
	}
}

// ProcessWaiting cleans up what earlier runs left behind and processes all waiting demos.
// It returns an error when it could not do its work, not when a demo is unusable.
func (s *Service) ProcessWaiting(ctx context.Context) error {
	if err := s.cleanUp(ctx); err != nil {
		return err
	}
	if err := s.q.RequeueDemos(ctx, maxAttempts); err != nil {
		return fmt.Errorf("requeue demos: %w", err)
	}
	for {
		demo, err := s.q.ClaimDemo(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("claim demo: %w", err)
		}

		result, problem := s.processFile(ctx, demo.ID.String())
		// The server is stopping, so the result says nothing about the demo. It stays
		// marked as running and waits again after the start.
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.finish(ctx, demo.ID, result, problem); err != nil {
			return fmt.Errorf("finish demo: %w", err)
		}
		s.removeFile(ctx, demo.ID.String())
	}
}

// processFile processes one file. The problem is empty when it was read to its end.
func (s *Service) processFile(ctx context.Context, name string) (demofile.Demo, dbgen.DemoProblem) {
	ctx, cancel := context.WithTimeout(ctx, processTimeout)
	defer cancel()

	result, err := s.read(ctx, name)
	switch {
	case err == nil:
		return result, ""
	case errors.Is(err, demofile.ErrIncomplete):
		return result, dbgen.DemoProblemIncomplete
	case errors.Is(err, demofile.ErrDamaged):
		return result, dbgen.DemoProblemDamaged
	}
	slog.ErrorContext(ctx, "a demo could not be processed", "demo", name, "error", err)
	return demofile.Demo{}, dbgen.DemoProblemInternal
}

// read runs process on the file. The files come from users, so a panic must not take the
// server down with it.
func (s *Service) read(ctx context.Context, name string) (result demofile.Demo, err error) {
	file, err := s.files.Open(name)
	if err != nil {
		return demofile.Demo{}, err
	}
	defer func() { _ = file.Close() }()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return s.process(ctx, file)
}

// finish stores the throws, the rounds and the final status together. A demo with a problem
// still counts as done when there are throws or rounds from before it.
func (s *Service) finish(ctx context.Context, id uuid.UUID, result demofile.Demo, problem dbgen.DemoProblem) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	status, mapID := dbgen.DemoStatusFailed, uuid.NullUUID{}
	if problem == "" || len(result.Throws) > 0 || len(result.Rounds) > 0 {
		m, err := q.GetActiveMapBySlug(ctx, strings.TrimPrefix(result.Map, "de_"))
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			problem = dbgen.DemoProblemUnknownMap
		case err != nil:
			return fmt.Errorf("find map: %w", err)
		default:
			status, mapID = dbgen.DemoStatusDone, uuid.NullUUID{UUID: m.ID, Valid: true}
		}
	}
	finished, err := q.FinishDemo(ctx, dbgen.FinishDemoParams{
		Status: status, Problem: dbgen.NullDemoProblem{DemoProblem: problem, Valid: problem != ""}, MapID: mapID, ID: id,
		Rounds: pgtype.Int4{Int32: int32(len(result.Rounds)), Valid: mapID.Valid}, //nolint:gosec // far below the limit
	})
	if err != nil {
		return fmt.Errorf("set status: %w", err)
	}
	if finished > 0 && mapID.Valid {
		layers, err := q.ListLayersByMap(ctx, mapID.UUID)
		if err != nil {
			return fmt.Errorf("list layers: %w", err)
		}
		layerOf := layerFinder(layers)
		if err := storeThrows(ctx, q, id, layerOf, result.Throws); err != nil {
			return err
		}
		if err := storeRounds(ctx, q, id, layerOf, result.Rounds); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// layerFinder returns a function that finds the layer of a map for an altitude.
func layerFinder(layers []dbgen.MapLayer) func(z float64) dbgen.MapLayer {
	ranges := make([]radar.Range, len(layers))
	for i, l := range layers {
		ranges[i] = radar.Range{Min: optional(l.AltitudeMin), Max: optional(l.AltitudeMax)}
	}
	return func(z float64) dbgen.MapLayer { return layers[radar.SelectLayer(ranges, z)] }
}

// storeThrows stores the throws with the layers of the map that their altitudes belong to.
func storeThrows(ctx context.Context, q *dbgen.Queries, demo uuid.UUID, layerOf func(float64) dbgen.MapLayer, throws []demofile.Throw) error {
	for _, t := range throws {
		path := make([]float64, 0, 3*len(t.Path))
		for _, p := range t.Path {
			path = append(path, p.X, p.Y, p.Z)
		}
		if err := q.CreateDemoThrow(ctx, dbgen.CreateDemoThrowParams{
			DemoID: demo, Round: int32(t.Round), Tick: int32(t.Tick), Player: t.Player, //nolint:gosec // far below the limit
			ThrowLayerID:  layerOf(t.Position.Z).ID,
			TargetLayerID: layerOf(t.Target.Z).ID,
			GrenadeType:   t.GrenadeType, Side: t.Side, Technique: t.Technique, Strength: t.Strength,
			ThrowX: t.Position.X, ThrowY: t.Position.Y, ThrowZ: t.Position.Z,
			TargetX: t.Target.X, TargetY: t.Target.Y, TargetZ: t.Target.Z,
			Pitch: t.Pitch, Yaw: t.Yaw, Path: path,
			PlayerID: pgtype.Int4{Int32: int32(t.PlayerID), Valid: true}, //nolint:gosec // far below the limit
		}); err != nil {
			return fmt.Errorf("create throw: %w", err)
		}
	}
	return nil
}

func optional(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	return &v.Float64
}

// cleanUp removes abandoned uploads and all files that no unfinished demo needs.
func (s *Service) cleanUp(ctx context.Context) error {
	before := pgtype.Timestamptz{Time: time.Now().Add(-abandonedAfter), Valid: true}
	if err := s.q.DeleteAbandonedDemos(ctx, before); err != nil {
		return fmt.Errorf("delete abandoned demos: %w", err)
	}
	// The files first: a row exists before its file, so no new upload is mistaken for a leftover.
	names, err := s.files.Names()
	if err != nil {
		return fmt.Errorf("list demo files: %w", err)
	}
	ids, err := s.q.ListUnfinishedDemos(ctx)
	if err != nil {
		return fmt.Errorf("list unfinished demos: %w", err)
	}
	needed := make(map[string]bool, len(ids))
	for _, id := range ids {
		needed[id.String()] = true
	}
	for _, name := range names {
		if !needed[name] {
			s.removeFile(ctx, name)
		}
	}
	return nil
}

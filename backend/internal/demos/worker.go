package demos

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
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

		status, problem := s.processFile(ctx, demo.ID.String())
		// The server is stopping, so the result says nothing about the demo. It stays
		// marked as running and waits again after the start.
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.q.FinishDemo(ctx, dbgen.FinishDemoParams{Status: status, Problem: problem, ID: demo.ID}); err != nil {
			return fmt.Errorf("finish demo: %w", err)
		}
		s.removeFile(ctx, demo.ID.String())
	}
}

// processFile processes one file and turns the outcome into the final status.
func (s *Service) processFile(ctx context.Context, name string) (dbgen.DemoStatus, dbgen.NullDemoProblem) {
	ctx, cancel := context.WithTimeout(ctx, processTimeout)
	defer cancel()

	err := s.read(ctx, name)
	problem := dbgen.DemoProblemInternal
	switch {
	case err == nil:
		return dbgen.DemoStatusDone, dbgen.NullDemoProblem{}
	case errors.Is(err, ErrIncomplete):
		problem = dbgen.DemoProblemIncomplete
	case errors.Is(err, ErrDamaged):
		problem = dbgen.DemoProblemDamaged
	default:
		slog.ErrorContext(ctx, "a demo could not be processed", "demo", name, "error", err)
	}
	return dbgen.DemoStatusFailed, dbgen.NullDemoProblem{DemoProblem: problem, Valid: true}
}

// read runs process on the file. The files come from users, so a panic must not take the
// server down with it.
func (s *Service) read(ctx context.Context, name string) (err error) {
	file, err := s.files.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return s.process(contextReader{ctx: ctx, r: file})
}

// contextReader stops the processing when ctx ends.
type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (c contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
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

// Package usage measures how much storage the app takes.
package usage

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// Dir is a directory of files (storage.Dir).
type Dir interface {
	// Size returns the number of bytes of all files.
	Size() (int64, error)
}

// Bucket is where the screenshots are (storage.Bucket).
type Bucket interface {
	// Size returns the number of bytes of all files.
	Size(ctx context.Context) (int64, error)
}

// Usage is the storage that is taken, in bytes.
type Usage struct {
	// Screenshots is nil while the storage of the screenshots cannot be reached.
	Screenshots *int64
	// Demos are the files of demos that are being uploaded or wait for their processing.
	Demos    int64
	Database int64
}

// Service measures the storage.
type Service struct {
	q           *dbgen.Queries
	screenshots Bucket
	demos       Dir
}

// NewService returns a Service for the database and the places of the files.
func NewService(db dbgen.DBTX, screenshots Bucket, demos Dir) *Service {
	return &Service{q: dbgen.New(db), screenshots: screenshots, demos: demos}
}

// Measure returns the storage that is taken right now.
func (s *Service) Measure(ctx context.Context) (Usage, error) {
	var usage Usage
	var err error
	if usage.Database, err = s.q.DatabaseSize(ctx); err != nil {
		return Usage{}, fmt.Errorf("measure the database: %w", err)
	}
	if size, err := s.screenshots.Size(ctx); err != nil {
		slog.ErrorContext(ctx, "the screenshots could not be measured", "error", err)
	} else {
		usage.Screenshots = &size
	}
	if usage.Demos, err = s.demos.Size(); err != nil {
		return Usage{}, fmt.Errorf("measure the demos: %w", err)
	}
	return usage, nil
}

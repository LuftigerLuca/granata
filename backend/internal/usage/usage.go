// Package usage measures how much storage the app takes.
package usage

import (
	"context"
	"fmt"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// Dir is a directory of files (storage.Dir).
type Dir interface {
	// Size returns the number of bytes of all files.
	Size() (int64, error)
}

// Usage is the storage that is taken, in bytes.
type Usage struct {
	Screenshots int64
	// Demos are the files of demos that are being uploaded or wait for their processing.
	Demos    int64
	Database int64
}

// Service measures the storage.
type Service struct {
	q                  *dbgen.Queries
	screenshots, demos Dir
}

// NewService returns a Service for the database and the directories of the files.
func NewService(db dbgen.DBTX, screenshots, demos Dir) *Service {
	return &Service{q: dbgen.New(db), screenshots: screenshots, demos: demos}
}

// Measure returns the storage that is taken right now.
func (s *Service) Measure(ctx context.Context) (Usage, error) {
	var usage Usage
	var err error
	if usage.Database, err = s.q.DatabaseSize(ctx); err != nil {
		return Usage{}, fmt.Errorf("measure the database: %w", err)
	}
	if usage.Screenshots, err = s.screenshots.Size(); err != nil {
		return Usage{}, fmt.Errorf("measure the screenshots: %w", err)
	}
	if usage.Demos, err = s.demos.Size(); err != nil {
		return Usage{}, fmt.Errorf("measure the demos: %w", err)
	}
	return usage, nil
}

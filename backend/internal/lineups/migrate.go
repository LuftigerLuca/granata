package lineups

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// Migrated says what happened to the image files of all lineups.
type Migrated struct {
	Copied int
	// Skipped files were already in the new storage.
	Skipped int
	// Missing are the names of the files that are in neither storage.
	Missing []string
}

// OldFiles is the storage that the image files leave.
type OldFiles interface {
	// Read returns fs.ErrNotExist for a missing file.
	Read(name string) ([]byte, error)
}

// NewFiles is the storage that the image files move to.
type NewFiles interface {
	Files
	Exists(ctx context.Context, name string) (bool, error)
}

// MigrateMedia copies the image files that the database knows to another storage. The old ones
// stay as they are. It stops at the first failure and goes on from there when it runs again.
func MigrateMedia(ctx context.Context, db dbgen.DBTX, from OldFiles, to NewFiles) (Migrated, error) {
	var result Migrated
	q := dbgen.New(db)
	names, err := q.ListAllImagePaths(ctx)
	if err != nil {
		return result, fmt.Errorf("list images: %w", err)
	}
	for _, name := range names {
		exists, err := to.Exists(ctx, name)
		if err != nil {
			return result, fmt.Errorf("look for %s: %w", name, err)
		}
		if exists {
			result.Skipped++
			continue
		}
		data, err := from.Read(name)
		if errors.Is(err, fs.ErrNotExist) {
			result.Missing = append(result.Missing, name)
			continue
		}
		if err != nil {
			return result, fmt.Errorf("read %s: %w", name, err)
		}
		if err := to.Write(ctx, name, data); err != nil {
			return result, fmt.Errorf("store %s: %w", name, err)
		}
		// The app keeps running. A screenshot that was deleted before its file arrived would
		// leave the file behind.
		used, err := q.IsMediaPathUsed(ctx, name)
		if err != nil {
			return result, fmt.Errorf("look for the screenshot of %s: %w", name, err)
		}
		if !used {
			if err := to.Remove(ctx, name); err != nil {
				return result, fmt.Errorf("remove %s: %w", name, err)
			}
			continue
		}
		result.Copied++
	}
	return result, nil
}

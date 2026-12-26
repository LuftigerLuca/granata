package lineups

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// Progress is how far a user is with learning a lineup.
type Progress struct {
	Status   dbgen.LearningStatus
	Favorite bool
	// DueOn is the day of the next review, zero before the first one.
	DueOn time.Time
}

// ProgressChange says what to change; nil leaves a value as it is.
type ProgressChange struct {
	Status   *dbgen.LearningStatus
	Favorite *bool
}

// UpdateProgress changes the progress of the user with a lineup that they can read.
// Setting it to new also forgets its reviews.
func (s *Service) UpdateProgress(ctx context.Context, user, lineup uuid.UUID, change ProgressChange) (Progress, error) {
	params := dbgen.UpdateProgressParams{UserID: user, LineupID: lineup}
	if change.Status != nil {
		if !change.Status.Valid() {
			return Progress{}, invalid("unknown learning status %q", *change.Status)
		}
		params.Status = dbgen.NullLearningStatus{LearningStatus: *change.Status, Valid: true}
	}
	if change.Favorite != nil {
		params.Favorite = pgtype.Bool{Bool: *change.Favorite, Valid: true}
	}
	row, err := s.q.UpdateProgress(ctx, params)
	if err != nil {
		return Progress{}, notFoundOr("update progress", err)
	}
	return Progress{Status: row.Status, Favorite: row.Favorite, DueOn: row.DueOn.Time}, nil
}

// progressOf returns the progress of the user with each of the lineups.
func progressOf(ctx context.Context, q *dbgen.Queries, user uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]*Progress, error) {
	rows, err := q.ListProgress(ctx, dbgen.ListProgressParams{UserID: user, LineupIds: ids})
	if err != nil {
		return nil, fmt.Errorf("list progress: %w", err)
	}
	byLineup := make(map[uuid.UUID]*Progress, len(ids))
	for _, id := range ids {
		byLineup[id] = &Progress{Status: dbgen.LearningStatusNew}
	}
	for _, row := range rows {
		byLineup[row.LineupID] = &Progress{Status: row.Status, Favorite: row.Favorite, DueOn: row.DueOn.Time}
	}
	return byLineup, nil
}

package lineups

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
)

// knownInterval is the pause in days from which a lineup counts as known.
const knownInterval = 21

// Review stores how well the user remembered a lineup that they can read and
// plans the next review.
func (s *Service) Review(ctx context.Context, user, lineup uuid.UUID, grade srs.Grade) (Progress, error) {
	if !grade.Valid() {
		return Progress{}, invalid("unknown grade %q", grade)
	}
	return inTx(ctx, s, func(q *dbgen.Queries) (Progress, error) {
		// Two reviews at the same time must not start from the same state.
		if _, err := q.LockLineupToReview(ctx, dbgen.LockLineupToReviewParams{LineupID: lineup, UserID: user}); err != nil {
			return Progress{}, notFoundOr("lock lineup", err)
		}
		stored, err := q.GetSchedule(ctx, dbgen.GetScheduleParams{UserID: user, LineupID: lineup})
		if errors.Is(err, pgx.ErrNoRows) {
			stored.Ease = srs.StartEase
		} else if err != nil {
			return Progress{}, fmt.Errorf("get schedule: %w", err)
		}
		next := srs.Review(srs.State{
			Repetitions: int(stored.Repetitions), Interval: int(stored.IntervalDays), Ease: stored.Ease, Due: stored.DueOn.Time,
		}, grade, time.Now())

		status := dbgen.LearningStatusLearning
		// A user who calls a lineup known is right as long as they remember it.
		if grade.Passed() && (next.Interval >= knownInterval || stored.Status == dbgen.LearningStatusKnown) {
			status = dbgen.LearningStatusKnown
		}
		row, err := q.StoreReview(ctx, dbgen.StoreReviewParams{
			UserID: user, LineupID: lineup, Status: status,
			Repetitions: int32(next.Repetitions), IntervalDays: int32(next.Interval), //nolint:gosec // reviews and at most srs.MaxInterval days
			Ease: next.Ease, DueOn: pgtype.Date{Time: next.Due, Valid: true},
		})
		if err != nil {
			return Progress{}, fmt.Errorf("store review: %w", err)
		}
		return Progress{Status: row.Status, Favorite: row.Favorite, DueOn: row.DueOn.Time}, nil
	})
}

// Due returns the lineups that the user should review today, at most limit of them.
func (s *Service) Due(ctx context.Context, user uuid.UUID, limit int) (Page, error) {
	if limit < 1 || limit > maxPageSize {
		return Page{}, invalid("the limit must be between 1 and %d", maxPageSize)
	}
	due, err := s.q.ListDueLineups(ctx, dbgen.ListDueLineupsParams{
		UserID: user, Today: pgtype.Date{Time: srs.Day(time.Now()), Valid: true}, MaxRows: int64(limit) + 1,
	})
	if err != nil {
		return Page{}, fmt.Errorf("list due lineups: %w", err)
	}
	rows := make([]dbgen.ListLineupsRow, len(due))
	for i, row := range due {
		rows[i] = dbgen.ListLineupsRow(row)
	}
	return s.page(ctx, user, rows, limit)
}

package lineups

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
	"github.com/LuftigerLuca/granata/backend/internal/srs"
)

// ProgressCount says how many lineups of a map and a grenade type a user has for each
// status, and how many of all these they should review today.
type ProgressCount struct {
	Map                       string
	GrenadeType               dbgen.GrenadeType
	New, Learning, Known, Due int
}

// ProgressSummary counts the lineups of the user on the active maps, in the order of the
// maps. Maps and grenade types without a lineup are missing.
func (s *Service) ProgressSummary(ctx context.Context, user uuid.UUID) ([]ProgressCount, error) {
	rows, err := s.q.SummarizeProgress(ctx, dbgen.SummarizeProgressParams{
		UserID: user, Today: pgtype.Date{Time: srs.Day(time.Now()), Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("summarize progress: %w", err)
	}
	counts := make([]ProgressCount, len(rows))
	for i, row := range rows {
		counts[i] = ProgressCount{
			Map: row.MapSlug, GrenadeType: row.GrenadeType,
			New: int(row.NewCount), Learning: int(row.LearningCount), Known: int(row.KnownCount), Due: int(row.DueCount),
		}
	}
	return counts, nil
}

// Package news finds out what other users have added since the last visit of a user.
package news

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// MaxEntries is how many entries the news have at most.
const MaxEntries = 10

// Entry is a new set, a new strat, or the new lineups of one user on one map.
type Entry struct {
	// Kind is "lineup", "set" or "strat".
	Kind string
	// ID and Title are those of the newest lineup when the entry stands for several.
	ID    uuid.UUID
	Title string
	// Count is the number of lineups, and 1 for a set and a strat.
	Count int
	// Map is the slug of the map.
	Map       string
	Owner     string
	CreatedAt time.Time
}

// News are the newest entries and the number of all entries.
type News struct {
	Entries []Entry
	Total   int
}

// Service reads the news.
type Service struct {
	q *dbgen.Queries
}

// NewService returns a Service on top of db.
func NewService(db dbgen.DBTX) *Service {
	return &Service{q: dbgen.New(db)}
}

// List returns what is new for the user, the newest first. When a visit ends is up to
// auth.Service.Authenticate, which notices the activity of a user.
func (s *Service) List(ctx context.Context, user uuid.UUID) (News, error) {
	rows, err := s.q.ListNews(ctx, dbgen.ListNewsParams{UserID: user, MaxRows: MaxEntries})
	if err != nil {
		return News{}, fmt.Errorf("list news: %w", err)
	}
	news := News{Entries: make([]Entry, len(rows))}
	for i, row := range rows {
		news.Total = int(row.Total)
		news.Entries[i] = Entry{
			Kind: row.Kind, ID: row.ID, Title: row.Title, Count: int(row.Lineups),
			Map: row.MapSlug, Owner: row.OwnerName, CreatedAt: row.CreatedAt.Time,
		}
	}
	return news, nil
}

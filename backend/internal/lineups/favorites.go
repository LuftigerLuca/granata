package lineups

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// SetFavorite marks a lineup as a favorite of the user or takes the mark away.
func (s *Service) SetFavorite(ctx context.Context, user, lineup uuid.UUID, favorite bool) error {
	if !favorite {
		if err := s.q.RemoveFavorite(ctx, dbgen.RemoveFavoriteParams{UserID: user, LineupID: lineup}); err != nil {
			return fmt.Errorf("remove favorite: %w", err)
		}
		return nil
	}
	if _, err := s.q.AddFavorite(ctx, dbgen.AddFavoriteParams{UserID: user, LineupID: lineup}); err != nil {
		return notFoundOr("add favorite", err)
	}
	return nil
}

// favoritesOf says which of the lineups are favorites of the user.
func favoritesOf(ctx context.Context, q *dbgen.Queries, user uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := q.ListFavorites(ctx, dbgen.ListFavoritesParams{UserID: user, LineupIds: ids})
	if err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	favorites := make(map[uuid.UUID]bool, len(rows))
	for _, id := range rows {
		favorites[id] = true
	}
	return favorites, nil
}

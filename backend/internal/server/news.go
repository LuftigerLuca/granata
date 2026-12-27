package server

import (
	"context"
	"errors"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/news"
)

func (s service) ListNews(ctx context.Context, request api.ListNewsRequestObject) (api.ListNewsResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ListNews401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	found, err := s.news.List(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return api.ListNews200JSONResponse{
		Total: found.Total,
		Items: each(found.Entries, func(e news.Entry) api.NewsEntry {
			return api.NewsEntry{
				Kind: api.NewsEntryKind(e.Kind), Id: e.ID, Title: e.Title, Count: e.Count,
				Map: e.Map, Owner: e.Owner, CreatedAt: e.CreatedAt,
			}
		}),
	}, nil
}

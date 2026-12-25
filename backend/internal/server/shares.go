package server

import (
	"bytes"
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/api"
	"github.com/LuftigerLuca/granata/backend/internal/auth"
	"github.com/LuftigerLuca/granata/backend/internal/lineups"
)

// Shared images are not cached, so that they are gone when the owner revokes the link.
const sharedMediaCacheControl = "private, no-store"

func (s service) GetLineupShare(ctx context.Context, request api.GetLineupShareRequestObject) (api.GetLineupShareResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetLineupShare401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	token, err := s.lineups.LineupShare(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetLineupShare404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetLineupShare200JSONResponse{Token: optional(token)}, nil
}

func (s service) ShareLineup(ctx context.Context, request api.ShareLineupRequestObject) (api.ShareLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ShareLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	token, err := s.lineups.ShareLineup(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.ShareLineup404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.ShareLineup200JSONResponse{Token: optional(token)}, nil
}

func (s service) UnshareLineup(ctx context.Context, request api.UnshareLineupRequestObject) (api.UnshareLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UnshareLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.UnshareLineup(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.UnshareLineup404JSONResponse(lineupNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.UnshareLineup204Response{}, nil
}

func (s service) GetSetShare(ctx context.Context, request api.GetSetShareRequestObject) (api.GetSetShareResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetSetShare401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	token, err := s.lineups.SetShare(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetSetShare404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetSetShare200JSONResponse{Token: optional(token)}, nil
}

func (s service) ShareSet(ctx context.Context, request api.ShareSetRequestObject) (api.ShareSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.ShareSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	token, err := s.lineups.ShareSet(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.ShareSet404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.ShareSet200JSONResponse{Token: optional(token)}, nil
}

func (s service) UnshareSet(ctx context.Context, request api.UnshareSetRequestObject) (api.UnshareSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.UnshareSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	err = s.lineups.UnshareSet(ctx, user.ID, request.Id)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.UnshareSet404JSONResponse(setNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.UnshareSet204Response{}, nil
}

func (s service) GetSharedLineup(ctx context.Context, request api.GetSharedLineupRequestObject) (api.GetSharedLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetSharedLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	share, lineup, err := s.lineups.SharedLineup(ctx, user.ID, request.Token)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetSharedLineup404JSONResponse(shareNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetSharedLineup200JSONResponse{Owner: share.Owner, LibraryId: libraryID(share), Lineup: toAPILineup(lineup)}, nil
}

func (s service) GetSharedSet(ctx context.Context, request api.GetSharedSetRequestObject) (api.GetSharedSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetSharedSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	share, set, list, err := s.lineups.SharedSet(ctx, user.ID, request.Token)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetSharedSet404JSONResponse(shareNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetSharedSet200JSONResponse{Owner: share.Owner, LibraryId: libraryID(share), Set: toAPISet(set), Lineups: toAPILineups(list)}, nil
}

func (s service) GetSharedLineupMedia(ctx context.Context, request api.GetSharedLineupMediaRequestObject) (api.GetSharedLineupMediaResponseObject, error) {
	_, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetSharedLineupMedia401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	data, err := s.lineups.SharedLineupMedia(ctx, request.Token, request.MediaId)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetSharedLineupMedia404JSONResponse(mediaNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetSharedLineupMedia200ImagewebpResponse{
		Body:          bytes.NewReader(data),
		ContentLength: int64(len(data)),
		Headers:       api.GetSharedLineupMedia200ResponseHeaders{CacheControl: sharedMediaCacheControl},
	}, nil
}

func (s service) GetSharedSetMedia(ctx context.Context, request api.GetSharedSetMediaRequestObject) (api.GetSharedSetMediaResponseObject, error) {
	_, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.GetSharedSetMedia401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	data, err := s.lineups.SharedSetMedia(ctx, request.Token, request.MediaId)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.GetSharedSetMedia404JSONResponse(mediaNotFound()), nil
	case err != nil:
		return nil, err
	}
	return api.GetSharedSetMedia200ImagewebpResponse{
		Body:          bytes.NewReader(data),
		ContentLength: int64(len(data)),
		Headers:       api.GetSharedSetMedia200ResponseHeaders{CacheControl: sharedMediaCacheControl},
	}, nil
}

func shareNotFound() api.Error {
	return api.Error{Code: "not_found", Message: "This link does not work, or not anymore."}
}

func (s service) CopySharedLineup(ctx context.Context, request api.CopySharedLineupRequestObject) (api.CopySharedLineupResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CopySharedLineup401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	id, created, err := s.lineups.CopySharedLineup(ctx, user.ID, request.Token)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.CopySharedLineup404JSONResponse(shareNotFound()), nil
	case err != nil:
		return nil, err
	case created:
		return api.CopySharedLineup201JSONResponse{Id: id}, nil
	}
	return api.CopySharedLineup200JSONResponse{Id: id}, nil
}

func (s service) CopySharedSet(ctx context.Context, request api.CopySharedSetRequestObject) (api.CopySharedSetResponseObject, error) {
	user, err := s.authenticate(ctx, request.Params.GranataSession)
	switch {
	case errors.Is(err, auth.ErrUnauthenticated):
		return api.CopySharedSet401JSONResponse(unauthenticated()), nil
	case err != nil:
		return nil, err
	}
	id, created, err := s.lineups.CopySharedSet(ctx, user.ID, request.Token)
	switch {
	case errors.Is(err, lineups.ErrNotFound):
		return api.CopySharedSet404JSONResponse(shareNotFound()), nil
	case err != nil:
		return nil, err
	case created:
		return api.CopySharedSet201JSONResponse{Id: id}, nil
	}
	return api.CopySharedSet200JSONResponse{Id: id}, nil
}

func libraryID(share lineups.Share) *uuid.UUID {
	if !share.LibraryID.Valid {
		return nil
	}
	return &share.LibraryID.UUID
}

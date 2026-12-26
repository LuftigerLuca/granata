package lineups

import (
	"context"
	"crypto/rand"
	"slices"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// A lineup or a set is private until its owner shares it. Whoever has the token of
// the share can read it, but not change it. The functions without an owner take such
// a token; an unknown or revoked one is ErrNotFound.

// Share is what comes with shared content.
type Share struct {
	// Owner is the name of the user who shared it.
	Owner string
	// LibraryID is the lineup or set in the library of the reader: their copy, or the
	// original as its owner.
	LibraryID uuid.NullUUID
}

// LineupShare returns the token of a lineup of the owner, empty when it is private.
func (s *Service) LineupShare(ctx context.Context, owner, id uuid.UUID) (string, error) {
	token, err := s.q.GetLineupShare(ctx, dbgen.GetLineupShareParams{ID: id, OwnerID: owner})
	if err != nil {
		return "", notFoundOr("get share of lineup", err)
	}
	return token.String, nil
}

// ShareLineup returns the token of a lineup of the owner and creates it if needed.
func (s *Service) ShareLineup(ctx context.Context, owner, id uuid.UUID) (string, error) {
	token, err := s.q.ShareLineup(ctx, dbgen.ShareLineupParams{ID: id, OwnerID: owner, Token: rand.Text()})
	if err != nil {
		return "", notFoundOr("share lineup", err)
	}
	return token.String, nil
}

// UnshareLineup makes a lineup of the owner private. Its token never works again.
func (s *Service) UnshareLineup(ctx context.Context, owner, id uuid.UUID) error {
	if _, err := s.q.UnshareLineup(ctx, dbgen.UnshareLineupParams{ID: id, OwnerID: owner}); err != nil {
		return notFoundOr("unshare lineup", err)
	}
	return nil
}

// SetShare returns the token of a set of the owner, empty when it is private.
func (s *Service) SetShare(ctx context.Context, owner, id uuid.UUID) (string, error) {
	token, err := s.q.GetSetShare(ctx, dbgen.GetSetShareParams{ID: id, OwnerID: owner})
	if err != nil {
		return "", notFoundOr("get share of set", err)
	}
	return token.String, nil
}

// ShareSet returns the token of a set of the owner and creates it if needed. It covers
// the lineups of the owner that are in the set at the time of reading.
func (s *Service) ShareSet(ctx context.Context, owner, id uuid.UUID) (string, error) {
	token, err := s.q.ShareSet(ctx, dbgen.ShareSetParams{ID: id, OwnerID: owner, Token: rand.Text()})
	if err != nil {
		return "", notFoundOr("share set", err)
	}
	return token.String, nil
}

// UnshareSet makes a set of the owner private. Its token never works again.
func (s *Service) UnshareSet(ctx context.Context, owner, id uuid.UUID) error {
	if _, err := s.q.UnshareSet(ctx, dbgen.UnshareSetParams{ID: id, OwnerID: owner}); err != nil {
		return notFoundOr("unshare set", err)
	}
	return nil
}

// SharedLineup returns the lineup of a token.
func (s *Service) SharedLineup(ctx context.Context, viewer uuid.UUID, token string) (Share, Lineup, error) {
	found, err := s.findSharedLineup(ctx, viewer, token)
	if err != nil {
		return Share{}, Lineup{}, err
	}
	lineup, err := s.Get(ctx, found.OwnerID, found.ID)
	if err != nil {
		return Share{}, Lineup{}, err
	}
	lineup.Progress = nil // it is the owner's
	return Share{Owner: found.OwnerName, LibraryID: found.LibraryID}, lineup, nil
}

// SharedSet returns the set of a token and those of its lineups that belong to its owner.
func (s *Service) SharedSet(ctx context.Context, viewer uuid.UUID, token string) (Share, Set, []Lineup, error) {
	if !isText(token) {
		return Share{}, Set{}, nil, ErrNotFound
	}
	found, err := s.q.FindSharedSet(ctx, dbgen.FindSharedSetParams{Token: token, Viewer: viewer})
	if err != nil {
		return Share{}, Set{}, nil, notFoundOr("find shared set", err)
	}
	set, lineups, err := s.GetSet(ctx, found.OwnerID, found.ID)
	if err != nil {
		return Share{}, Set{}, nil, err
	}
	// The link is the decision of the owner, so it does not show what others added.
	lineups = slices.DeleteFunc(lineups, func(l Lineup) bool { return l.OwnerID != found.OwnerID })
	for i := range lineups {
		lineups[i].Progress = nil // it is the owner's
	}
	set.LineupCount, set.Team, set.Editable = len(lineups), SetTeam{}, false
	return Share{Owner: found.OwnerName, LibraryID: found.LibraryID}, set, lineups, nil
}

// SharedLineupMedia returns the WebP file of a screenshot of a shared lineup.
func (s *Service) SharedLineupMedia(ctx context.Context, token string, media uuid.UUID) ([]byte, error) {
	found, err := s.findSharedLineup(ctx, uuid.Nil, token)
	if err != nil {
		return nil, err
	}
	return s.ReadMedia(ctx, found.OwnerID, found.ID, media)
}

// SharedSetMedia returns the WebP file of a screenshot of a lineup in a shared set.
func (s *Service) SharedSetMedia(ctx context.Context, token string, media uuid.UUID) ([]byte, error) {
	if !isText(token) {
		return nil, ErrNotFound
	}
	found, err := s.q.FindSharedSetMedia(ctx, dbgen.FindSharedSetMediaParams{Token: token, MediaID: media})
	if err != nil {
		return nil, notFoundOr("find shared media", err)
	}
	return s.ReadMedia(ctx, found.OwnerID, found.LineupID, media)
}

func (s *Service) findSharedLineup(ctx context.Context, viewer uuid.UUID, token string) (dbgen.FindSharedLineupRow, error) {
	if !isText(token) {
		return dbgen.FindSharedLineupRow{}, ErrNotFound
	}
	found, err := s.q.FindSharedLineup(ctx, dbgen.FindSharedLineupParams{Token: token, Viewer: viewer})
	if err != nil {
		return dbgen.FindSharedLineupRow{}, notFoundOr("find shared lineup", err)
	}
	return found, nil
}

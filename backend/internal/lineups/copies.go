package lineups

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// CopySharedLineup puts a copy of the lineup of a token into the library of the user and
// returns its id. The copy is independent of its source. created is false when the
// user already has the lineup: a copy from before, or the lineup itself as its owner.
func (s *Service) CopySharedLineup(ctx context.Context, user uuid.UUID, token string) (id uuid.UUID, created bool, err error) {
	return s.copyShared(ctx, user, token, func(q *dbgen.Queries, files *newFiles) (uuid.UUID, bool, error) {
		found, err := q.FindSharedLineup(ctx, dbgen.FindSharedLineupParams{Token: token, Viewer: user})
		if err != nil {
			return uuid.Nil, false, notFoundOr("find shared lineup", err)
		}
		if found.LibraryID.Valid {
			return found.LibraryID.UUID, false, nil
		}
		id, err := s.copyLineup(ctx, q, files, user, found.ID)
		return id, true, err
	})
}

// CopySharedSet puts a copy of the set of a token and of its lineups into the library of
// the user, like CopySharedLineup. Lineups that the user already copied or owns are used again.
func (s *Service) CopySharedSet(ctx context.Context, user uuid.UUID, token string) (id uuid.UUID, created bool, err error) {
	return s.copyShared(ctx, user, token, func(q *dbgen.Queries, files *newFiles) (uuid.UUID, bool, error) {
		found, err := q.FindSharedSet(ctx, dbgen.FindSharedSetParams{Token: token, Viewer: user})
		if err != nil {
			return uuid.Nil, false, notFoundOr("find shared set", err)
		}
		if found.LibraryID.Valid {
			return found.LibraryID.UUID, false, nil
		}
		set, err := q.CopySet(ctx, dbgen.CopySetParams{OwnerID: user, SourceID: found.ID})
		if err != nil {
			return uuid.Nil, false, notFoundOr("copy set", err)
		}
		if err := q.DetachMovedCopies(ctx, dbgen.DetachMovedCopiesParams{SetID: found.ID, OwnerID: user}); err != nil {
			return uuid.Nil, false, fmt.Errorf("detach moved copies: %w", err)
		}
		lineups, err := q.LockSetLineupsToCopy(ctx, dbgen.LockSetLineupsToCopyParams{SetID: found.ID, OwnerID: user})
		if err != nil {
			return uuid.Nil, false, fmt.Errorf("list lineups to copy: %w", err)
		}
		for _, lineup := range lineups {
			lineupID := lineup.LibraryID.UUID
			if !lineup.LibraryID.Valid {
				if lineupID, err = s.copyLineup(ctx, q, files, user, lineup.ID); err != nil {
					return uuid.Nil, false, err
				}
			}
			if _, err := q.AddSetLineup(ctx, dbgen.AddSetLineupParams{SetID: set, LineupID: lineupID}); err != nil {
				return uuid.Nil, false, fmt.Errorf("add copy to set: %w", err)
			}
		}
		return set, true, nil
	})
}

// newFiles are the names of the files that a transaction wrote.
type newFiles struct{ names []string }

// copyShared runs do in a transaction, one at a time for each user, and removes the
// files it wrote if it fails.
func (s *Service) copyShared(
	ctx context.Context, user uuid.UUID, token string,
	do func(q *dbgen.Queries, files *newFiles) (uuid.UUID, bool, error),
) (uuid.UUID, bool, error) {
	if !isText(token) {
		return uuid.Nil, false, ErrNotFound
	}
	var files newFiles
	var created bool
	id, err := inTx(ctx, s, func(q *dbgen.Queries) (uuid.UUID, error) {
		if err := q.LockCopies(ctx, user); err != nil {
			return uuid.Nil, fmt.Errorf("lock copies: %w", err)
		}
		id, isNew, err := do(q, &files)
		created = isNew
		return id, err
	})
	if err != nil {
		s.removeFiles(ctx, files.names...)
		return uuid.Nil, false, err
	}
	return id, created, nil
}

// copyLineup copies a lineup with its tags and its images.
func (s *Service) copyLineup(ctx context.Context, q *dbgen.Queries, files *newFiles, owner, source uuid.UUID) (uuid.UUID, error) {
	id, err := q.CopyLineup(ctx, dbgen.CopyLineupParams{OwnerID: owner, SourceID: source})
	if err != nil {
		return uuid.Nil, notFoundOr("copy lineup", err)
	}
	if err := q.CopyLineupTags(ctx, dbgen.CopyLineupTagsParams{CopyID: id, SourceID: source}); err != nil {
		return uuid.Nil, fmt.Errorf("copy tags: %w", err)
	}
	media, err := q.LockMediaToCopy(ctx, source)
	if err != nil {
		return uuid.Nil, fmt.Errorf("list media to copy: %w", err)
	}
	for _, m := range media {
		data, err := s.files.Read(m.StoragePath)
		if err != nil {
			return uuid.Nil, fmt.Errorf("read image: %w", err)
		}
		name := uuid.NewString() + ".webp"
		files.names = append(files.names, name)
		if err := s.files.Write(name, data); err != nil {
			return uuid.Nil, fmt.Errorf("store image: %w", err)
		}
		if err := q.CopyMedia(ctx, dbgen.CopyMediaParams{CopyID: id, SourceID: m.ID, StoragePath: name}); err != nil {
			return uuid.Nil, fmt.Errorf("copy media: %w", err)
		}
	}
	return id, nil
}

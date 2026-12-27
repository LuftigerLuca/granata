package lineups

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// MaxMedia is the number of screenshots a lineup can have.
const MaxMedia = 5

// ErrMediaLimit means the lineup already has MaxMedia screenshots.
var ErrMediaLimit = fmt.Errorf("a lineup can have at most %d screenshots", MaxMedia)

// ErrStorage means that the files of the screenshots cannot be reached or changed.
var ErrStorage = errors.New("the storage of the screenshots failed")

// Files stores the image files. The database only knows their names. Every operation has to
// end within a limited time, because some run while a transaction holds locks.
type Files interface {
	Write(ctx context.Context, name string, data []byte) error
	// Read returns fs.ErrNotExist for a missing file.
	Read(ctx context.Context, name string) ([]byte, error)
	// Remove deletes files; a missing file is not an error.
	Remove(ctx context.Context, names ...string) error
}

// Media is a screenshot of a lineup.
type Media struct {
	ID uuid.UUID
}

// AddMedia normalizes an uploaded image and adds it after the existing ones. The
// errors of the normalization say what is wrong with the image.
func (s *Service) AddMedia(ctx context.Context, user access.User, lineup uuid.UUID, data []byte) (Media, error) {
	image, err := s.normalizeImage(data)
	if err != nil {
		return Media{}, err
	}

	// Before the transaction: a row never points to a file that was not written, and a slow
	// storage does not hold a connection to the database.
	name := uuid.NewString() + ".webp"
	if err := s.files.Write(ctx, name, image); err != nil {
		s.removeFiles(ctx, name)
		return Media{}, fmt.Errorf("%w: store image: %w", ErrStorage, err)
	}
	media, err := inTx(ctx, s, func(q *dbgen.Queries) (Media, error) {
		if err := lock(ctx, q, user, lineup); err != nil {
			return Media{}, err
		}
		count, err := q.CountMedia(ctx, lineup)
		if err != nil {
			return Media{}, fmt.Errorf("count media: %w", err)
		}
		if count >= MaxMedia {
			return Media{}, ErrMediaLimit
		}
		id, err := q.CreateImage(ctx, dbgen.CreateImageParams{LineupID: lineup, StoragePath: name})
		if err != nil {
			return Media{}, fmt.Errorf("create media: %w", err)
		}
		return Media{ID: id}, nil
	})
	if err != nil {
		s.removeFiles(ctx, name)
		return Media{}, err
	}
	return media, nil
}

// ReadMedia returns the WebP file of a screenshot of a lineup.
func (s *Service) ReadMedia(ctx context.Context, lineup, media uuid.UUID) ([]byte, error) {
	name, err := s.q.GetMediaPath(ctx, dbgen.GetMediaPathParams{MediaID: media, LineupID: lineup})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find media: %w", err)
	}
	data, err := s.files.Read(ctx, name)
	if errors.Is(err, fs.ErrNotExist) {
		slog.ErrorContext(ctx, "the file of a screenshot is missing", "file", name)
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("%w: read image: %w", ErrStorage, err)
	}
	return data, nil
}

// DeleteMedia removes a screenshot of a lineup that the user can change.
func (s *Service) DeleteMedia(ctx context.Context, user access.User, lineup, media uuid.UUID) error {
	name, err := s.q.DeleteMedia(ctx, dbgen.DeleteMediaParams{MediaID: media, LineupID: lineup, UserID: user.ID, IsAdmin: user.Admin})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete media: %w", err)
	}
	s.removeFiles(ctx, name)
	return nil
}

// normalizeImage handles one image at a time: a decoded image takes up to 160 MB.
func (s *Service) normalizeImage(data []byte) ([]byte, error) {
	s.normalizing.Lock()
	defer s.normalizing.Unlock()
	return s.normalize(data)
}

// lock makes sure that the user can change the lineup and that nobody else changes it or its
// media until the end of the transaction.
func lock(ctx context.Context, q *dbgen.Queries, user access.User, lineup uuid.UUID) error {
	owner, err := q.LockLineup(ctx, lineup)
	if err != nil {
		return notFoundOr("lock lineup", err)
	}
	if !user.CanChange(owner) {
		return ErrNotFound
	}
	return nil
}

// RemoveFiles deletes the images of lineups that were deleted together with their owner.
func (s *Service) RemoveFiles(ctx context.Context, names []string) { s.removeFiles(ctx, names...) }

// removeFiles deletes files that no row points to anymore. The change in the
// database is already final then, so a leftover file is logged and not an error, and a
// request that was given up in the meantime does not matter.
func (s *Service) removeFiles(ctx context.Context, names ...string) {
	if len(names) == 0 {
		return
	}
	if err := s.files.Remove(context.WithoutCancel(ctx), names...); err != nil {
		slog.ErrorContext(ctx, "unused image files could not be removed", "files", names, "error", err)
	}
}

// mediaOf returns the media of the lineups in display order, by lineup.
func mediaOf(ctx context.Context, q *dbgen.Queries, ids []uuid.UUID) (map[uuid.UUID][]Media, error) {
	rows, err := q.ListMediaOfLineups(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list media: %w", err)
	}
	byLineup := make(map[uuid.UUID][]Media)
	for _, row := range rows {
		byLineup[row.LineupID] = append(byLineup[row.LineupID], Media{ID: row.ID})
	}
	return byLineup, nil
}

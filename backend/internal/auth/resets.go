package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// PasswordResetTTL is how long a user can set a new password with a link.
const PasswordResetTTL = 24 * time.Hour

// ErrInvalidReset means that the token is unknown, expired, already used or replaced.
var ErrInvalidReset = errors.New("invalid or expired password link")

// PasswordReset allows a user to set a new password once. Token is shown only once.
type PasswordReset struct {
	Token     string
	ExpiresAt time.Time
}

// CreatePasswordReset creates the token for a new password of a user. An earlier one stops
// working. The old password works until the new one is set.
func (s *Service) CreatePasswordReset(ctx context.Context, user uuid.UUID) (PasswordReset, error) {
	token, hash, err := newToken()
	if err != nil {
		return PasswordReset{}, err
	}
	expires := s.now().Add(PasswordResetTTL)
	_, err = s.q.CreatePasswordReset(ctx, dbgen.CreatePasswordResetParams{
		UserID: user, TokenHash: hash, ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return PasswordReset{}, ErrNotFound
	}
	if err != nil {
		return PasswordReset{}, fmt.Errorf("create password reset: %w", err)
	}
	return PasswordReset{Token: token, ExpiresAt: expires}, nil
}

// ResetPassword sets a new password with a token, ends all sessions of the user and returns
// their id. Wrong tokens are limited for each client like wrong invitation codes.
func (s *Service) ResetPassword(ctx context.Context, client, token, password string) (uuid.UUID, error) {
	if err := validatePassword(password); err != nil {
		return uuid.Nil, err
	}
	if err := s.checkClient(ctx, resetKey(client), maxResetFailures); err != nil {
		return uuid.Nil, err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return uuid.Nil, err
	}

	var user uuid.UUID
	err = s.inTx(ctx, func(q *dbgen.Queries) error {
		user, err = q.UsePasswordReset(ctx, hashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidReset
		}
		if err != nil {
			return fmt.Errorf("use password reset: %w", err)
		}
		username, err := q.SetPassword(ctx, dbgen.SetPasswordParams{ID: user, PasswordHash: hash})
		if err != nil {
			return fmt.Errorf("set password: %w", err)
		}
		if err := q.DeleteSessionsOfUser(ctx, user); err != nil {
			return fmt.Errorf("delete sessions: %w", err)
		}
		// Whoever forgot the password has probably tried a few wrong ones before.
		if err := q.ForgetAttempts(ctx, loginUserKey(client, username)); err != nil {
			return fmt.Errorf("forget attempts: %w", err)
		}
		return nil
	})
	if errors.Is(err, ErrInvalidReset) {
		err = s.clientFailed(ctx, resetKey(client), maxResetFailures, err)
	}
	return user, err
}

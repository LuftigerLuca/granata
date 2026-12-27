package auth

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// The limits for failed attempts. An attempt after the last allowed one is refused
// until AttemptWindow has passed since that one.
const (
	// AttemptWindow is how long failed attempts count and how long a block lasts.
	AttemptWindow = 15 * time.Minute

	// maxUserFailures is for one user from one client. There is no limit for a user from
	// all clients together, because anybody could lock the user out with it.
	maxUserFailures = 5
	// maxClientFailures is for all users from one client, which may be a shared address.
	maxClientFailures = 50
	// maxInvitationFailures is for wrong invitation codes from one client.
	maxInvitationFailures = 30
	// maxResetFailures is for wrong tokens of password links from one client.
	maxResetFailures = 30
)

// TooManyAttemptsError means that the client has to wait before the next attempt.
type TooManyAttemptsError struct{ RetryAfter time.Duration }

func (e *TooManyAttemptsError) Error() string {
	return fmt.Sprintf("too many attempts, retry after %v", e.RetryAfter)
}

// Seconds returns the time to wait in whole seconds, at least one.
func (e *TooManyAttemptsError) Seconds() int {
	return max(int(math.Ceil(e.RetryAfter.Seconds())), 1)
}

func loginClientKey(client string) string { return hashToken("login\x00" + client) }

func loginUserKey(client, username string) string {
	return hashToken("login\x00" + client + "\x00" + username)
}

func registrationKey(client string) string { return hashToken("registration\x00" + client) }

func resetKey(client string) string { return hashToken("reset\x00" + client) }

// countAttempt counts an attempt and returns a TooManyAttemptsError above the limit.
func (s *Service) countAttempt(ctx context.Context, key string, limit int32) error {
	now := s.now()
	row, err := s.q.CountAttempt(ctx, dbgen.CountAttemptParams{
		Key: key, MaxAttempts: limit,
		Now:       pgtype.Timestamptz{Time: now, Valid: true},
		ExpiresAt: pgtype.Timestamptz{Time: now.Add(AttemptWindow), Valid: true},
	})
	if err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	if row.Attempts > limit {
		return &TooManyAttemptsError{RetryAfter: row.ExpiresAt.Time.Sub(now)}
	}
	return nil
}

// checkClient returns a TooManyAttemptsError if the client used up its failures. It only
// reads: all users behind an address share the row, and if every attempt wrote to it,
// they would wait for each other. Parallel attempts can therefore pass the limit by as
// many as run at the same time.
func (s *Service) checkClient(ctx context.Context, key string, limit int32) error {
	now := s.now()
	row, err := s.q.GetAttempts(ctx, dbgen.GetAttemptsParams{Key: key, Now: pgtype.Timestamptz{Time: now, Valid: true}})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get attempts: %w", err)
	}
	if row.Attempts >= limit {
		return &TooManyAttemptsError{RetryAfter: row.ExpiresAt.Time.Sub(now)}
	}
	return nil
}

// clientFailed counts a failure for the client and returns the reason for it.
func (s *Service) clientFailed(ctx context.Context, key string, limit int32, reason error) error {
	var blocked *TooManyAttemptsError
	if err := s.countAttempt(ctx, key, limit); err != nil && !errors.As(err, &blocked) {
		return err
	}
	return reason
}

// startLogin refuses a blocked client or user. It counts the login for the user before
// the password is checked, so that parallel ones cannot pass this limit.
func (s *Service) startLogin(ctx context.Context, client, username string) error {
	if err := s.checkClient(ctx, loginClientKey(client), maxClientFailures); err != nil {
		return err
	}
	if err := s.q.DeleteExpiredAttempts(ctx, pgtype.Timestamptz{Time: s.now(), Valid: true}); err != nil {
		return fmt.Errorf("delete expired attempts: %w", err)
	}
	return s.countAttempt(ctx, loginUserKey(client, username), maxUserFailures)
}

// loginSucceeded forgets the failures of the user. The failures of the client stay, so
// that an account of their own does not help an attacker to go on.
func (s *Service) loginSucceeded(ctx context.Context, client, username string) error {
	if err := s.q.ForgetAttempts(ctx, loginUserKey(client, username)); err != nil {
		return fmt.Errorf("forget attempts: %w", err)
	}
	return nil
}

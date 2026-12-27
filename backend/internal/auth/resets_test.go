package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

const newPassword = "another perfectly fine password"

func TestResetPassword(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	alice, session := register(t, svc, "alice")
	_, other := register(t, svc, "bobby")
	reset := func() PasswordReset {
		t.Helper()
		r, err := svc.CreatePasswordReset(ctx, alice.ID)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	replaced, current := reset(), reset()
	if until := time.Until(current.ExpiresAt); until < 23*time.Hour || until > 24*time.Hour {
		t.Errorf("the link is valid for %v, want 24 hours", until)
	}
	if _, err := svc.Authenticate(ctx, session.Token); err != nil {
		t.Errorf("creating a link ended the session: %v", err)
	}
	if _, err := svc.ResetPassword(ctx, testClient, current.Token, "short"); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("ResetPassword() with a short password = %v, want ErrInvalidInput", err)
	}
	if _, err := svc.ResetPassword(ctx, testClient, replaced.Token, newPassword); !errors.Is(err, ErrInvalidReset) {
		t.Errorf("ResetPassword() with a replaced link = %v, want ErrInvalidReset", err)
	}

	failLogins(t, svc, testClient, "alice", maxUserFailures)
	if id, err := svc.ResetPassword(ctx, testClient, current.Token, newPassword); err != nil || id != alice.ID {
		t.Fatalf("ResetPassword() = %v, %v, want alice", id, err)
	}
	if _, err := svc.Authenticate(ctx, session.Token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("the old session = %v, want ErrUnauthenticated", err)
	}
	if _, err := svc.Authenticate(ctx, other.Token); err != nil {
		t.Errorf("the session of somebody else = %v, want nil", err)
	}
	if _, _, err := svc.Login(ctx, testClient, "alice", goodPassword); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("Login() with the old password = %v, want ErrInvalidCredentials", err)
	}
	// Also the block after too many wrong passwords is over.
	if _, _, err := svc.Login(ctx, testClient, "alice", newPassword); err != nil {
		t.Errorf("Login() with the new password = %v", err)
	}
	if _, err := svc.ResetPassword(ctx, testClient, current.Token, newPassword); !errors.Is(err, ErrInvalidReset) {
		t.Errorf("ResetPassword() again = %v, want ErrInvalidReset", err)
	}

	svc.now = func() time.Time { return time.Now().Add(-PasswordResetTTL - time.Minute) }
	expired := reset()
	svc.now = time.Now
	if _, err := svc.ResetPassword(ctx, testClient, expired.Token, newPassword); !errors.Is(err, ErrInvalidReset) {
		t.Errorf("ResetPassword() with an expired link = %v, want ErrInvalidReset", err)
	}
	if _, err := svc.CreatePasswordReset(ctx, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Errorf("CreatePasswordReset() of an unknown account = %v, want ErrNotFound", err)
	}
}

func TestWrongResetTokensAreLimited(t *testing.T) {
	ctx := context.Background()
	svc, _ := newService(t)
	for range maxResetFailures {
		if _, err := svc.ResetPassword(ctx, testClient, "guess", newPassword); !errors.Is(err, ErrInvalidReset) {
			t.Fatalf("ResetPassword() = %v, want ErrInvalidReset", err)
		}
	}
	var blocked *TooManyAttemptsError
	if _, err := svc.ResetPassword(ctx, testClient, "guess", newPassword); !errors.As(err, &blocked) {
		t.Errorf("ResetPassword() after too many = %v, want a TooManyAttemptsError", err)
	}
	if _, err := svc.ResetPassword(ctx, "192.0.2.77", "guess", newPassword); !errors.Is(err, ErrInvalidReset) {
		t.Errorf("ResetPassword() from another address = %v, want ErrInvalidReset", err)
	}
}

func TestFailuresOfPasswordResetsAreReported(t *testing.T) {
	ctx := context.Background()
	svc, pool := newService(t)
	alice, _ := register(t, svc, "alice")
	link, err := svc.CreatePasswordReset(ctx, alice.ID)
	if err != nil {
		t.Fatal(err)
	}

	sweepEntropy(t, svc, func(s *Service) error {
		_, err := s.CreatePasswordReset(ctx, uuid.New())
		return ignore(err, ErrNotFound)
	})
	sweepEntropy(t, svc, func(s *Service) error {
		_, err := s.ResetPassword(ctx, testClient, "guess", newPassword)
		return ignore(err, ErrInvalidReset)
	})
	sweep(t, pool, func(s *Service) error {
		_, err := s.ResetPassword(ctx, testClient, link.Token, newPassword)
		return err
	})
	sweep(t, pool, func(s *Service) error { _, err := s.CreatePasswordReset(ctx, alice.ID); return err })
}

// ignore returns err unless it is the expected one.
func ignore(err, expected error) error {
	if errors.Is(err, expected) {
		return nil
	}
	return err
}

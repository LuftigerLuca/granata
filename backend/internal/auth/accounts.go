package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

// This file has what admins do with accounts and invitations. The callers check that the user
// is an admin.

var (
	// ErrNotFound means that there is no such account or no such open invitation.
	ErrNotFound = errors.New("not found")
	// ErrLastAdmin means that nobody could manage the accounts any more after a change.
	ErrLastAdmin = errors.New("at least one admin who is not blocked has to remain")
	// ErrInvalidRecipient means that the content cannot be transferred to the account.
	ErrInvalidRecipient = errors.New("the content needs another existing account")
)

// Account is a user as the admins see it.
type Account struct {
	User
	Blocked   bool
	CreatedAt time.Time
	// InvitedBy is the name of the user who created the invitation. It is empty when the
	// invitation came from the command line and when that user is gone.
	InvitedBy string
	// Lineups, Sets and Strats are the numbers of what the user owns, also on inactive maps.
	Lineups, Sets, Strats int
}

// AccountChange is what an admin changes. A nil field stays as it is.
type AccountChange struct {
	Username *string
	Admin    *bool
	Blocked  *bool
}

// Leftovers is what still has to be cleaned up outside of the database after an account was
// deleted.
type Leftovers struct {
	// Files are the names of the screenshots that were deleted with the account.
	Files []string
	// Strats are the ids of all strats that the account had.
	Strats []uuid.UUID
}

// InvitationStatus says whether an invitation can still be used.
type InvitationStatus string

// The states of an invitation. A used one stays used after its time is over.
const (
	InvitationOpen    InvitationStatus = "open"
	InvitationUsed    InvitationStatus = "used"
	InvitationExpired InvitationStatus = "expired"
)

// IssuedInvitation is an invitation as the admins see it, without its code.
type IssuedInvitation struct {
	ID     uuid.UUID
	Status InvitationStatus
	// CreatedBy is empty for one from the command line. It and UsedBy are also empty when the
	// account is gone.
	CreatedBy, UsedBy    string
	CreatedAt, ExpiresAt time.Time
}

// MakeAdmin gives the user with the name the admin role.
func (s *Service) MakeAdmin(ctx context.Context, username string) error {
	username = normalize(username)
	changed, err := s.q.MakeAdmin(ctx, username)
	if err != nil {
		return fmt.Errorf("make admin: %w", err)
	}
	if changed == 0 {
		return fmt.Errorf("%w: there is no account with the name %q", ErrNotFound, username)
	}
	return nil
}

// Accounts returns all accounts by name.
func (s *Service) Accounts(ctx context.Context) ([]Account, error) {
	rows, err := s.q.ListAccounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	accounts := make([]Account, len(rows))
	for i, row := range rows {
		accounts[i] = Account{
			User:    User{ID: row.ID, Username: row.Username, Admin: row.IsAdmin},
			Blocked: row.BlockedAt.Valid, CreatedAt: row.CreatedAt.Time, InvitedBy: row.InvitedBy,
			Lineups: int(row.Lineups), Sets: int(row.Sets), Strats: int(row.Strats),
		}
	}
	return accounts, nil
}

// ChangeAccount renames, blocks or unblocks an account or changes its role. Blocking ends all
// sessions and revokes the open invitations of the user.
func (s *Service) ChangeAccount(ctx context.Context, id uuid.UUID, change AccountChange) error {
	return s.inTx(ctx, func(q *dbgen.Queries) error {
		losesAdmin := change.Admin != nil && !*change.Admin || change.Blocked != nil && *change.Blocked
		if err := lockAccounts(ctx, q, losesAdmin, id); err != nil {
			return err
		}
		if change.Username != nil {
			if err := rename(ctx, q, id, *change.Username); err != nil {
				return err
			}
		}
		if change.Admin != nil {
			if err := q.SetAdmin(ctx, dbgen.SetAdminParams{ID: id, IsAdmin: *change.Admin}); err != nil {
				return fmt.Errorf("set admin: %w", err)
			}
		}
		switch {
		case change.Blocked == nil:
			return nil
		case *change.Blocked:
			return block(ctx, q, id)
		}
		if err := q.UnblockAccount(ctx, id); err != nil {
			return fmt.Errorf("unblock account: %w", err)
		}
		return nil
	})
}

func rename(ctx context.Context, q *dbgen.Queries, id uuid.UUID, username string) error {
	username = normalize(username)
	if err := validateUsername(username); err != nil {
		return err
	}
	err := q.RenameAccount(ctx, dbgen.RenameAccountParams{ID: id, Username: username})
	if isUniqueViolation(err) {
		return ErrUsernameTaken
	}
	if err != nil {
		return fmt.Errorf("rename account: %w", err)
	}
	return nil
}

func block(ctx context.Context, q *dbgen.Queries, id uuid.UUID) error {
	if err := q.BlockAccount(ctx, id); err != nil {
		return fmt.Errorf("block account: %w", err)
	}
	if err := q.DeleteSessionsOfUser(ctx, id); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	if err := q.RevokeInvitationsOfUser(ctx, id); err != nil {
		return fmt.Errorf("revoke invitations: %w", err)
	}
	return nil
}

// DeleteAccount deletes an account with its sessions, open invitations, favorites and demos.
// Its lineups, sets and strats go to the recipient or, without one, are deleted as well.
func (s *Service) DeleteAccount(ctx context.Context, id uuid.UUID, recipient uuid.NullUUID) (Leftovers, error) {
	accounts := []uuid.UUID{id}
	if recipient.Valid {
		if recipient.UUID == id {
			return Leftovers{}, ErrInvalidRecipient
		}
		accounts = append(accounts, recipient.UUID)
	}

	var left Leftovers
	err := s.inTx(ctx, func(q *dbgen.Queries) error {
		err := lockAccounts(ctx, q, true, accounts...)
		if err != nil {
			return err
		}
		if left.Strats, err = q.ListStratsOfUser(ctx, id); err != nil {
			return fmt.Errorf("list strats: %w", err)
		}
		if recipient.Valid {
			err = transfer(ctx, q, id, recipient.UUID)
		} else {
			left.Files, err = filesOf(ctx, q, id)
		}
		if err != nil {
			return err
		}
		if err := q.RevokeInvitationsOfUser(ctx, id); err != nil {
			return fmt.Errorf("revoke invitations: %w", err)
		}
		if err := q.DeleteAccount(ctx, id); err != nil {
			return fmt.Errorf("delete account: %w", err)
		}
		return nil
	})
	if err != nil {
		return Leftovers{}, err
	}
	return left, nil
}

func transfer(ctx context.Context, q *dbgen.Queries, from, to uuid.UUID) error {
	if err := q.TransferLineups(ctx, dbgen.TransferLineupsParams{OwnerID: from, Recipient: to}); err != nil {
		return fmt.Errorf("transfer lineups: %w", err)
	}
	if err := q.TransferSets(ctx, dbgen.TransferSetsParams{OwnerID: from, Recipient: to}); err != nil {
		return fmt.Errorf("transfer sets: %w", err)
	}
	if err := q.TransferStrats(ctx, dbgen.TransferStratsParams{OwnerID: from, Recipient: to}); err != nil {
		return fmt.Errorf("transfer strats: %w", err)
	}
	return nil
}

// filesOf returns the screenshots of a user and keeps new ones from being added until the end
// of the transaction.
func filesOf(ctx context.Context, q *dbgen.Queries, user uuid.UUID) ([]string, error) {
	if err := q.LockLineupsOfUser(ctx, user); err != nil {
		return nil, fmt.Errorf("lock lineups: %w", err)
	}
	files, err := q.ListMediaPathsOfUser(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("list media: %w", err)
	}
	return files, nil
}

// lockAccounts makes sure that the accounts exist and that nobody else changes them until the
// end of the transaction. With losesAdmin, the first one is about to lose its access, which
// is refused if no other admin could log in then.
func lockAccounts(ctx context.Context, q *dbgen.Queries, losesAdmin bool, ids ...uuid.UUID) error {
	if losesAdmin {
		admins, err := q.LockActiveAdmins(ctx)
		if err != nil {
			return fmt.Errorf("lock admins: %w", err)
		}
		if len(admins) == 1 && admins[0] == ids[0] {
			return ErrLastAdmin
		}
	}
	locked, err := q.LockAccounts(ctx, ids)
	if err != nil {
		return fmt.Errorf("lock accounts: %w", err)
	}
	switch {
	case !slices.Contains(locked, ids[0]):
		return ErrNotFound
	case len(locked) < len(ids):
		return ErrInvalidRecipient
	}
	return nil
}

// Invitations returns all invitations, the newest first.
func (s *Service) Invitations(ctx context.Context) ([]IssuedInvitation, error) {
	rows, err := s.q.ListInvitations(ctx)
	if err != nil {
		return nil, fmt.Errorf("list invitations: %w", err)
	}
	invitations := make([]IssuedInvitation, len(rows))
	for i, row := range rows {
		status := InvitationOpen
		switch {
		case row.UsedAt.Valid:
			status = InvitationUsed
		case !row.ExpiresAt.Time.After(s.now()):
			status = InvitationExpired
		}
		invitations[i] = IssuedInvitation{
			ID: row.ID, Status: status, CreatedBy: row.CreatedBy.String, UsedBy: row.UsedBy.String,
			CreatedAt: row.CreatedAt.Time, ExpiresAt: row.ExpiresAt.Time,
		}
	}
	return invitations, nil
}

// RevokeInvitation makes the code of an open invitation useless.
func (s *Service) RevokeInvitation(ctx context.Context, id uuid.UUID) error {
	revoked, err := s.q.RevokeInvitation(ctx, id)
	if err != nil {
		return fmt.Errorf("revoke invitation: %w", err)
	}
	if revoked == 0 {
		return ErrNotFound
	}
	return nil
}

// inTx runs fn in a transaction and commits it if fn succeeds.
func (s *Service) inTx(ctx context.Context, fn func(q *dbgen.Queries) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

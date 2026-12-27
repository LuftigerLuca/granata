package auth

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LuftigerLuca/granata/backend/internal/access"
	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

const (
	// SessionTTL is how long a session stays valid.
	SessionTTL = 30 * 24 * time.Hour
	// InvitationTTL is how long an invitation code can be redeemed.
	InvitationTTL = 7 * 24 * time.Hour

	minPasswordLen = 12
	maxPasswordLen = 128 // bounds the work Argon2id has to do per request

	uniqueViolation = "23505"
)

var (
	// ErrInvalidInput means username or password do not meet the rules.
	ErrInvalidInput = errors.New("invalid input")
	// ErrInvalidInvitation means the code is unknown, expired or already used.
	ErrInvalidInvitation = errors.New("invalid or expired invitation")
	// ErrUsernameTaken means another user already has the username.
	ErrUsernameTaken = errors.New("username is taken")
	// ErrInvalidCredentials means unknown user or wrong password.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrBlocked means that an admin has blocked the account.
	ErrBlocked = errors.New("the account is blocked")
	// ErrUnauthenticated means there is no valid session.
	ErrUnauthenticated = errors.New("unauthenticated")

	usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)
)

// dummyHash belongs to no account. It is verified for unknown usernames so that
// a login attempt takes the same time whether the user exists or not. It must use
// the current Argon2id parameters; a test checks that.
const dummyHash = "$argon2id$v=19$m=19456,t=2,p=1$z3FlHXE5wHXhAJ2yyXJsxg$cJIh+P+kU68TmNOHhP82uIh0n8SI+Hnn4Leg7pMU5BY"

// DB is the database access the service needs: queries and transactions.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// User is an account.
type User struct {
	ID       uuid.UUID
	Username string
	Admin    bool
}

// Access returns what decides which content the user can change.
func (u User) Access() access.User { return access.User{ID: u.ID, Admin: u.Admin} }

// Session is a login of a user. Token is the secret for the cookie.
type Session struct {
	Token     string
	ExpiresAt time.Time
}

// Invitation is a code that allows one registration. Code is shown only once.
type Invitation struct {
	Code      string
	ExpiresAt time.Time
}

// Service implements registration, login and session handling.
type Service struct {
	db  DB
	q   *dbgen.Queries
	now func() time.Time
}

// NewService returns a Service on top of db.
func NewService(db DB) *Service {
	return &Service{db: db, q: dbgen.New(db), now: time.Now}
}

// Register creates an account with a valid invitation and logs the user in.
// The invitation is only consumed if the whole registration succeeds. Wrong codes are
// limited for each client, which is the address the request comes from.
func (s *Service) Register(ctx context.Context, client, username, password, code string) (User, Session, error) {
	username = normalize(username)
	if err := validate(username, password); err != nil {
		return User{}, Session{}, err
	}
	key := registrationKey(client)
	if err := s.checkClient(ctx, key, maxInvitationFailures); err != nil {
		return User{}, Session{}, err
	}
	user, session, err := s.redeem(ctx, username, password, code)
	if errors.Is(err, ErrInvalidInvitation) {
		err = s.clientFailed(ctx, key, maxInvitationFailures, err)
	}
	return user, session, err
}

// redeem creates the account and its first session in one transaction.
func (s *Service) redeem(ctx context.Context, username, password, code string) (User, Session, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, Session{}, err
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return User{}, Session{}, fmt.Errorf("begin registration: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	invitation, err := q.LockUsableInvitation(ctx, hashToken(code))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, Session{}, ErrInvalidInvitation
	}
	if err != nil {
		return User{}, Session{}, fmt.Errorf("find invitation: %w", err)
	}

	row, err := q.CreateUser(ctx, dbgen.CreateUserParams{Username: username, PasswordHash: hash})
	if isUniqueViolation(err) {
		return User{}, Session{}, ErrUsernameTaken
	}
	if err != nil {
		return User{}, Session{}, fmt.Errorf("create user: %w", err)
	}

	err = q.MarkInvitationUsed(ctx, dbgen.MarkInvitationUsedParams{
		ID:     invitation.ID,
		UsedBy: uuid.NullUUID{UUID: row.ID, Valid: true},
	})
	if err != nil {
		return User{}, Session{}, fmt.Errorf("mark invitation used: %w", err)
	}

	session, err := s.createSession(ctx, q, row)
	if err != nil {
		return User{}, Session{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, Session{}, fmt.Errorf("commit registration: %w", err)
	}
	return toUser(row), session, nil
}

// Login checks the credentials and starts a session. Failures are limited for each
// client, which is the address the request comes from. While a client is blocked, not
// even the right password helps, so an attacker does not learn that they found it.
// Only somebody with the right password learns that an account is blocked by an admin.
func (s *Service) Login(ctx context.Context, client, username, password string) (User, Session, error) {
	username = normalize(username)
	if err := s.startLogin(ctx, client, username); err != nil {
		return User{}, Session{}, err
	}
	row, err := s.q.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		_, _ = VerifyPassword(password, dummyHash)
		return User{}, Session{}, s.clientFailed(ctx, loginClientKey(client), maxClientFailures, ErrInvalidCredentials)
	}
	if err != nil {
		return User{}, Session{}, fmt.Errorf("find user: %w", err)
	}

	ok, err := VerifyPassword(password, row.PasswordHash)
	if err != nil {
		return User{}, Session{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return User{}, Session{}, s.clientFailed(ctx, loginClientKey(client), maxClientFailures, ErrInvalidCredentials)
	}
	if err := s.loginSucceeded(ctx, client, username); err != nil {
		return User{}, Session{}, err
	}

	if row.BlockedAt.Valid {
		return User{}, Session{}, ErrBlocked
	}

	session, err := s.createSession(ctx, s.q, row)
	if err != nil {
		return User{}, Session{}, err
	}
	return toUser(row), session, nil
}

// Logout ends the session of the token. An unknown token is not an error.
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if err := s.q.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// Authenticate returns the user of a session token, or ErrUnauthenticated. It counts as activity
// of the user, which decides when a visit ends (see the query MarkActive).
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	row, err := s.findSession(ctx, token)
	if err != nil {
		return User{}, err
	}
	if row.ActivityOutdated {
		if err := s.q.MarkActive(ctx, row.User.ID); err != nil {
			return User{}, fmt.Errorf("mark user active: %w", err)
		}
	}
	return toUser(row.User), nil
}

// CheckSession is Authenticate for what the app does on its own, like keeping a stream open. It
// does not count as activity of the user.
func (s *Service) CheckSession(ctx context.Context, token string) (User, error) {
	row, err := s.findSession(ctx, token)
	return toUser(row.User), err
}

func (s *Service) findSession(ctx context.Context, token string) (dbgen.GetUserBySessionTokenHashRow, error) {
	if token == "" {
		return dbgen.GetUserBySessionTokenHashRow{}, ErrUnauthenticated
	}
	row, err := s.q.GetUserBySessionTokenHash(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return dbgen.GetUserBySessionTokenHashRow{}, ErrUnauthenticated
	}
	if err != nil {
		return dbgen.GetUserBySessionTokenHashRow{}, fmt.Errorf("find session: %w", err)
	}
	return row, nil
}

// CreateInvitation creates an invitation code. createdBy is not valid for the
// first invitation, which is created from the command line.
func (s *Service) CreateInvitation(ctx context.Context, createdBy uuid.NullUUID) (Invitation, error) {
	code, hash, err := newToken()
	if err != nil {
		return Invitation{}, err
	}
	expires := s.now().Add(InvitationTTL)
	_, err = s.q.CreateInvitation(ctx, dbgen.CreateInvitationParams{
		CodeHash:  hash,
		CreatedBy: createdBy,
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if err != nil {
		return Invitation{}, fmt.Errorf("create invitation: %w", err)
	}
	return Invitation{Code: code, ExpiresAt: expires}, nil
}

func toUser(row dbgen.User) User {
	return User{ID: row.ID, Username: row.Username, Admin: row.IsAdmin}
}

// createSession starts a session of the user as it was read when the password was checked. If
// the account was blocked or got a new password since then, there is no session.
func (s *Service) createSession(ctx context.Context, q *dbgen.Queries, user dbgen.User) (Session, error) {
	token, hash, err := newToken()
	if err != nil {
		return Session{}, err
	}
	expires := s.now().Add(SessionTTL)
	_, err = q.CreateSession(ctx, dbgen.CreateSessionParams{
		TokenHash: hash, UserID: user.ID, PasswordHash: user.PasswordHash,
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	return Session{Token: token, ExpiresAt: expires}, nil
}

func normalize(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func validate(username, password string) error {
	if err := validateUsername(username); err != nil {
		return err
	}
	return validatePassword(password)
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return fmt.Errorf("%w: username must be 3 to 32 characters of a-z, 0-9 and _", ErrInvalidInput)
	}
	return nil
}

func validatePassword(password string) error {
	if n := len(password); n < minPasswordLen || n > maxPasswordLen {
		return fmt.Errorf("%w: password must be %d to %d characters", ErrInvalidInput, minPasswordLen, maxPasswordLen)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

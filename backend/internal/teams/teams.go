// Package teams manages groups of users and what each member may do.
package teams

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/LuftigerLuca/granata/backend/internal/db/dbgen"
)

const (
	// MaxMembers is the number of members a team can have, the owner included.
	MaxMembers = 50

	maxNameLength = 120
)

// Errors of the service. ErrInvalidInput is wrapped and explains what is wrong.
var (
	ErrInvalidInput = errors.New("invalid team")
	// ErrNotFound means that the team does not exist or the user is not a member of it, or
	// that the member that should change is not one.
	ErrNotFound      = errors.New("there is no such team or member")
	ErrForbidden     = errors.New("only the owner of the team can do this")
	ErrUnknownUser   = errors.New("there is no user with this name")
	ErrAlreadyMember = errors.New("this user is a member of the team already")
	ErrFull          = fmt.Errorf("a team can have at most %d members", MaxMembers)
	ErrOwner         = errors.New("the owner cannot leave the team or get another role")
)

// DB is what the service needs from the database; a *pgxpool.Pool satisfies it.
type DB interface {
	dbgen.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Team is a team as one of its members sees it.
type Team struct {
	ID   uuid.UUID
	Name string
	// Role is what the user who asked may do.
	Role      dbgen.TeamRole
	Members   int
	CreatedAt time.Time
}

// Member is a user in a team.
type Member struct {
	ID       uuid.UUID
	Username string
	Role     dbgen.TeamRole
}

// Service manages teams.
type Service struct {
	db DB
	q  *dbgen.Queries
}

// NewService returns a Service on top of db.
func NewService(db DB) *Service {
	return &Service{db: db, q: dbgen.New(db)}
}

// Create makes a team that the user owns.
func (s *Service) Create(ctx context.Context, user uuid.UUID, name string) (Team, error) {
	name, err := normalizeName(name)
	if err != nil {
		return Team{}, err
	}
	var team Team
	err = s.inTx(ctx, func(q *dbgen.Queries) error {
		row, err := q.CreateTeam(ctx, name)
		if err != nil {
			return fmt.Errorf("create team: %w", err)
		}
		if _, err := q.AddTeamMember(ctx, dbgen.AddTeamMemberParams{TeamID: row.ID, UserID: user, Role: dbgen.TeamRoleOwner}); err != nil {
			return fmt.Errorf("add owner: %w", err)
		}
		team = toTeam(row, dbgen.TeamRoleOwner, 1)
		return nil
	})
	return team, err
}

// List returns the teams that the user is a member of, sorted by name.
func (s *Service) List(ctx context.Context, user uuid.UUID) ([]Team, error) {
	rows, err := s.q.ListTeams(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("list teams: %w", err)
	}
	teams := make([]Team, len(rows))
	for i, row := range rows {
		teams[i] = toTeam(row.Team, row.Role, row.Members)
	}
	return teams, nil
}

// Get returns a team of the user and its members, the owner first.
func (s *Service) Get(ctx context.Context, user, id uuid.UUID) (Team, []Member, error) {
	row, err := s.q.GetTeam(ctx, dbgen.GetTeamParams{ID: id, UserID: user})
	if err != nil {
		return Team{}, nil, orNotFound("get team", ErrNotFound, err)
	}
	rows, err := s.q.ListTeamMembers(ctx, id)
	if err != nil {
		return Team{}, nil, fmt.Errorf("list members: %w", err)
	}
	members := make([]Member, len(rows))
	for i, m := range rows {
		members[i] = Member(m)
	}
	return toTeam(row.Team, row.Role, row.Members), members, nil
}

// Rename changes the name of a team that the user owns.
func (s *Service) Rename(ctx context.Context, user, id uuid.UUID, name string) error {
	name, err := normalizeName(name)
	if err != nil {
		return err
	}
	return s.asOwner(ctx, user, id, func(q *dbgen.Queries) error {
		return wrap("rename team", q.RenameTeam(ctx, dbgen.RenameTeamParams{ID: id, Name: name}))
	})
}

// Delete removes a team that the user owns. Its sets are private again.
func (s *Service) Delete(ctx context.Context, user, id uuid.UUID) error {
	return s.asOwner(ctx, user, id, func(q *dbgen.Queries) error {
		if err := q.SeparateMembers(ctx, id); err != nil {
			return fmt.Errorf("clean up sets: %w", err)
		}
		return wrap("delete team", q.DeleteTeam(ctx, id))
	})
}

// AddMember adds the user with this name to a team that the user owns.
func (s *Service) AddMember(ctx context.Context, user, id uuid.UUID, username string, role dbgen.TeamRole) (Member, error) {
	if err := checkRole(role); err != nil {
		return Member{}, err
	}
	// Usernames are stored in lower case.
	username = strings.ToLower(strings.TrimSpace(username))
	if !isText(username) {
		return Member{}, ErrUnknownUser
	}
	var member Member
	err := s.asOwner(ctx, user, id, func(q *dbgen.Queries) error {
		found, err := q.GetUserByUsername(ctx, username)
		if err != nil {
			return orNotFound("find user", ErrUnknownUser, err)
		}
		count, err := q.CountTeamMembers(ctx, id)
		if err != nil {
			return fmt.Errorf("count members: %w", err)
		}
		added, err := q.AddTeamMember(ctx, dbgen.AddTeamMemberParams{TeamID: id, UserID: found.ID, Role: role})
		switch {
		case err != nil:
			return fmt.Errorf("add member: %w", err)
		case added == 0:
			return ErrAlreadyMember
		case count >= MaxMembers:
			return ErrFull // which undoes the insert
		}
		member = Member{ID: found.ID, Username: found.Username, Role: role}
		return nil
	})
	return member, err
}

// SetRole changes what a member of a team that the user owns may do.
func (s *Service) SetRole(ctx context.Context, user, id, member uuid.UUID, role dbgen.TeamRole) error {
	if err := checkRole(role); err != nil {
		return err
	}
	return s.asOwner(ctx, user, id, func(q *dbgen.Queries) error {
		if member == user {
			return ErrOwner
		}
		changed, err := q.SetTeamRole(ctx, dbgen.SetTeamRoleParams{TeamID: id, UserID: member, Role: role})
		return oneRow("set role", changed, err)
	})
}

// RemoveMember takes a member out of a team. The owner can remove everybody else, the
// other members only themselves. The sets and lineups of the member leave the team as well.
func (s *Service) RemoveMember(ctx context.Context, user, id, member uuid.UUID) error {
	return s.change(ctx, user, id, func(q *dbgen.Queries, role dbgen.TeamRole) error {
		isOwner := role == dbgen.TeamRoleOwner
		switch {
		case isOwner && member == user:
			return ErrOwner
		case !isOwner && member != user:
			return ErrForbidden
		}
		if err := q.SeparateMember(ctx, dbgen.SeparateMemberParams{TeamID: id, UserID: member}); err != nil {
			return fmt.Errorf("clean up sets: %w", err)
		}
		removed, err := q.RemoveTeamMember(ctx, dbgen.RemoveTeamMemberParams{TeamID: id, UserID: member})
		return oneRow("remove member", removed, err)
	})
}

// asOwner runs fn like change, but only for the owner of the team.
func (s *Service) asOwner(ctx context.Context, user, id uuid.UUID, fn func(q *dbgen.Queries) error) error {
	return s.change(ctx, user, id, func(q *dbgen.Queries, role dbgen.TeamRole) error {
		if role != dbgen.TeamRoleOwner {
			return ErrForbidden
		}
		return fn(q)
	})
}

// change runs fn with the role of the user, while nobody else can change the team.
func (s *Service) change(ctx context.Context, user, id uuid.UUID, fn func(q *dbgen.Queries, role dbgen.TeamRole) error) error {
	return s.inTx(ctx, func(q *dbgen.Queries) error {
		role, err := q.LockTeam(ctx, dbgen.LockTeamParams{ID: id, UserID: user})
		if err != nil {
			return orNotFound("lock team", ErrNotFound, err)
		}
		return fn(q, role)
	})
}

func (s *Service) inTx(ctx context.Context, fn func(q *dbgen.Queries) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}
	return wrap("commit", tx.Commit(ctx))
}

func wrap(action string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	return nil
}

// orNotFound turns a missing row into the given error and wraps every other one.
func orNotFound(action string, notFound, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound
	}
	return wrap(action, err)
}

// oneRow returns ErrNotFound when the statement did not touch a row.
func oneRow(action string, rows int64, err error) error {
	if err == nil && rows == 0 {
		return ErrNotFound
	}
	return wrap(action, err)
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength || !isText(name) {
		return "", fmt.Errorf("%w: the name must have 1 to %d characters", ErrInvalidInput, maxNameLength)
	}
	return name, nil
}

// checkRole refuses the role of the owner, which is not given away.
func checkRole(role dbgen.TeamRole) error {
	if role != dbgen.TeamRoleEditor && role != dbgen.TeamRoleViewer {
		return fmt.Errorf("%w: the role must be editor or viewer", ErrInvalidInput)
	}
	return nil
}

// isText reports whether Postgres can store the string.
func isText(s string) bool {
	return utf8.ValidString(s) && !strings.Contains(s, "\x00")
}

func toTeam(row dbgen.Team, role dbgen.TeamRole, members int64) Team {
	return Team{ID: row.ID, Name: row.Name, Role: role, Members: int(members), CreatedAt: row.CreatedAt.Time}
}

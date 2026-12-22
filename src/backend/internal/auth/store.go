package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/dbx"
)

const userColumns = "id, public_id::text AS public_id, email, institutional_id, full_name, date_of_birth, role, program_track, cohort_year, is_active, created_at"

// Store holds the database dependency for account and credential queries.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// credentials is a user together with their password hash. It never leaves
// the auth package so the hash cannot be serialized by accident.
type credentials struct {
	User
	PasswordHash string
	Version      int64
}

// userByID returns pgx.ErrNoRows (wrapped) when no user has the given ID.
func (s *Store) userByID(ctx context.Context, id int64) (User, error) {
	rows, err := s.db.Query(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", id)
	if err != nil {
		return User{}, fmt.Errorf("find user %d: %w", id, err)
	}
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		return User{}, fmt.Errorf("find user %d: %w", id, err)
	}
	return u, nil
}

// credentialsByIdentifier returns pgx.ErrNoRows (wrapped) when no user has the
// given institutional identifier or registered email.
func (s *Store) credentialsByIdentifier(ctx context.Context, identifier string) (credentials, error) {
	rows, err := s.db.Query(ctx, "SELECT "+userColumns+", password_hash, coalesce((to_jsonb(users)->>'version')::bigint,0) AS version FROM users WHERE institutional_id = $1 OR email = lower($1)", identifier)
	if err != nil {
		return credentials{}, fmt.Errorf("find credentials by identifier: %w", err)
	}
	c, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[credentials])
	if err != nil {
		return credentials{}, fmt.Errorf("find credentials by identifier: %w", err)
	}
	return c, nil
}

// updateUser changes profile fields. The institutional identifier is the
// sign-in key and cannot change (BR-18).
func (s *Store) updateUser(ctx context.Context, id int64, input UserUpdate) (User, error) {
	if input.DateOfBirth == nil && input.FullName == nil {
		return User{}, errors.New("update user: no fields to update")
	}
	rows, err := s.db.Query(ctx, `
		UPDATE users
		SET full_name = COALESCE($2, full_name),
			date_of_birth = COALESCE($3, date_of_birth)
		WHERE id = $1
		RETURNING `+userColumns,
		id, input.FullName, input.DateOfBirth)
	if err != nil {
		return User{}, fmt.Errorf("update user %d: %w", id, err)
	}
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[User])
	if err != nil {
		return User{}, fmt.Errorf("update user %d: %w", id, err)
	}
	return u, nil
}

// listStudents returns up to 50 students whose email, name, or institutional
// ID contains the query. Rank exact IDs and emails before the limit.
func (s *Store) listStudents(ctx context.Context, query string) ([]User, error) {
	rows, err := s.db.Query(ctx, `
		SELECT `+userColumns+` FROM users
		WHERE role = 'STUDENT'
			AND (email ILIKE $1 OR full_name ILIKE $1 OR institutional_id ILIKE $1)
		ORDER BY (lower(institutional_id) = lower($2)) DESC,
		         (lower(email) = lower($2)) DESC, full_name, id
		LIMIT 50`, dbx.ContainsPattern(query), strings.TrimSpace(query))
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[User])
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	return users, nil
}

func (s *Store) updatePasswordHash(ctx context.Context, id int64, hash, prior string) error {
	if _, err := s.db.Exec(ctx, "UPDATE users SET password_hash = $2 WHERE id = $1 AND password_hash=$3", id, hash, prior); err != nil {
		return fmt.Errorf("update password hash of user %d: %w", id, err)
	}
	return nil
}

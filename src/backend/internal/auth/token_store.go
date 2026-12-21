package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// versionedUser is a user with their directory version. Only the identity
// service schema versions users; elsewhere the version is 0.
type versionedUser struct {
	User
	Version int64
}

func (s *Store) versionedUser(ctx context.Context, id int64) (versionedUser, error) {
	rows, err := s.db.Query(ctx, "SELECT "+userColumns+
		", coalesce((to_jsonb(users) ->> 'version')::bigint, 0) AS version FROM users WHERE id = $1", id)
	if err != nil {
		return versionedUser{}, fmt.Errorf("find user %d: %w", id, err)
	}
	u, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[versionedUser])
	if err != nil {
		return versionedUser{}, fmt.Errorf("find user %d: %w", id, err)
	}
	return u, nil
}

// startRefreshFamily stores the first refresh token of a login and returns
// its expiry. Expired tokens of the user are removed at the same time.
func (s *Store) startRefreshFamily(ctx context.Context, userID int64, hash []byte, family uuid.UUID, version int64) (time.Time, error) {
	var expires time.Time
	err := s.db.QueryRow(ctx, `
		WITH purged AS (DELETE FROM refresh_tokens WHERE user_id = $1 AND expires_at <= now())
		INSERT INTO refresh_tokens (token_hash, user_id, family_id, expires_at)
		SELECT $2,id,$3,now()+make_interval(secs=>$4) FROM users WHERE id=$1 AND is_active AND coalesce((to_jsonb(users)->>'version')::bigint,0)=$5 FOR SHARE
		RETURNING expires_at`, userID, hash, family, RefreshTTL.Seconds(), version).Scan(&expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("store refresh token of user %d: %w", userID, err)
	}
	return expires, nil
}

// rotateRefreshToken marks a refresh token used and stores its successor,
// which keeps the family's expiry. A token used again after the grace period
// revokes its family.
func (s *Store) rotateRefreshToken(ctx context.Context, hash, nextHash []byte) (int64, time.Time, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	defer tx.Rollback(ctx)
	// Match account-reset lock order before taking the refresh row lock.
	if _, err := tx.Exec(ctx, "SELECT u.id FROM users u JOIN refresh_tokens t ON t.user_id=u.id WHERE t.token_hash=$1 FOR SHARE OF u", hash); err != nil {
		return 0, time.Time{}, err
	}
	var (
		id, userID              int64
		family                  uuid.UUID
		expires                 time.Time
		usable, rotated, reused bool
	)
	err = tx.QueryRow(ctx, `
		SELECT t.id, t.user_id, t.family_id, t.expires_at,
			t.revoked_at IS NULL AND t.expires_at > now() AND u.is_active,
			t.rotated_at IS NOT NULL,
			coalesce(t.rotated_at <= now() - make_interval(secs => $2), false)
		FROM refresh_tokens t JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = $1
		FOR UPDATE OF t`, hash, refreshReuseGrace.Seconds()).
		Scan(&id, &userID, &family, &expires, &usable, &rotated, &reused)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, time.Time{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	if !usable {
		return 0, time.Time{}, ErrInvalidRefreshToken
	}
	if rotated && reused {
		if _, err := tx.Exec(ctx, `
			UPDATE refresh_tokens SET revoked_at = now()
			WHERE family_id = $1 AND revoked_at IS NULL`, family); err != nil {
			return 0, time.Time{}, fmt.Errorf("revoke reused refresh token family: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return 0, time.Time{}, fmt.Errorf("revoke reused refresh token family: %w", err)
		}
		return 0, time.Time{}, ErrInvalidRefreshToken
	}
	if !rotated {
		if _, err := tx.Exec(ctx, "UPDATE refresh_tokens SET rotated_at = now() WHERE id = $1", id); err != nil {
			return 0, time.Time{}, fmt.Errorf("rotate refresh token: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (token_hash, user_id, family_id, expires_at)
		VALUES ($1, $2, $3, $4)`, nextHash, userID, family, expires); err != nil {
		return 0, time.Time{}, fmt.Errorf("store rotated refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, time.Time{}, fmt.Errorf("rotate refresh token: %w", err)
	}
	return userID, expires, nil
}

func (s *Store) revokeRefreshFamily(ctx context.Context, userID int64, hash []byte) error {
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE revoked_at IS NULL AND family_id = (
			SELECT family_id FROM refresh_tokens WHERE token_hash = $1 AND user_id = $2)`, hash, userID)
	if err != nil {
		return fmt.Errorf("revoke refresh token of user %d: %w", userID, err)
	}
	return nil
}

func (s *Store) revokeUserRefreshTokens(ctx context.Context, userID int64) error {
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	if err != nil {
		return fmt.Errorf("revoke refresh tokens of user %d: %w", userID, err)
	}
	return nil
}

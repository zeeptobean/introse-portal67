package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
)

const (
	// RefreshTTL is the lifetime of a login (NFR-06: at most 7 days).
	// Refreshing rotates the token but never extends the login.
	RefreshTTL = 7 * 24 * time.Hour
	// refreshReuseGrace lets parallel requests that raced to refresh with the
	// same token succeed. A rotated token presented later is treated as
	// stolen, and its whole family is revoked.
	refreshReuseGrace = 30 * time.Second
)

var ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")

// TokenPair is the response to a login or refresh.
type TokenPair struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshToken     string `json:"refresh_token"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	User             User   `json:"user"`
}

// Tokens issues access tokens and keeps the refresh tokens.
type Tokens struct {
	store  *Store
	signer *authn.Signer
}

func NewTokens(store *Store, signer *authn.Signer) *Tokens {
	return &Tokens{store: store, signer: signer}
}

// Login starts a new refresh token family for the user.
func (t *Tokens) Login(ctx context.Context, userID, version int64) (TokenPair, error) {
	refresh, hash, err := newRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	expires, err := t.store.startRefreshFamily(ctx, userID, hash, uuid.New(), version)
	if err != nil {
		return TokenPair{}, err
	}
	return t.pair(ctx, userID, refresh, expires)
}

// Refresh exchanges a refresh token for a new pair.
func (t *Tokens) Refresh(ctx context.Context, refresh string) (TokenPair, error) {
	if refresh == "" || len(refresh) > 128 {
		return TokenPair{}, ErrInvalidRefreshToken
	}
	next, nextHash, err := newRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	userID, expires, err := t.store.rotateRefreshToken(ctx, hashRefreshToken(refresh), nextHash)
	if err != nil {
		return TokenPair{}, err
	}
	return t.pair(ctx, userID, next, expires)
}

// Revoke ends the login of the given refresh token, or every login of the
// user when the token is empty.
func (t *Tokens) Revoke(ctx context.Context, userID int64, refresh string) error {
	if refresh == "" {
		return t.store.revokeUserRefreshTokens(ctx, userID)
	}
	return t.store.revokeRefreshFamily(ctx, userID, hashRefreshToken(refresh))
}

func (t *Tokens) pair(ctx context.Context, userID int64, refresh string, expires time.Time) (TokenPair, error) {
	u, err := t.store.versionedUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !u.IsActive) {
		return TokenPair{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return TokenPair{}, err
	}
	// A concurrent administrative reset may have committed between rotation
	// and loading the user's current role. Never mint the new role from a revoked family.
	var valid bool
	if err := t.store.db.QueryRow(ctx, "SELECT EXISTS(SELECT FROM refresh_tokens WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>now())", hashRefreshToken(refresh)).Scan(&valid); err != nil {
		return TokenPair{}, err
	}
	if !valid {
		return TokenPair{}, ErrInvalidRefreshToken
	}
	access, claims, err := t.signer.Sign(accessClaims(u.User, u.Version))
	if err != nil {
		return TokenPair{}, err
	}
	// The database clock set the expiry; stay within bounds if this clock differs.
	refreshIn := min(max(int(time.Until(expires).Seconds()), 0), int(RefreshTTL.Seconds()))
	return TokenPair{
		AccessToken:      access,
		TokenType:        "Bearer",
		ExpiresIn:        int(claims.ExpiresAt.Sub(claims.IssuedAt.Time).Seconds()),
		RefreshToken:     refresh,
		RefreshExpiresIn: refreshIn,
		User:             u.User,
	}, nil
}

// accessClaims are the ADR-003 claims of a user.
func accessClaims(u User, version int64) authn.Claims {
	claims := authn.Claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(u.ID, 10)},
		Role:             string(u.Role),
		AccountPublicID:  u.PublicID,
		Version:          version,
	}
	if u.Role == RoleStudent {
		claims.StudentID = u.InstitutionalID
		if u.ProgramTrack != nil {
			claims.ProgramTrack = string(*u.ProgramTrack)
		}
		if u.CohortYear != nil {
			claims.Cohort = int(*u.CohortYear)
		}
	} else {
		claims.StaffID = u.InstitutionalID
	}
	return claims
}

// newRefreshToken returns an opaque random token and the digest under which
// it is stored.
func newRefreshToken() (string, []byte, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", nil, fmt.Errorf("generate refresh token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	return token, hashRefreshToken(token), nil
}

func hashRefreshToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

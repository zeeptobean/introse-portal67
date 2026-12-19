// Package authn issues and verifies the access tokens of ADR-003: short-lived
// RS256 JWTs that every service validates locally, without calling identity.
package authn

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// Issuer and Audience bind tokens to this deployment.
	Issuer   = "portal67-identity"
	Audience = "portal67"
	// AccessTTL is the lifetime of an access token (NFR-06: at most 15 minutes).
	AccessTTL = 15 * time.Minute

	keyBits        = 2048
	maxTokenLength = 4096
)

var (
	ErrInvalidToken = errors.New("invalid or expired access token")
	encoding        = base64.RawURLEncoding
)

// Claims are the contents of an access token. Subject holds the user ID.
type Claims struct {
	jwt.RegisteredClaims
	Role            string `json:"role"`
	AccountPublicID string `json:"account_public_id,omitempty"`
	// StudentID is the MSSV of a student; StaffID is the MSCB of anyone else.
	StudentID    string `json:"student_id,omitempty"`
	StaffID      string `json:"staff_id,omitempty"`
	ProgramTrack string `json:"program_track,omitempty"`
	Cohort       int    `json:"cohort,omitempty"`
	// Version is the user's directory version when the token was issued. The
	// gateway rejects tokens older than the latest change to the account.
	Version int64 `json:"ver"`
}

// UserID returns the user ID in the subject claim, or 0 if it is not one.
func (c Claims) UserID() int64 {
	id, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

// Signer issues access tokens with an RSA private key.
type Signer struct {
	key *rsa.PrivateKey
	kid string
	// Now replaces the clock in tests.
	Now func() time.Time
}

// ParseSigningKey reads a base64url PKCS #8 RSA private key, as printed by
// GenerateKeys.
func ParseSigningKey(value string) (*Signer, error) {
	der, err := encoding.DecodeString(strings.TrimSpace(value))
	if err != nil {
		return nil, errors.New("JWT_SIGNING_KEY must contain a base64url PKCS #8 RSA private key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	key, ok := parsed.(*rsa.PrivateKey)
	if err != nil || !ok || key.N.BitLen() < keyBits {
		return nil, errors.New("JWT_SIGNING_KEY must contain a base64url PKCS #8 RSA private key of at least 2048 bits")
	}
	return NewSigner(key)
}

func NewSigner(key *rsa.PrivateKey) (*Signer, error) {
	kid, err := keyID(&key.PublicKey)
	if err != nil {
		return nil, err
	}
	return &Signer{key: key, kid: kid}, nil
}

// PublicKey returns the key that verifies this signer's tokens.
func (s *Signer) PublicKey() *rsa.PublicKey { return &s.key.PublicKey }

// Sign completes the registered claims and returns the signed token with its
// claims.
func (s *Signer) Sign(claims Claims) (string, Claims, error) {
	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	now = now.Truncate(time.Second)
	claims.Issuer = Issuer
	claims.Audience = jwt.ClaimStrings{Audience}
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.NotBefore = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(AccessTTL))
	claims.ID = uuid.NewString()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.kid
	signed, err := token.SignedString(s.key)
	if err != nil {
		return "", Claims{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, claims, nil
}

// Verifier checks access tokens against a set of RSA public keys. More than
// one key lets the signing key rotate without invalidating issued tokens.
type Verifier struct {
	keys map[string]*rsa.PublicKey
	// Now replaces the clock in tests.
	Now func() time.Time
}

func NewVerifier(keys ...*rsa.PublicKey) (*Verifier, error) {
	v := &Verifier{keys: make(map[string]*rsa.PublicKey, len(keys))}
	for _, key := range keys {
		kid, err := keyID(key)
		if err != nil {
			return nil, err
		}
		v.keys[kid] = key
	}
	if len(v.keys) == 0 {
		return nil, errors.New("no JWT verification keys")
	}
	return v, nil
}

// ParseVerificationKeys reads comma-separated base64url PKIX RSA public keys,
// as printed by GenerateKeys.
func ParseVerificationKeys(value string) (*Verifier, error) {
	var keys []*rsa.PublicKey
	for part := range strings.SplitSeq(value, ",") {
		der, err := encoding.DecodeString(strings.TrimSpace(part))
		if err != nil {
			return nil, errors.New("JWT_PUBLIC_KEYS must contain base64url PKIX RSA public keys")
		}
		parsed, err := x509.ParsePKIXPublicKey(der)
		key, ok := parsed.(*rsa.PublicKey)
		if err != nil || !ok || key.N.BitLen() < keyBits {
			return nil, errors.New("JWT_PUBLIC_KEYS must contain base64url PKIX RSA public keys of at least 2048 bits")
		}
		keys = append(keys, key)
	}
	return NewVerifier(keys...)
}

// Verify checks the signature, issuer, audience, and lifetime of an access
// token and returns its claims.
func (v *Verifier) Verify(token string) (Claims, error) {
	if token == "" || len(token) > maxTokenLength {
		return Claims{}, ErrInvalidToken
	}
	options := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	}
	if v.Now != nil {
		options = append(options, jwt.WithTimeFunc(v.Now))
	}
	var claims Claims
	_, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		key, ok := v.keys[kid]
		if !ok {
			return nil, ErrInvalidToken
		}
		return key, nil
	}, options...)
	if err != nil || claims.UserID() == 0 || claims.ID == "" || claims.IssuedAt == nil ||
		claims.ExpiresAt.Sub(claims.IssuedAt.Time) > AccessTTL {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

// BearerToken returns the token of an "Authorization: Bearer" header value.
func BearerToken(header string) string {
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// GenerateKeys creates an RSA key pair and returns the private key for
// JWT_SIGNING_KEY and the public key for JWT_PUBLIC_KEYS.
func GenerateKeys() (signing, public string, err error) {
	key, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		return "", "", err
	}
	private, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", "", err
	}
	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return "", "", err
	}
	return encoding.EncodeToString(private), encoding.EncodeToString(pub), nil
}

// keyID names a public key by a digest of its encoding.
func keyID(key *rsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return "", fmt.Errorf("encode JWT public key: %w", err)
	}
	sum := sha256.Sum256(der)
	return encoding.EncodeToString(sum[:12]), nil
}

// Keys returns the verifier's public keys.
func (v *Verifier) Keys() []*rsa.PublicKey {
	keys := make([]*rsa.PublicKey, 0, len(v.keys))
	for _, key := range v.keys {
		keys = append(keys, key)
	}
	return keys
}

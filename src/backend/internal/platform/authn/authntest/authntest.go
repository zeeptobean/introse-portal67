// Package authntest issues access tokens for tests.
package authntest

import (
	"strconv"
	"testing"

	"github.com/golang-jwt/jwt/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
)

// Keys returns a new signer and a verifier of its tokens.
func Keys(t testing.TB) (*authn.Signer, *authn.Verifier) {
	t.Helper()
	signing, _, err := authn.GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	signer, err := authn.ParseSigningKey(signing)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := authn.NewVerifier(signer.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	return signer, verifier
}

// Bearer returns an Authorization header value for the user.
func Bearer(t testing.TB, signer *authn.Signer, userID int64, role string) string {
	t.Helper()
	token, _, err := signer.Sign(authn.Claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(userID, 10)},
		Role:             role,
	})
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + token
}

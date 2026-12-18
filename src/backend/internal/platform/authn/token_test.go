package authn

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestSigner(t *testing.T) *Signer {
	t.Helper()
	signing, _, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ParseSigningKey(signing)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func TestAccessTokenRoundTrip(t *testing.T) {
	signing, public, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ParseSigningKey(signing)
	if err != nil {
		t.Fatal(err)
	}
	verifier, err := ParseVerificationKeys(public)
	if err != nil {
		t.Fatal(err)
	}
	token, issued, err := signer.Sign(Claims{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "42"},
		Role:             "STUDENT", StudentID: "24120001", ProgramTrack: "STANDARD", Cohort: 2024, Version: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := issued.ExpiresAt.Sub(issued.IssuedAt.Time); got != 15*time.Minute {
		t.Fatalf("lifetime = %v, want 15m", got)
	}
	claims, err := verifier.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID() != 42 || claims.Role != "STUDENT" || claims.StudentID != "24120001" ||
		claims.ProgramTrack != "STANDARD" || claims.Cohort != 2024 || claims.Version != 3 || claims.ID != issued.ID {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestVerifyRejects(t *testing.T) {
	signer := newTestSigner(t)
	verifier, err := NewVerifier(signer.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	valid := Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: "7"}, Role: "LECTURER", StaffID: "GV0001"}
	sign := func(c Claims) string {
		token, _, err := signer.Sign(c)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	token := sign(valid)

	expired := *verifier
	expired.Now = func() time.Time { return time.Now().Add(AccessTTL + time.Second) }
	if _, err := expired.Verify(token); err == nil {
		t.Error("token accepted after 15 minutes")
	}

	other := newTestSigner(t)
	forged, _, err := other.Sign(valid)
	if err != nil {
		t.Fatal(err)
	}
	// The same key ID with another key's signature must also fail.
	parts := strings.Split(forged, ".")
	ownParts := strings.Split(token, ".")
	swapped := ownParts[0] + "." + parts[1] + "." + parts[2]

	hs := jwt.NewWithClaims(jwt.SigningMethodHS256, valid)
	hs.Header["kid"] = signer.kid
	hsToken, _ := hs.SignedString([]byte("secret"))

	none := jwt.NewWithClaims(jwt.SigningMethodNone, valid)
	none.Header["kid"] = signer.kid
	noneToken, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)

	wrongAudience := valid
	wrongAudience.Issuer, wrongAudience.Audience = Issuer, jwt.ClaimStrings{"elsewhere"}
	wrongAudience.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Minute))
	wrongAudience.IssuedAt = jwt.NewNumericDate(time.Now())
	wrongAudience.ID = "x"
	aud := jwt.NewWithClaims(jwt.SigningMethodRS256, wrongAudience)
	aud.Header["kid"] = signer.kid
	audToken, _ := aud.SignedString(signer.key)

	for name, bad := range map[string]string{
		"empty":          "",
		"garbage":        "a.b.c",
		"other key":      forged,
		"swapped header": swapped,
		"HS256":          hsToken,
		"none":           noneToken,
		"wrong audience": audToken,
		"no subject":     sign(Claims{Role: "LECTURER"}),
		"too long":       token + strings.Repeat("A", maxTokenLength),
	} {
		if _, err := verifier.Verify(bad); err == nil {
			t.Errorf("%s: token accepted", name)
		}
	}
}

func TestParseKeysRejectsBadInput(t *testing.T) {
	if _, err := ParseSigningKey("not a key"); err == nil {
		t.Error("ParseSigningKey accepted garbage")
	}
	if _, err := ParseVerificationKeys(""); err == nil {
		t.Error("ParseVerificationKeys accepted an empty list")
	}
}

func TestBearerToken(t *testing.T) {
	for header, want := range map[string]string{
		"Bearer abc": "abc", "bearer abc": "abc", "Basic abc": "", "abc": "", "": "",
	} {
		if got := BearerToken(header); got != want {
			t.Errorf("BearerToken(%q) = %q, want %q", header, got, want)
		}
	}
}

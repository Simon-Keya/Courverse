package security

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordHashAndVerify(t *testing.T) {
	p := ArgonParams{Memory: 19456, Iterations: 2, Parallelism: 1, SaltBytes: 16, KeyBytes: 32}
	hash, e := HashPassword("a-strong-password-2026", p)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("unexpected hash format: %s", hash)
	}
	if !VerifyPassword(hash, "a-strong-password-2026") {
		t.Fatal("valid password rejected")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("invalid password accepted")
	}
}
func TestAccessTokenRoundTripAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	secret := []byte("this-is-a-test-secret-with-more-than-32-bytes")
	token, e := SignAccessToken(secret, "user-id", "session-id", 15*time.Minute, now)
	if e != nil {
		t.Fatal(e)
	}
	claims, e := VerifyAccessToken(secret, token, now.Add(time.Minute))
	if e != nil {
		t.Fatal(e)
	}
	if claims.Subject != "user-id" || claims.SessionID != "session-id" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, e = VerifyAccessToken(secret, token, now.Add(16*time.Minute)); e == nil {
		t.Fatal("expired token accepted")
	}
}
func TestTokenHashIsStable(t *testing.T) {
	if HashToken("abc") == HashToken("def") {
		t.Fatal("different tokens have same hash")
	}
}

func TestOutboxSecretEncryption(t *testing.T) {
	secret := "dedicated-test-encryption-secret-32-bytes"
	encrypted, err := EncryptOutboxSecret(secret, "single-use-token")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "single-use-token" {
		t.Fatal("outbox token was not encrypted")
	}
	plain, err := DecryptOutboxSecret(secret, encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "single-use-token" {
		t.Fatalf("unexpected plaintext: %s", plain)
	}
	if _, err = DecryptOutboxSecret("different-secret-which-is-long-enough", encrypted); err == nil {
		t.Fatal("wrong key decrypted payload")
	}
}

func TestLegacyBcryptVerificationAndUpgradeFlag(t *testing.T) {
	legacy, err := bcrypt.GenerateFromPassword([]byte("old-pass"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	hash := string(legacy)
	// Simulate the common bcrypt 2b prefix emitted by Node bcrypt implementations.
	hash = "$2b$" + hash[4:]
	if !VerifyPassword(hash, "old-pass") {
		t.Fatal("valid legacy bcrypt password rejected")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("invalid legacy bcrypt password accepted")
	}
	if !NeedsPasswordRehash(hash) {
		t.Fatal("legacy bcrypt hash should be upgraded after successful login")
	}
	upgraded, err := HashPasswordForLegacyUpgrade("old-pass", ArgonParams{Memory: 19456, Iterations: 2, Parallelism: 1, SaltBytes: 16, KeyBytes: 32})
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(upgraded, "old-pass") || NeedsPasswordRehash(upgraded) {
		t.Fatal("legacy password was not upgraded to Argon2id")
	}
}

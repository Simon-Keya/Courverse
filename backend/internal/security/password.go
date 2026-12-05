package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

type ArgonParams struct {
	Memory              uint32
	Iterations          uint32
	Parallelism         uint8
	SaltBytes, KeyBytes uint32
}

func HashPassword(password string, p ArgonParams) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", fmt.Errorf("password must be between 12 and 1024 bytes")
	}
	return hashArgon2id(password, p)
}

// HashPasswordForLegacyUpgrade allows a verified legacy password shorter than the
// current registration minimum to be upgraded without forcing an immediate reset.
func HashPasswordForLegacyUpgrade(password string, p ArgonParams) (string, error) {
	if len(password) == 0 || len(password) > 1024 {
		return "", fmt.Errorf("invalid legacy password length")
	}
	return hashArgon2id(password, p)
}

func hashArgon2id(password string, p ArgonParams) (string, error) {
	if p.Memory < 19456 || p.Memory > 1048576 || p.Iterations < 2 || p.Iterations > 10 || p.Parallelism < 1 || p.Parallelism > 16 || p.SaltBytes < 16 || p.SaltBytes > 64 || p.KeyBytes < 16 || p.KeyBytes > 64 {
		return "", fmt.Errorf("invalid Argon2id parameters")
	}
	salt := make([]byte, p.SaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, p.Iterations, p.Memory, p.Parallelism, p.KeyBytes)
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", p.Memory, p.Iterations, p.Parallelism, enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}
func VerifyPassword(encoded, password string) bool {
	if IsLegacyBcryptHash(encoded) {
		// x/crypto/bcrypt expects the original 2a prefix. NestJS bcrypt deployments
		// commonly persist 2b hashes; the hash payload is compatible with 2a.
		normalized := "$2a$" + encoded[4:]
		return bcrypt.CompareHashAndPassword([]byte(normalized), []byte(password)) == nil
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory, iters uint32
	var parallel uint8
	for _, kv := range strings.Split(parts[3], ",") {
		pair := strings.SplitN(kv, "=", 2)
		if len(pair) != 2 {
			return false
		}
		n, e := strconv.ParseUint(pair[1], 10, 32)
		if e != nil {
			return false
		}
		switch pair[0] {
		case "m":
			memory = uint32(n)
		case "t":
			iters = uint32(n)
		case "p":
			parallel = uint8(n)
		}
	}
	salt, e := base64.RawStdEncoding.DecodeString(parts[4])
	if e != nil {
		return false
	}
	expected, e := base64.RawStdEncoding.DecodeString(parts[5])
	if e != nil {
		return false
	}
	if memory < 19456 || memory > 1048576 || iters < 2 || iters > 10 || parallel < 1 || parallel > 16 || len(salt) < 16 || len(salt) > 64 || len(expected) < 16 || len(expected) > 64 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iters, memory, parallel, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// IsLegacyBcryptHash identifies bcrypt hashes produced by the old NestJS backend.
func IsLegacyBcryptHash(encoded string) bool {
	return strings.HasPrefix(encoded, "$2a$") || strings.HasPrefix(encoded, "$2b$") || strings.HasPrefix(encoded, "$2y$")
}

// NeedsPasswordRehash is true for legacy bcrypt hashes and for future non-Argon2id formats.
func NeedsPasswordRehash(encoded string) bool {
	return !strings.HasPrefix(encoded, "$argon2id$")
}

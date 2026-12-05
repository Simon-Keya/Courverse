package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Claims struct {
	Subject   string `json:"sub"`
	SessionID string `json:"sid"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	Issuer    string `json:"iss"`
}

func NewOpaqueToken(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
func SignAccessToken(secret []byte, subject, sessionID string, ttl time.Duration, now time.Time) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := Claims{Subject: subject, SessionID: sessionID, IssuedAt: now.Unix(), ExpiresAt: now.Add(ttl).Unix(), Issuer: "courverse-api"}
	payloadBytes, e := json.Marshal(claims)
	if e != nil {
		return "", e
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	body := header + "." + payload
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(body))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return body + "." + sig, nil
}
func VerifyAccessToken(secret []byte, token string, now time.Time) (Claims, error) {
	var c Claims
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return c, errors.New("invalid token")
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := mac.Sum(nil)
	got, e := base64.RawURLEncoding.DecodeString(parts[2])
	if e != nil || !hmac.Equal(expected, got) {
		return c, errors.New("invalid token signature")
	}
	headerBytes, headerErr := base64.RawURLEncoding.DecodeString(parts[0])
	if headerErr != nil || string(headerBytes) != `{"alg":"HS256","typ":"JWT"}` {
		return c, errors.New("unsupported token header")
	}
	payload, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil {
		return c, errors.New("invalid token payload")
	}
	if e = json.Unmarshal(payload, &c); e != nil {
		return c, e
	}
	if c.Subject == "" || c.SessionID == "" || c.Issuer != "courverse-api" || c.IssuedAt > now.Add(time.Minute).Unix() || c.ExpiresAt <= now.Unix() {
		return c, errors.New("expired or invalid token")
	}
	return c, nil
}

// EncryptOutboxSecret protects single-use email tokens stored in the transactional outbox.
// The encryption key is derived from a dedicated deployment secret using SHA-256.
func EncryptOutboxSecret(secret, plaintext string) (string, error) {
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), []byte("courverse-outbox-v1"))
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

// DecryptOutboxSecret is used only by the trusted outbox worker immediately before delivery.
func DecryptOutboxSecret(secret, ciphertext string) (string, error) {
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	sealed, err := base64.RawURLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	if len(sealed) < gcm.NonceSize() {
		return "", errors.New("invalid encrypted outbox payload")
	}
	nonce, body := sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, body, []byte("courverse-outbox-v1"))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// NewUUID returns a cryptographically random RFC 4122 version-4 UUID.
func NewUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

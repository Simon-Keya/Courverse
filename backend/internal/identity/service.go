package identity

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/security"
)

var ErrEmailNotVerified = errors.New("email not verified")

type Service struct {
	Repo   *Repository
	Config config.Config
	Now    func() time.Time
}
type RegisterInput struct{ Email, Username, Password, FirstName, LastName string }
type SessionResult struct {
	User                                 User
	AccessToken, RefreshToken, SessionID string
	AccessExpiresAt, RefreshExpiresAt    time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}
func (s *Service) Register(ctx context.Context, in RegisterInput) (string, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Username = strings.TrimSpace(in.Username)
	if len(in.Email) < 5 || !strings.Contains(in.Email, "@") || len(in.Email) > 254 {
		return "", errors.New("a valid email address is required")
	}
	if len(in.Username) < 3 || len(in.Username) > 40 {
		return "", errors.New("username must be between 3 and 40 characters")
	}
	if len(in.Password) < 12 || len(in.Password) > 1024 {
		return "", errors.New("password must be between 12 and 1024 bytes")
	}
	hash, e := security.HashPassword(in.Password, s.argon())
	if e != nil {
		return "", e
	}
	raw, e := security.NewOpaqueToken(32)
	if e != nil {
		return "", e
	}
	now := s.now()
	encrypted, e := security.EncryptOutboxSecret(s.Config.OutboxEncryptionSecret, raw)
	if e != nil {
		return "", e
	}
	id, e := s.Repo.CreateUser(ctx, in.Email, in.Username, hash, in.FirstName, in.LastName, security.HashToken(raw), encrypted, now.Add(24*time.Hour))
	return id, e
}
func (s *Service) Login(ctx context.Context, email, password, ua, ip string) (SessionResult, error) {
	u, hash, e := s.Repo.FindByEmail(ctx, email)
	if e != nil {
		return SessionResult{}, e
	}
	if !security.VerifyPassword(hash, password) {
		return SessionResult{}, ErrNotFound
	}
	if u.EmailVerifiedAt == nil {
		return SessionResult{}, ErrEmailNotVerified
	}
	if security.NeedsPasswordRehash(hash) {
		upgraded, hashErr := security.HashPasswordForLegacyUpgrade(password, s.argon())
		if hashErr != nil {
			return SessionResult{}, hashErr
		}
		if hashErr = s.Repo.UpdatePasswordHash(ctx, u.ID, upgraded); hashErr != nil {
			return SessionResult{}, hashErr
		}
	}
	return s.newSession(ctx, u, ua, ip)
}
func (s *Service) Refresh(ctx context.Context, raw, ua, ip string) (SessionResult, error) {
	if raw == "" {
		return SessionResult{}, ErrNotFound
	}
	newRaw, e := security.NewOpaqueToken(32)
	if e != nil {
		return SessionResult{}, e
	}
	now := s.now()
	u, newID, e := s.Repo.RotateSession(ctx, security.HashToken(raw), security.HashToken(newRaw), now.Add(s.Config.RefreshTokenTTL), ua, ip)
	if e != nil {
		return SessionResult{}, e
	}
	access, e := security.SignAccessToken([]byte(s.Config.AccessTokenSecret), u.ID, newID, s.Config.AccessTokenTTL, now)
	if e != nil {
		return SessionResult{}, e
	}
	return SessionResult{User: u, AccessToken: access, RefreshToken: newRaw, SessionID: newID, AccessExpiresAt: now.Add(s.Config.AccessTokenTTL), RefreshExpiresAt: now.Add(s.Config.RefreshTokenTTL)}, nil
}
func (s *Service) Logout(ctx context.Context, raw string) error {
	if raw == "" {
		return nil
	}
	return s.Repo.RevokeSession(ctx, security.HashToken(raw))
}
func (s *Service) VerifyEmail(ctx context.Context, raw string) error {
	if raw == "" {
		return ErrNotFound
	}
	return s.Repo.VerifyEmail(ctx, security.HashToken(raw), s.now())
}
func (s *Service) Me(ctx context.Context, id string) (User, error) { return s.Repo.FindUser(ctx, id) }
func (s *Service) newSession(ctx context.Context, u User, ua, ip string) (SessionResult, error) {
	raw, e := security.NewOpaqueToken(32)
	if e != nil {
		return SessionResult{}, e
	}
	family, e := security.NewUUID()
	if e != nil {
		return SessionResult{}, e
	}
	now := s.now()
	sessionID, e := s.Repo.CreateSession(ctx, u.ID, security.HashToken(raw), family, ua, cleanIP(ip), now.Add(s.Config.RefreshTokenTTL))
	if e != nil {
		return SessionResult{}, e
	}
	access, e := security.SignAccessToken([]byte(s.Config.AccessTokenSecret), u.ID, sessionID, s.Config.AccessTokenTTL, now)
	if e != nil {
		return SessionResult{}, e
	}
	return SessionResult{User: u, AccessToken: access, RefreshToken: raw, SessionID: sessionID, AccessExpiresAt: now.Add(s.Config.AccessTokenTTL), RefreshExpiresAt: now.Add(s.Config.RefreshTokenTTL)}, nil
}
func (s *Service) argon() security.ArgonParams {
	return security.ArgonParams{Memory: s.Config.ArgonMemory, Iterations: s.Config.ArgonIterations, Parallelism: s.Config.ArgonParallelism, SaltBytes: s.Config.ArgonSaltBytes, KeyBytes: s.Config.ArgonKeyBytes}
}
func cleanIP(v string) string {
	ip := net.ParseIP(v)
	if ip == nil {
		return ""
	}
	return ip.String()
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	raw, err := security.NewOpaqueToken(32)
	if err != nil {
		return err
	}
	encrypted, err := security.EncryptOutboxSecret(s.Config.OutboxEncryptionSecret, raw)
	if err != nil {
		return err
	}
	return s.Repo.RequestPasswordReset(ctx, strings.ToLower(strings.TrimSpace(email)), security.HashToken(raw), encrypted, s.now().Add(30*time.Minute))
}

func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	hash, err := security.HashPassword(password, s.argon())
	if err != nil {
		return err
	}
	return s.Repo.ResetPassword(ctx, security.HashToken(token), hash, s.now())
}

func (s *Service) LogoutAll(ctx context.Context, userID string) error {
	return s.Repo.RevokeAllSessions(ctx, userID)
}

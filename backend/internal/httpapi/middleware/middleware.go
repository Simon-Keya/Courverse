package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/httpapi"
	"github.com/courverse/courverse-api/internal/identity"
	"github.com/courverse/courverse-api/internal/security"
	"github.com/gin-gonic/gin"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 12)
		_, _ = rand.Read(b)
		id := hex.EncodeToString(b)
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}
func CORS(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowed := false
		for _, v := range cfg.AllowedOrigins {
			if v == origin {
				allowed = true
				break
			}
		}
		if origin != "" && allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token, X-Request-ID")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			if origin != "" && !allowed {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
func CSRF(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		m := c.Request.Method
		if m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions {
			c.Next()
			return
		}
		if _, err := c.Request.Cookie("cv_refresh"); err == nil || hasCookie(c, "cv_access") {
			origin := c.GetHeader("Origin")
			if origin == "" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "CSRF_ORIGIN_REQUIRED", "message": "Origin header is required"}})
				return
			}
			ok := false
			for _, v := range cfg.AllowedOrigins {
				if v == origin {
					ok = true
					break
				}
			}
			if !ok {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "CSRF_ORIGIN_INVALID", "message": "Request origin is not trusted"}})
				return
			}
		}
		c.Next()
	}
}
func hasCookie(c *gin.Context, name string) bool { _, e := c.Request.Cookie(name); return e == nil }
func Authenticate(cfg config.Config, repo *identity.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if ck, e := c.Request.Cookie("cv_access"); e == nil {
			token = ck.Value
		}
		if token == "" {
			auth := c.GetHeader("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				token = strings.TrimPrefix(auth, "Bearer ")
			}
		}
		claims, e := security.VerifyAccessToken([]byte(cfg.AccessTokenSecret), token, time.Now())
		if e != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "UNAUTHENTICATED", "message": "Authentication required"}})
			return
		}
		active, sessionErr := repo.SessionActive(c.Request.Context(), claims.SessionID, claims.Subject)
		if sessionErr != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "AUTH_UNAVAILABLE", "message": "Authentication service temporarily unavailable"}})
			return
		}
		if !active {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "SESSION_INVALID", "message": "Session is no longer active"}})
			return
		}
		c.Set(string(httpapiUserKey()), httpapi.Principal{UserID: claims.Subject, SessionID: claims.SessionID})
		c.Next()
	}
}
func httpapiUserKey() string { return "courverse.user" }

// RequirePermission performs a server-side RBAC check. UI role checks are never sufficient.
func RequirePermission(repo *identity.Repository, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := httpapi.PrincipalFrom(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "UNAUTHENTICATED", "message": "Authentication required"}})
			return
		}
		allowed, err := repo.HasPermission(c.Request.Context(), principal.UserID, permission)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": gin.H{"code": "AUTHZ_UNAVAILABLE", "message": "Authorisation service temporarily unavailable"}})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "FORBIDDEN", "message": "You do not have permission to perform this action"}})
			return
		}
		c.Next()
	}
}

// MaxBodySize bounds JSON request bodies before handlers decode them.
func MaxBodySize(bytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, bytes)
		c.Next()
	}
}

// RateLimit applies a process-local fixed-window limit keyed by the request IP.
// It is a defence-in-depth fallback; multi-instance deployments must also use
// a shared limiter at the gateway or a distributed store.
func RateLimit(max int, window time.Duration) gin.HandlerFunc {
	if max < 1 {
		max = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	type bucket struct {
		started time.Time
		count   int
	}
	var mu sync.Mutex
	buckets := make(map[string]bucket)
	var requests uint64

	return func(c *gin.Context) {
		now := time.Now()
		key := c.ClientIP()
		mu.Lock()
		b, exists := buckets[key]
		if !exists && len(buckets) >= 20000 {
			// Bound memory under high-cardinality client traffic. Evict the
			// oldest window only when the map reaches its hard ceiling.
			var oldestIP string
			var oldest time.Time
			for ip, candidate := range buckets {
				if oldest.IsZero() || candidate.started.Before(oldest) {
					oldestIP, oldest = ip, candidate.started
				}
			}
			delete(buckets, oldestIP)
		}
		if b.started.IsZero() || now.Sub(b.started) >= window {
			b = bucket{started: now}
		}
		b.count++
		buckets[key] = b
		requests++
		if requests%256 == 0 {
			for ip, candidate := range buckets {
				if now.Sub(candidate.started) >= window {
					delete(buckets, ip)
				}
			}
		}
		allowed := b.count <= max
		remaining := time.Until(b.started.Add(window))
		mu.Unlock()

		if !allowed {
			seconds := int(remaining.Seconds())
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"code": "RATE_LIMITED", "message": "Too many requests. Please try again shortly."}})
			return
		}
		c.Next()
	}
}

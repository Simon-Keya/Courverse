package middleware

import (
	"github.com/courverse/courverse-api/internal/config"
	"github.com/gin-gonic/gin"
)

// SecurityHeaders adds conservative response headers for the JSON API. The
// API does not serve HTML, so a restrictive CSP is appropriate here.
func SecurityHeaders(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Cross-Origin-Resource-Policy", "same-site")
		c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if cfg.Env == "production" && cfg.CookieSecure {
			c.Header("Strict-Transport-Security", "max-age=31536000")
		}
		c.Next()
	}
}

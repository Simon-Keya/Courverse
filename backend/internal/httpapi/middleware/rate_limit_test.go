package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimitRejectsRequestsAfterLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	hits := 0
	r.POST("/auth/login", RateLimit(2, time.Minute), func(c *gin.Context) {
		hits++
		c.Status(http.StatusNoContent)
	})

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if i < 2 && res.Code != http.StatusNoContent {
			t.Fatalf("request %d: expected 204, got %d", i+1, res.Code)
		}
		if i == 2 {
			if res.Code != http.StatusTooManyRequests {
				t.Fatalf("third request: expected 429, got %d", res.Code)
			}
			if res.Header().Get("Retry-After") == "" {
				t.Fatal("rate-limited response must include Retry-After")
			}
		}
	}
	if hits != 2 {
		t.Fatalf("expected handler to run twice, got %d", hits)
	}
}

func TestRateLimitSeparatesClientAddresses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth/login", RateLimit(1, time.Minute), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	for _, addr := range []string{"192.0.2.10:12345", "192.0.2.11:12345"} {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.RemoteAddr = addr
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != http.StatusNoContent {
			t.Fatalf("independent client %s unexpectedly limited: %d", addr, res.Code)
		}
	}
}

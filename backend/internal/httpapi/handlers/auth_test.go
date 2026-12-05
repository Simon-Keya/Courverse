package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/courverse/courverse-api/internal/identity"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLogoutReportsSessionRevocationFailureAndClearsCookies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pool, err := pgxpool.New(t.Context(), "postgres://invalid:invalid@127.0.0.1:1/courverse?connect_timeout=1")
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()

	h := &AuthHandler{
		Service: &identity.Service{Repo: identity.NewRepository(pool)},
		Config:  config.Config{APIPrefix: "/api/v1", CookieSameSite: "strict", CookieSecure: true},
	}
	r := gin.New()
	r.POST("/logout", h.Logout)
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "cv_refresh", Value: "opaque-refresh-token"})
	res := httptest.NewRecorder()
	r.ServeHTTP(res, req)

	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected revocation failure to be visible, got %d: %s", res.Code, res.Body.String())
	}
	cookies := res.Header().Values("Set-Cookie")
	if len(cookies) != 2 {
		t.Fatalf("expected both auth cookies to be cleared, got %v", cookies)
	}
	joined := strings.Join(cookies, "\n")
	if !strings.Contains(joined, "cv_access=") || !strings.Contains(joined, "cv_refresh=") || !strings.Contains(joined, "SameSite=Strict") {
		t.Fatalf("cookie clearing must preserve names and configured SameSite policy: %s", joined)
	}
}

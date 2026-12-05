package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/courverse/courverse-api/internal/config"
	"github.com/gin-gonic/gin"
)

func TestSecurityHeadersAlwaysSet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders(config.Config{Env: "development"}))
	r.GET("/health", func(c *gin.Context) { c.Status(204) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	for name, want := range map[string]string{
		"X-Content-Type-Options":       "nosniff",
		"X-Frame-Options":              "DENY",
		"Referrer-Policy":              "no-referrer",
		"Permissions-Policy":           "camera=(), microphone=(), geolocation=()",
		"Cross-Origin-Resource-Policy": "same-site",
		"Content-Security-Policy":      "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'",
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := w.Header().Get("Strict-Transport-Security"); got != "" {
		t.Fatalf("development must not set HSTS, got %q", got)
	}
}

func TestSecurityHeadersHSTSOnlyForSecureProduction(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name string
		cfg  config.Config
		want bool
	}{
		{"production-secure", config.Config{Env: "production", CookieSecure: true}, true},
		{"production-insecure", config.Config{Env: "production", CookieSecure: false}, false},
		{"development-secure", config.Config{Env: "development", CookieSecure: true}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(SecurityHeaders(tc.cfg))
			r.GET("/", func(c *gin.Context) { c.Status(204) })
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			got := w.Header().Get("Strict-Transport-Security") != ""
			if got != tc.want {
				t.Fatalf("HSTS enabled = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCORSAllowsOnlyConfiguredOriginsAndRejectsForeignPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{AllowedOrigins: []string{"https://learn.example.test"}}
	r := gin.New()
	r.Use(CORS(cfg))
	r.OPTIONS("/api", func(c *gin.Context) { c.Status(200) })

	allowed := httptest.NewRecorder()
	allowedReq := httptest.NewRequest("OPTIONS", "/api", nil)
	allowedReq.Header.Set("Origin", "https://learn.example.test")
	r.ServeHTTP(allowed, allowedReq)
	if allowed.Code != 204 || allowed.Header().Get("Access-Control-Allow-Origin") != "https://learn.example.test" || allowed.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("configured preflight was not accepted correctly: status=%d headers=%v", allowed.Code, allowed.Header())
	}

	foreign := httptest.NewRecorder()
	foreignReq := httptest.NewRequest("OPTIONS", "/api", nil)
	foreignReq.Header.Set("Origin", "https://attacker.example")
	r.ServeHTTP(foreign, foreignReq)
	if foreign.Code != 403 || foreign.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("foreign preflight should be rejected without CORS permission: status=%d headers=%v", foreign.Code, foreign.Header())
	}
}

func TestCSRFRequiresTrustedOriginForCookieAuthenticatedMutations(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{AllowedOrigins: []string{"https://learn.example.test"}}
	r := gin.New()
	r.Use(CSRF(cfg))
	r.POST("/mutation", func(c *gin.Context) { c.Status(204) })

	cases := []struct {
		name       string
		origin     string
		wantStatus int
	}{
		{name: "missing origin", wantStatus: 403},
		{name: "untrusted origin", origin: "https://attacker.example", wantStatus: 403},
		{name: "trusted origin", origin: "https://learn.example.test", wantStatus: 204},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/mutation", nil)
			req.AddCookie(&http.Cookie{Name: "cv_access", Value: "opaque-session"})
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.wantStatus {
				t.Fatalf("status=%d, want %d; body=%s", res.Code, tc.wantStatus, res.Body.String())
			}
		})
	}
}

func TestCSRFDoesNotBlockSafeMethodsOrBearerOnlyMutations(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRF(config.Config{}))
	r.GET("/read", func(c *gin.Context) { c.Status(204) })
	r.POST("/bearer", func(c *gin.Context) { c.Status(204) })

	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/read", nil),
	} {
		res := httptest.NewRecorder()
		r.ServeHTTP(res, req)
		if res.Code != 204 {
			t.Fatalf("safe request unexpectedly blocked: %d", res.Code)
		}
	}
	bearer := httptest.NewRequest(http.MethodPost, "/bearer", nil)
	bearer.Header.Set("Authorization", "Bearer test-token")
	res := httptest.NewRecorder()
	r.ServeHTTP(res, bearer)
	if res.Code != 204 {
		t.Fatalf("bearer-only mutation should not be subject to cookie CSRF check: %d", res.Code)
	}
}

package config

import "testing"

func TestProductionRejectsInsecureCookieAndWildcardCORS(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	cfg, e := Load()
	if e == nil {
		e = cfg.ValidateAPI()
	}
	if e == nil {
		t.Fatal("expected production configuration to be rejected")
	}
}
func TestValidDevelopmentConfig(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	cfg, e := Load()
	if e != nil {
		t.Fatal(e)
	}
	if e = cfg.ValidateAPI(); e != nil {
		t.Fatal(e)
	}
}

func TestProductionWorkerRequiresTLSAndHTTPSBaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("SMTP_HOST", "smtp.example.test")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_FROM", "no-reply@example.test")
	t.Setenv("APP_BASE_URL", "https://learn.example.test")
	t.Setenv("SMTP_REQUIRE_TLS", "false")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateWorker(); err == nil {
		t.Fatal("production worker must require STARTTLS")
	}
	t.Setenv("SMTP_REQUIRE_TLS", "true")
	t.Setenv("DATABASE_URL", "postgres://x:x@db.example.test/courverse?sslmode=require")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateWorker(); err != nil {
		t.Fatalf("valid production worker configuration should pass: %v", err)
	}
}

func TestAPIRejectsWildcardAndOriginWithPath(t *testing.T) {
	base := func() {
		t.Setenv("APP_ENV", "development")
		t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
		t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
		t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	}
	base()
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("wildcard CORS origin must be rejected")
	}

	base()
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://learn.example.test/app")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("CORS origin containing a path must be rejected")
	}
}

func TestSameSiteNoneRequiresSecureCookieOutsideProductionToo(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("COOKIE_SAME_SITE", "none")
	t.Setenv("COOKIE_SECURE", "false")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("SameSite=None must require Secure cookies")
	}
}

func TestProductionRequiresTLSForDatabase(t *testing.T) {
	setProduction := func(databaseURL string) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("DATABASE_URL", databaseURL)
		t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
		t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
		t.Setenv("COOKIE_SECURE", "true")
		t.Setenv("CORS_ALLOWED_ORIGINS", "https://learn.example.test")
	}
	setProduction("postgres://u:p@db.example.test/courverse?sslmode=disable")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("production database without TLS must be rejected")
	}
	setProduction("postgres://u:p@db.example.test/courverse?sslmode=require")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err != nil {
		t.Fatalf("TLS-enabled production database URL should pass: %v", err)
	}
}

func TestAssetStorageRequiresCompleteConfiguration(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("STORAGE_ENDPOINT", "localhost:9000")
	t.Setenv("STORAGE_PUBLIC_ENDPOINT", "localhost:9000")
	t.Setenv("STORAGE_BUCKET", "courverse-assets")
	t.Setenv("STORAGE_ACCESS_KEY", "minioadmin")
	t.Setenv("STORAGE_SECRET_KEY", "local-secret-that-is-long-enough")
	t.Setenv("CLAMAV_ADDRESS", "localhost:3310")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err != nil {
		t.Fatalf("complete development storage config should pass: %v", err)
	}
	t.Setenv("CLAMAV_ADDRESS", "")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("storage must be disabled unless malware scanning is configured")
	}
}

func TestProductionAssetStorageRequiresTLS(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://x:x@db.example.test/courverse?sslmode=require")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://learn.example.test")
	t.Setenv("STORAGE_ENDPOINT", "minio.internal:9000")
	t.Setenv("STORAGE_PUBLIC_ENDPOINT", "assets.example.test")
	t.Setenv("STORAGE_BUCKET", "courverse-assets")
	t.Setenv("STORAGE_ACCESS_KEY", "access")
	t.Setenv("STORAGE_SECRET_KEY", "secret")
	t.Setenv("CLAMAV_ADDRESS", "clamav.internal:3310")
	t.Setenv("STORAGE_USE_SSL", "false")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("production object storage must use TLS")
	}
	t.Setenv("STORAGE_USE_SSL", "true")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err != nil {
		t.Fatalf("TLS-enabled production storage should pass: %v", err)
	}
}

func TestProductionRejectsNonHTTPSAllowedOrigin(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://u:p@db.example.test/courverse?sslmode=require")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://learn.example.test")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("production API must reject non-HTTPS browser origins")
	}
}

func TestAPIRejectsWildcardSubdomainOrigin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://*.example.test")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("wildcard subdomain origins must be rejected")
	}
}

func TestTrustedProxyCIDRsMustBeValid(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://x:x@localhost/db")
	t.Setenv("ACCESS_TOKEN_SECRET", "01234567890123456789012345678901")
	t.Setenv("OUTBOX_ENCRYPTION_KEY", "another-random-secret-of-at-least-32")
	t.Setenv("TRUSTED_PROXY_CIDRS", "not-a-cidr")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err == nil {
		t.Fatal("invalid trusted proxy CIDR must be rejected")
	}
	t.Setenv("TRUSTED_PROXY_CIDRS", "10.0.0.0/8,192.0.2.0/24")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if err = cfg.ValidateAPI(); err != nil {
		t.Fatalf("valid trusted proxy CIDRs should pass: %v", err)
	}
}

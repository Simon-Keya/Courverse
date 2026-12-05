package config

import (
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env, Name, HTTPAddr, APIPrefix, DatabaseURL                                                                              string
	AllowedOrigins, TrustedProxyCIDRs                                                                                        []string
	CookieDomain, CookieSameSite                                                                                             string
	CookieSecure                                                                                                             bool
	AccessTokenSecret, OutboxEncryptionSecret                                                                                string
	AccessTokenTTL, RefreshTokenTTL                                                                                          time.Duration
	ArgonMemory                                                                                                              uint32
	ArgonIterations                                                                                                          uint32
	ArgonParallelism                                                                                                         uint8
	ArgonSaltBytes, ArgonKeyBytes                                                                                            uint32
	LogLevel                                                                                                                 string
	SMTPHost, SMTPUsername, SMTPPassword, SMTPFrom, AppBaseURL                                                               string
	StorageEndpoint, StoragePublicEndpoint, StorageBucket, StorageAccessKey, StorageSecretKey, StorageRegion, ClamAVAddress  string
	StorageUseSSL                                                                                                            bool
	SMTPPort                                                                                                                 int
	SMTPRequireTLS                                                                                                           bool
	StripeSecretKey, StripeWebhookSecret, StripeSuccessURL, StripeCancelURL, StripeEnabledCountries, StripeEnabledCurrencies string
	PaystackSecretKey, PaystackWebhookSecret, PaystackRedirectURL                                                            string
	OutboxPollInterval                                                                                                       time.Duration
}

func Load() (Config, error) {
	c := Config{
		Env: strings.ToLower(get("APP_ENV", "development")), Name: get("APP_NAME", "courverse-api"),
		HTTPAddr: get("HTTP_ADDR", ":8080"), APIPrefix: get("API_PREFIX", "/api/v1"),
		DatabaseURL:       strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AllowedOrigins:    split(get("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		TrustedProxyCIDRs: split(get("TRUSTED_PROXY_CIDRS", "")),
		CookieDomain:      strings.TrimSpace(os.Getenv("COOKIE_DOMAIN")), CookieSameSite: strings.ToLower(get("COOKIE_SAME_SITE", "lax")),
		CookieSecure:      boolean("COOKIE_SECURE", false),
		AccessTokenSecret: os.Getenv("ACCESS_TOKEN_SECRET"), OutboxEncryptionSecret: os.Getenv("OUTBOX_ENCRYPTION_KEY"),
		AccessTokenTTL: duration("ACCESS_TOKEN_TTL", 15*time.Minute), RefreshTokenTTL: duration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		ArgonMemory: uint32(integer("ARGON2_MEMORY_KIB", 65536)), ArgonIterations: uint32(integer("ARGON2_ITERATIONS", 3)),
		ArgonParallelism: uint8(integer("ARGON2_PARALLELISM", 2)), ArgonSaltBytes: uint32(integer("ARGON2_SALT_BYTES", 16)), ArgonKeyBytes: uint32(integer("ARGON2_KEY_BYTES", 32)),
		LogLevel: strings.ToLower(get("LOG_LEVEL", "info")),
		SMTPHost: strings.TrimSpace(os.Getenv("SMTP_HOST")), SMTPUsername: os.Getenv("SMTP_USERNAME"), SMTPPassword: os.Getenv("SMTP_PASSWORD"), SMTPFrom: strings.TrimSpace(os.Getenv("SMTP_FROM")), AppBaseURL: strings.TrimSpace(os.Getenv("APP_BASE_URL")),
		StorageEndpoint: strings.TrimSpace(os.Getenv("STORAGE_ENDPOINT")), StoragePublicEndpoint: strings.TrimSpace(os.Getenv("STORAGE_PUBLIC_ENDPOINT")), StorageBucket: strings.TrimSpace(os.Getenv("STORAGE_BUCKET")), StorageAccessKey: os.Getenv("STORAGE_ACCESS_KEY"), StorageSecretKey: os.Getenv("STORAGE_SECRET_KEY"), StorageRegion: get("STORAGE_REGION", "us-east-1"), StorageUseSSL: boolean("STORAGE_USE_SSL", false), ClamAVAddress: strings.TrimSpace(os.Getenv("CLAMAV_ADDRESS")),
		SMTPPort: integer("SMTP_PORT", 587), SMTPRequireTLS: boolean("SMTP_REQUIRE_TLS", true), OutboxPollInterval: duration("OUTBOX_POLL_INTERVAL", 3*time.Second),
		StripeSecretKey: strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY")), StripeWebhookSecret: strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET")),
		StripeSuccessURL:        get("STRIPE_SUCCESS_URL", "http://localhost:3000/certificates?paid=1"),
		StripeCancelURL:         get("STRIPE_CANCEL_URL", "http://localhost:3000/certificates?cancelled=1"),
		StripeEnabledCountries:  strings.ToUpper(strings.TrimSpace(get("STRIPE_ENABLED_COUNTRIES", ""))),
		StripeEnabledCurrencies: strings.ToUpper(strings.TrimSpace(get("STRIPE_ENABLED_CURRENCIES", ""))),
		PaystackSecretKey:       strings.TrimSpace(os.Getenv("PAYSTACK_SECRET_KEY")),
		PaystackWebhookSecret:   strings.TrimSpace(os.Getenv("PAYSTACK_WEBHOOK_SECRET")),
		PaystackRedirectURL:     strings.TrimSpace(os.Getenv("PAYSTACK_REDIRECT_URL")),
	}
	if c.Env != "development" && c.Env != "test" && c.Env != "production" {
		return c, errors.New("APP_ENV must be development, test or production")
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if len(c.OutboxEncryptionSecret) < 32 {
		return c, errors.New("OUTBOX_ENCRYPTION_KEY must contain at least 32 characters")
	}
	if c.ArgonMemory < 19456 || c.ArgonMemory > 1048576 || c.ArgonIterations < 2 || c.ArgonIterations > 10 || c.ArgonParallelism < 1 || c.ArgonParallelism > 16 || c.ArgonSaltBytes < 16 || c.ArgonSaltBytes > 64 || c.ArgonKeyBytes < 16 || c.ArgonKeyBytes > 64 {
		return c, fmt.Errorf("unsafe Argon2id parameters")
	}
	if c.OutboxPollInterval <= 0 {
		return c, errors.New("OUTBOX_POLL_INTERVAL must be positive")
	}
	return c, nil
}
func get(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}
func split(v string) []string {
	var out []string
	for _, x := range strings.Split(v, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}
func boolean(k string, d bool) bool {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d
	}
	b, e := strconv.ParseBool(v)
	if e != nil {
		return d
	}
	return b
}
func integer(k string, d int) int {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d
	}
	n, e := strconv.Atoi(v)
	if e != nil {
		return d
	}
	return n
}
func duration(k string, d time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d
	}
	x, e := time.ParseDuration(v)
	if e != nil {
		return d
	}
	return x
}

// ValidateWorker validates the configuration required by the asynchronous
// transactional-outbox SMTP worker. It intentionally does not require the API
// access-token secret because the worker never issues or verifies JWTs.
func (c Config) ValidateWorker() error {
	if c.Env != "development" && c.Env != "test" && c.Env != "production" {
		return errors.New("APP_ENV must be development, test or production")
	}
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if len(c.OutboxEncryptionSecret) < 32 {
		return errors.New("OUTBOX_ENCRYPTION_KEY must contain at least 32 characters")
	}
	if strings.TrimSpace(c.SMTPHost) == "" || c.SMTPPort < 1 || c.SMTPPort > 65535 {
		return errors.New("SMTP_HOST and a valid SMTP_PORT are required")
	}
	if _, err := mail.ParseAddress(c.SMTPFrom); err != nil {
		return errors.New("SMTP_FROM must be a valid email address")
	}
	if (c.SMTPUsername == "") != (c.SMTPPassword == "") {
		return errors.New("SMTP_USERNAME and SMTP_PASSWORD must be supplied together")
	}
	if c.SMTPPort == 465 && !c.SMTPRequireTLS {
		return errors.New("SMTP_REQUIRE_TLS must be true when using implicit TLS on port 465")
	}
	if c.Env == "production" && !c.SMTPRequireTLS {
		return errors.New("SMTP_REQUIRE_TLS must be true in production")
	}
	baseURL, err := url.Parse(c.AppBaseURL)
	if err != nil || baseURL.Host == "" || (baseURL.Scheme != "http" && baseURL.Scheme != "https") || baseURL.User != nil {
		return errors.New("APP_BASE_URL must be an absolute HTTP(S) URL")
	}
	if c.Env == "production" && baseURL.Scheme != "https" {
		return errors.New("APP_BASE_URL must use HTTPS in production")
	}
	if c.OutboxPollInterval <= 0 {
		return errors.New("OUTBOX_POLL_INTERVAL must be positive")
	}
	if c.Env == "production" {
		databaseURL, parseErr := url.Parse(c.DatabaseURL)
		if parseErr != nil || (databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql") {
			return errors.New("DATABASE_URL must be a valid PostgreSQL URL")
		}
		sslMode := strings.ToLower(databaseURL.Query().Get("sslmode"))
		if sslMode != "require" && sslMode != "verify-ca" && sslMode != "verify-full" {
			return errors.New("production DATABASE_URL must require TLS using sslmode=require, verify-ca or verify-full")
		}
	}
	return nil
}

func (c Config) ValidateAPI() error {
	if len(c.AccessTokenSecret) < 32 {
		return errors.New("ACCESS_TOKEN_SECRET must contain at least 32 characters")
	}
	if c.OutboxEncryptionSecret == c.AccessTokenSecret {
		return errors.New("OUTBOX_ENCRYPTION_KEY must be different from ACCESS_TOKEN_SECRET")
	}
	if c.CookieSameSite != "lax" && c.CookieSameSite != "strict" && c.CookieSameSite != "none" {
		return errors.New("COOKIE_SAME_SITE must be lax, strict or none")
	}
	if c.CookieSameSite == "none" && !c.CookieSecure {
		return errors.New("COOKIE_SECURE must be true when COOKIE_SAME_SITE=none")
	}
	if len(c.AllowedOrigins) == 0 {
		return errors.New("CORS_ALLOWED_ORIGINS must contain at least one exact origin")
	}
	for _, origin := range c.AllowedOrigins {
		parsed, err := url.Parse(origin)
		if origin == "*" || err != nil || parsed.Host == "" || strings.Contains(parsed.Host, "*") || parsed.User != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return errors.New("CORS_ALLOWED_ORIGINS must contain exact HTTP(S) origins without paths, credentials, query strings or wildcards")
		}
		if c.Env == "production" && parsed.Scheme != "https" {
			return errors.New("production CORS_ALLOWED_ORIGINS must use HTTPS")
		}
	}
	if c.Env == "production" && !c.CookieSecure {
		return errors.New("COOKIE_SECURE must be true in production")
	}
	for _, cidr := range c.TrustedProxyCIDRs {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return fmt.Errorf("TRUSTED_PROXY_CIDRS contains an invalid CIDR: %q", cidr)
		}
	}
	if c.Env == "production" {
		databaseURL, err := url.Parse(c.DatabaseURL)
		if err != nil || databaseURL.Scheme != "postgres" && databaseURL.Scheme != "postgresql" {
			return errors.New("DATABASE_URL must be a valid PostgreSQL URL")
		}
		sslMode := strings.ToLower(databaseURL.Query().Get("sslmode"))
		if sslMode != "require" && sslMode != "verify-ca" && sslMode != "verify-full" {
			return errors.New("production DATABASE_URL must require TLS using sslmode=require, verify-ca or verify-full")
		}
	}
	storageValues := []string{c.StorageEndpoint, c.StoragePublicEndpoint, c.StorageBucket, c.StorageAccessKey, c.StorageSecretKey, c.ClamAVAddress}
	storageConfigured := false
	for _, value := range storageValues {
		if value != "" {
			storageConfigured = true
		}
	}
	if storageConfigured {
		if c.StorageEndpoint == "" || c.StorageBucket == "" || c.StorageAccessKey == "" || c.StorageSecretKey == "" || c.ClamAVAddress == "" {
			return errors.New("STORAGE_ENDPOINT, STORAGE_BUCKET, STORAGE_ACCESS_KEY, STORAGE_SECRET_KEY and CLAMAV_ADDRESS are all required when course asset storage is enabled")
		}
		if !validStorageEndpoint(c.StorageEndpoint) || (c.StoragePublicEndpoint != "" && !validStorageEndpoint(c.StoragePublicEndpoint)) {
			return errors.New("STORAGE_ENDPOINT and STORAGE_PUBLIC_ENDPOINT must be host values without scheme or path")
		}
		if len(c.StorageBucket) < 3 || len(c.StorageBucket) > 63 || strings.ContainsAny(c.StorageBucket, " /\\") {
			return errors.New("STORAGE_BUCKET must be a valid S3 bucket name")
		}
		if c.Env == "production" && !c.StorageUseSSL {
			return errors.New("STORAGE_USE_SSL must be true when asset storage is enabled in production")
		}
	}
	for _, code := range split(c.StripeEnabledCountries) {
		if len(code) != 2 || code[0] < 'A' || code[0] > 'Z' || code[1] < 'A' || code[1] > 'Z' {
			return errors.New("STRIPE_ENABLED_COUNTRIES must be a comma-separated list of uppercase ISO alpha-2 country codes")
		}
	}
	for _, currency := range split(c.StripeEnabledCurrencies) {
		if len(currency) != 3 || currency[0] < 'A' || currency[0] > 'Z' || currency[1] < 'A' || currency[1] > 'Z' || currency[2] < 'A' || currency[2] > 'Z' {
			return errors.New("STRIPE_ENABLED_CURRENCIES must be a comma-separated list of uppercase ISO 4217 currency codes")
		}
	}
	paystackConfigured := c.PaystackSecretKey != "" || c.PaystackWebhookSecret != "" || c.PaystackRedirectURL != ""
	if paystackConfigured {
		if c.PaystackSecretKey == "" || c.PaystackWebhookSecret == "" || c.PaystackRedirectURL == "" {
			return errors.New("PAYSTACK_SECRET_KEY, PAYSTACK_WEBHOOK_SECRET and PAYSTACK_REDIRECT_URL are required together")
		}
		callback, err := url.Parse(c.PaystackRedirectURL)
		if err != nil || callback.Host == "" || (callback.Scheme != "https" && callback.Scheme != "http") {
			return errors.New("PAYSTACK_REDIRECT_URL must be an absolute HTTP(S) URL")
		}
		if c.Env == "production" && callback.Scheme != "https" {
			return errors.New("PAYSTACK_REDIRECT_URL must use HTTPS in production")
		}
	}

	if c.Env == "production" && !c.SMTPRequireTLS {
		return errors.New("SMTP_REQUIRE_TLS must be true in production")
	}
	return nil
}

func validStorageEndpoint(endpoint string) bool {
	return endpoint != "" && !strings.Contains(endpoint, "/") && !strings.Contains(endpoint, "@") && !strings.Contains(endpoint, " ")
}

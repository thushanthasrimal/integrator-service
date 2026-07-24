package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds application configuration from environment variables.
type Config struct {
	Port     string
	Env      string
	LogLevel string

	DatabaseURL string

	FirebaseProjectID string
	AuthDisabled      bool

	PayHereMerchantID     string
	PayHereMerchantSecret string
	PayHereSandbox        bool
	BackendURL            string
	FrontendURL           string

	VerificationFeeLKR string
	ListingFeeLKR      string

	S3Bucket           string
	S3Region           string
	S3PresignExpirySec int
}

// Load reads .env (if present) and environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	authDisabled, _ := strconv.ParseBool(getEnv("AUTH_DISABLED", "false"))
	payHereSandbox, _ := strconv.ParseBool(getEnv("PAYHERE_SANDBOX", "true"))

	cfg := &Config{
		Port:                  getEnv("PORT", "8080"),
		Env:                   getEnv("ENV", "development"),
		LogLevel:              getEnv("LOG_LEVEL", "info"),
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		FirebaseProjectID:     getEnv("FIREBASE_PROJECT_ID", "gearhound-a73a1"),
		AuthDisabled:          authDisabled,
		PayHereMerchantID:     os.Getenv("PAYHERE_MERCHANT_ID"),
		PayHereMerchantSecret: os.Getenv("PAYHERE_MERCHANT_SECRET"),
		PayHereSandbox:        payHereSandbox,
		BackendURL:            getEnv("BACKEND_URL", "http://localhost:8080"),
		FrontendURL:           getEnv("FRONTEND_URL", "gearhound://"),
		VerificationFeeLKR:    getEnv("VERIFICATION_FEE_LKR", "5000.00"),
		ListingFeeLKR:         getEnv("LISTING_FEE_LKR", "1000.00"),
		S3Bucket:              os.Getenv("S3_BUCKET"),
		S3Region:              getEnv("S3_REGION", "ap-southeast-1"),
		S3PresignExpirySec:    parseIntEnv("S3_PRESIGN_EXPIRY_SEC", 900),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.Port == "" {
		return fmt.Errorf("PORT is required")
	}
	return nil
}

// IsAuthConfigured returns true when Firebase JWT validation can run.
func (c *Config) IsAuthConfigured() bool {
	return c.FirebaseProjectID != ""
}

// FirebaseIssuer returns the JWT issuer for Firebase ID tokens.
func (c *Config) FirebaseIssuer() string {
	return fmt.Sprintf("https://securetoken.google.com/%s", c.FirebaseProjectID)
}

// FirebaseJWKSURL returns the JWKS endpoint for Firebase ID token verification.
func (c *Config) FirebaseJWKSURL() string {
	return "https://www.googleapis.com/service_accounts/v1/jwk/securetoken@system.gserviceaccount.com"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseIntEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

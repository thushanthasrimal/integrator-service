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

	CognitoRegion     string
	CognitoUserPoolID string
	CognitoAppClientID string
	AuthDisabled      bool

	PayHereMerchantID     string
	PayHereMerchantSecret string
	PayHereSandbox        bool
	BackendURL            string
	FrontendURL           string

	VerificationFeeLKR string
	ListingFeeLKR      string

	S3Bucket          string
	S3Region          string
	S3PresignExpirySec int
}

// Load reads .env (if present) and environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	authDisabled, _ := strconv.ParseBool(getEnv("AUTH_DISABLED", "false"))
	payHereSandbox, _ := strconv.ParseBool(getEnv("PAYHERE_SANDBOX", "true"))

	cfg := &Config{
		Port:               getEnv("PORT", "8080"),
		Env:                getEnv("ENV", "development"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		CognitoRegion:      os.Getenv("COGNITO_REGION"),
		CognitoUserPoolID:  os.Getenv("COGNITO_USER_POOL_ID"),
		CognitoAppClientID: os.Getenv("COGNITO_APP_CLIENT_ID"),
		AuthDisabled:       authDisabled,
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
	if !c.AuthDisabled {
		if c.CognitoRegion == "" || c.CognitoUserPoolID == "" {
			// Allow empty in development with AUTH_DISABLED; warn via IsAuthConfigured
		}
	}
	return nil
}

// IsAuthConfigured returns true when Cognito JWT validation can run.
func (c *Config) IsAuthConfigured() bool {
	return c.CognitoRegion != "" && c.CognitoUserPoolID != ""
}

// CognitoIssuer returns the JWT issuer URL for the user pool.
func (c *Config) CognitoIssuer() string {
	return fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s", c.CognitoRegion, c.CognitoUserPoolID)
}

// CognitoJWKSURL returns the JWKS endpoint for token verification.
func (c *Config) CognitoJWKSURL() string {
	return c.CognitoIssuer() + "/.well-known/jwks.json"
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

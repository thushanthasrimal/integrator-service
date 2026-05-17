package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/noventra/gearhound/services/api/internal/config"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

const (
	localsClaims       = "auth_claims"
	localsAuthProvider = "auth_provider"
)

// AuthMiddleware validates Cognito JWT access tokens.
type AuthMiddleware struct {
	cfg        *config.Config
	jwks       *keyfunc.JWKS
	devBypass  bool
	initOnce   sync.Once
	initErr    error
}

// NewAuthMiddleware creates JWT validation middleware.
func NewAuthMiddleware(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{cfg: cfg, devBypass: cfg.AuthDisabled}
}

func (m *AuthMiddleware) ensureJWKS(ctx context.Context) error {
	if m.devBypass || !m.cfg.IsAuthConfigured() {
		return nil
	}
	m.initOnce.Do(func() {
		options := keyfunc.Options{
			Ctx: ctx,
			RefreshErrorHandler: func(err error) {
				slog.Warn("jwks refresh error", "error", err)
			},
			RefreshInterval:   time.Hour,
			RefreshRateLimit:  time.Minute * 5,
			RefreshTimeout:    time.Second * 10,
			RefreshUnknownKID: true,
		}
		m.jwks, m.initErr = keyfunc.Get(m.cfg.CognitoJWKSURL(), options)
	})
	return m.initErr
}

// Protect requires a valid Bearer token.
func (m *AuthMiddleware) Protect() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if m.devBypass {
			claims := domain.AuthClaims{
				Sub:           "dev-local-user",
				Email:         "dev@gearhound.local",
				EmailVerified: true,
				Name:          "Dev User",
				TokenUse:      "access",
			}
			c.Locals(localsClaims, claims)
			c.Locals(localsAuthProvider, domain.AuthProviderEmail)
			return c.Next()
		}

		if !m.cfg.IsAuthConfigured() {
			return response.Fail(c, apperrors.Internal("authentication is not configured", nil))
		}

		if err := m.ensureJWKS(c.Context()); err != nil {
			return response.Fail(c, apperrors.Internal("failed to load JWKS", err))
		}

		tokenStr, err := bearerToken(c.Get("Authorization"))
		if err != nil {
			return response.Fail(c, apperrors.Unauthorized(err.Error()))
		}

		claims, err := m.parseToken(tokenStr)
		if err != nil {
			return response.Fail(c, apperrors.Unauthorized("invalid token"))
		}

		if claims.TokenUse != "" && claims.TokenUse != "access" {
			return response.Fail(c, apperrors.Unauthorized("access token required"))
		}

		c.Locals(localsClaims, claims)
		c.Locals(localsAuthProvider, inferAuthProvider(claims))
		return c.Next()
	}
}

func (m *AuthMiddleware) parseToken(tokenStr string) (domain.AuthClaims, error) {
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"RS256"}))
	token, err := parser.Parse(tokenStr, m.jwks.Keyfunc)
	if err != nil {
		return domain.AuthClaims{}, err
	}
	if !token.Valid {
		return domain.AuthClaims{}, fmt.Errorf("invalid token")
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return domain.AuthClaims{}, fmt.Errorf("invalid claims")
	}

	issuer, _ := mapClaims["iss"].(string)
	if issuer != m.cfg.CognitoIssuer() {
		return domain.AuthClaims{}, fmt.Errorf("invalid issuer")
	}

	if m.cfg.CognitoAppClientID != "" {
		if clientID, _ := mapClaims["client_id"].(string); clientID != m.cfg.CognitoAppClientID {
			if aud, _ := mapClaims["aud"].(string); aud != m.cfg.CognitoAppClientID {
				return domain.AuthClaims{}, fmt.Errorf("invalid audience")
			}
		}
	}

	sub, _ := mapClaims["sub"].(string)
	if sub == "" {
		return domain.AuthClaims{}, fmt.Errorf("missing sub")
	}

	email, _ := mapClaims["email"].(string)
	name, _ := mapClaims["name"].(string)
	if name == "" {
		if username, _ := mapClaims["cognito:username"].(string); username != "" {
			name = username
		}
	}
	tokenUse, _ := mapClaims["token_use"].(string)
	emailVerified, _ := mapClaims["email_verified"].(bool)

	return domain.AuthClaims{
		Sub:           sub,
		Email:         email,
		EmailVerified: emailVerified,
		Name:          name,
		TokenUse:      tokenUse,
	}, nil
}

// GetClaims reads auth claims from Fiber context.
func GetClaims(c *fiber.Ctx) (domain.AuthClaims, bool) {
	v := c.Locals(localsClaims)
	if v == nil {
		return domain.AuthClaims{}, false
	}
	claims, ok := v.(domain.AuthClaims)
	return claims, ok
}

// GetAuthProvider returns the inferred auth provider for the request.
func GetAuthProvider(c *fiber.Ctx) string {
	if v, ok := c.Locals(localsAuthProvider).(string); ok && v != "" {
		return v
	}
	return domain.AuthProviderEmail
}

func bearerToken(header string) (string, error) {
	if header == "" {
		return "", fmt.Errorf("missing authorization header")
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", fmt.Errorf("invalid authorization header")
	}
	return strings.TrimSpace(parts[1]), nil
}

func inferAuthProvider(_ domain.AuthClaims) string {
	// TODO: read cognito:username / identities claim for Google vs email.
	return domain.AuthProviderEmail
}

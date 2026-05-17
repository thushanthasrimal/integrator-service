package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	AuthProviderEmail  = "email"
	AuthProviderGoogle = "google"

	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User is the application profile linked to Cognito.
type User struct {
	ID            uuid.UUID `json:"id"`
	CognitoSub    string    `json:"-"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         *string   `json:"phone,omitempty"`
	AvatarURL     *string   `json:"avatar_url,omitempty"`
	AuthProvider  string    `json:"auth_provider"`
	EmailVerified bool      `json:"email_verified"`
	Role          string    `json:"role"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// SyncProfileInput is optional data from the client on profile sync.
type SyncProfileInput struct {
	Name      *string `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

// UpdateProfileInput updates the authenticated user profile.
type UpdateProfileInput struct {
	Name      *string `json:"name"`
	Phone     *string `json:"phone"`
	AvatarURL *string `json:"avatar_url"`
}

// AuthClaims holds validated JWT claims placed in request context.
type AuthClaims struct {
	Sub           string
	Email         string
	EmailVerified bool
	Name          string
	TokenUse      string
}

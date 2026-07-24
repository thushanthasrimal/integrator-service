package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// RequireAdmin ensures the authenticated user has admin role.
func RequireAdmin(users *repository.UserRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := GetClaims(c)
		if !ok {
			return response.Fail(c, apperrors.Unauthorized("missing auth context"))
		}
		user, err := users.GetByFirebaseUID(c.Context(), claims.Sub)
		if err != nil {
			return response.Fail(c, apperrors.Unauthorized("user profile not synced"))
		}
		if user.Role != domain.RoleAdmin {
			return response.Fail(c, apperrors.Forbidden("admin access required"))
		}
		c.Locals("current_user", user)
		return c.Next()
	}
}

// GetCurrentUser reads the user placed by RequireAdmin.
func GetCurrentUser(c *fiber.Ctx) (*domain.User, bool) {
	v := c.Locals("current_user")
	if v == nil {
		return nil, false
	}
	u, ok := v.(*domain.User)
	return u, ok
}

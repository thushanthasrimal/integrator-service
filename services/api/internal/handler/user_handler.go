package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// UserHandler handles user HTTP endpoints.
type UserHandler struct {
	users *service.UserService
}

// NewUserHandler creates a UserHandler.
func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// GetMe returns the authenticated user profile.
func (h *UserHandler) GetMe(c *fiber.Ctx) error {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		return response.Fail(c, apperrors.Unauthorized("missing auth context"))
	}
	user, err := h.users.GetMe(c.Context(), claims, middleware.GetAuthProvider(c))
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, user)
}

// UpdateMe updates the authenticated user profile.
func (h *UserHandler) UpdateMe(c *fiber.Ctx) error {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		return response.Fail(c, apperrors.Unauthorized("missing auth context"))
	}
	var in domain.UpdateProfileInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	user, err := h.users.UpdateMe(c.Context(), claims, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, user)
}

// SyncProfile upserts profile from client after login.
func (h *UserHandler) SyncProfile(c *fiber.Ctx) error {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		return response.Fail(c, apperrors.Unauthorized("missing auth context"))
	}
	var input domain.SyncProfileInput
	if err := c.BodyParser(&input); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	user, err := h.users.SyncProfile(c.Context(), claims, middleware.GetAuthProvider(c), input)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, user)
}

// GetByID returns a user by ID.
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid user id"))
	}
	user, err := h.users.GetByID(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, user)
}

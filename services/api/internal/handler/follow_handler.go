package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// FollowHandler handles follow routes.
type FollowHandler struct {
	follows *service.FollowService
}

func NewFollowHandler(follows *service.FollowService) *FollowHandler {
	return &FollowHandler{follows: follows}
}

func (h *FollowHandler) FollowUser(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid user id"))
	}
	if err := h.follows.FollowUser(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"following": true})
}

func (h *FollowHandler) UnfollowUser(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid user id"))
	}
	if err := h.follows.UnfollowUser(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *FollowHandler) FollowVehicle(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	if err := h.follows.FollowVehicle(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"following": true})
}

func (h *FollowHandler) UnfollowVehicle(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	if err := h.follows.UnfollowVehicle(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

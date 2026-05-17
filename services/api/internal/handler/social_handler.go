package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// SocialHandler handles social and notification routes.
type SocialHandler struct {
	social *service.SocialService
}

func NewSocialHandler(social *service.SocialService) *SocialHandler {
	return &SocialHandler{social: social}
}

func (h *SocialHandler) CreateVehicleComment(c *fiber.Ctx) error {
	return h.createComment(c, domain.TargetTypeVehicle, c.Params("id"))
}

func (h *SocialHandler) ListVehicleComments(c *fiber.Ctx) error {
	return h.listComments(c, domain.TargetTypeVehicle, c.Params("id"))
}

func (h *SocialHandler) DeleteComment(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("commentId"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid comment id"))
	}
	if err := h.social.DeleteComment(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *SocialHandler) LikeVehicle(c *fiber.Ctx) error {
	return h.like(c, domain.TargetTypeVehicle, c.Params("id"))
}

func (h *SocialHandler) UnlikeVehicle(c *fiber.Ctx) error {
	return h.unlike(c, domain.TargetTypeVehicle, c.Params("id"))
}

func (h *SocialHandler) CreateGroup(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	var in domain.CreateGroupInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	g, err := h.social.CreateGroup(c.Context(), claims.Sub, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, g)
}

func (h *SocialHandler) GetGroup(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid group id"))
	}
	g, err := h.social.GetGroup(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, g)
}

func (h *SocialHandler) UpdateGroup(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid group id"))
	}
	var in domain.UpdateGroupInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	g, err := h.social.UpdateGroup(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, g)
}

func (h *SocialHandler) DeleteGroup(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid group id"))
	}
	if err := h.social.DeleteGroup(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *SocialHandler) JoinGroup(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid group id"))
	}
	if err := h.social.JoinGroup(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"joined": true})
}

func (h *SocialHandler) ListNotifications(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.social.ListNotifications(c.Context(), claims.Sub, limit)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"notifications": list})
}

func (h *SocialHandler) MarkNotificationRead(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid notification id"))
	}
	if err := h.social.MarkNotificationRead(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"read": true})
}

func (h *SocialHandler) RegisterDevice(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	var in domain.RegisterDeviceInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	if err := h.social.RegisterDevice(c.Context(), claims.Sub, in); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"registered": true})
}

func (h *SocialHandler) createComment(c *fiber.Ctx, targetType, targetIDStr string) error {
	claims, _ := middleware.GetClaims(c)
	targetID, err := uuid.Parse(targetIDStr)
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid target id"))
	}
	var in domain.CreateCommentInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	comment, err := h.social.CreateComment(c.Context(), claims.Sub, targetType, targetID, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, comment)
}

func (h *SocialHandler) listComments(c *fiber.Ctx, targetType, targetIDStr string) error {
	targetID, err := uuid.Parse(targetIDStr)
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid target id"))
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.social.ListComments(c.Context(), targetType, targetID, limit)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"comments": list})
}

func (h *SocialHandler) like(c *fiber.Ctx, targetType, targetIDStr string) error {
	claims, _ := middleware.GetClaims(c)
	targetID, err := uuid.Parse(targetIDStr)
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid target id"))
	}
	if err := h.social.Like(c.Context(), claims.Sub, targetType, targetID); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"liked": true})
}

func (h *SocialHandler) unlike(c *fiber.Ctx, targetType, targetIDStr string) error {
	claims, _ := middleware.GetClaims(c)
	targetID, err := uuid.Parse(targetIDStr)
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid target id"))
	}
	if err := h.social.Unlike(c.Context(), claims.Sub, targetType, targetID); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

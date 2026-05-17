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

// AdminHandler handles admin-only routes.
type AdminHandler struct {
	verification *service.VerificationService
}

func NewAdminHandler(verification *service.VerificationService) *AdminHandler {
	return &AdminHandler{verification: verification}
}

func (h *AdminHandler) ApproveVerification(c *fiber.Ctx) error {
	admin, _ := middleware.GetCurrentUser(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request id"))
	}
	vr, err := h.verification.Approve(c.Context(), admin.ID, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, vr)
}

func (h *AdminHandler) RejectVerification(c *fiber.Ctx) error {
	admin, _ := middleware.GetCurrentUser(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request id"))
	}
	var in domain.RejectVerificationInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	vr, err := h.verification.Reject(c.Context(), admin.ID, id, in.AdminNotes)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, vr)
}

func (h *AdminHandler) CreateInspectionCenter(c *fiber.Ctx) error {
	admin, _ := middleware.GetCurrentUser(c)
	var in domain.CreateInspectionCenterInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	center, err := h.verification.CreateCenter(c.Context(), admin.ID, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, center)
}

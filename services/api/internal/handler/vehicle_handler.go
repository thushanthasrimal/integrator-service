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

// VehicleHandler handles vehicle routes.
type VehicleHandler struct {
	vehicles *service.VehicleService
}

func NewVehicleHandler(vehicles *service.VehicleService) *VehicleHandler {
	return &VehicleHandler{vehicles: vehicles}
}

func (h *VehicleHandler) Create(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	var in domain.CreateVehicleInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	v, err := h.vehicles.Create(c.Context(), claims.Sub, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, v)
}

func (h *VehicleHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	v, err := h.vehicles.GetByID(c.Context(), id, true)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, v)
}

func (h *VehicleHandler) Update(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	var in domain.UpdateVehicleInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	v, err := h.vehicles.Update(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, v)
}

func (h *VehicleHandler) Delete(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	if err := h.vehicles.Delete(c.Context(), claims.Sub, id); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *VehicleHandler) ListMine(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	list, err := h.vehicles.ListMine(c.Context(), claims.Sub)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"vehicles": list})
}

func (h *VehicleHandler) ListByOwner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid user id"))
	}
	list, err := h.vehicles.ListByOwnerPublic(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"vehicles": list})
}

func (h *VehicleHandler) PresignMedia(c *fiber.Ctx) error {
	return h.presign(c, true)
}

func (h *VehicleHandler) ConfirmMedia(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	var in domain.ConfirmUploadInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	m, err := h.vehicles.ConfirmMedia(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, m)
}

func (h *VehicleHandler) PresignDocument(c *fiber.Ctx) error {
	return h.presign(c, false)
}

func (h *VehicleHandler) ConfirmDocument(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	var in domain.ConfirmUploadInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	d, err := h.vehicles.ConfirmDocument(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, d)
}

func (h *VehicleHandler) presign(c *fiber.Ctx, isMedia bool) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	var in domain.PresignUploadInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	var out *domain.PresignUploadResponse
	if isMedia {
		out, err = h.vehicles.PresignMedia(c.Context(), claims.Sub, id, in)
	} else {
		out, err = h.vehicles.PresignDocument(c.Context(), claims.Sub, id, in)
	}
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, out)
}

func (h *VehicleHandler) CreateModification(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	vehicleID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	var in domain.CreateModificationInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	m, err := h.vehicles.CreateModification(c.Context(), claims.Sub, vehicleID, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, m)
}

func (h *VehicleHandler) UpdateModification(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	modID, err := uuid.Parse(c.Params("modId"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid modification id"))
	}
	var in domain.UpdateModificationInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	m, err := h.vehicles.UpdateModification(c.Context(), claims.Sub, modID, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, m)
}

func (h *VehicleHandler) DeleteModification(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	modID, err := uuid.Parse(c.Params("modId"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid modification id"))
	}
	if err := h.vehicles.DeleteModification(c.Context(), claims.Sub, modID); err != nil {
		return response.Fail(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *VehicleHandler) GetVerification(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid vehicle id"))
	}
	info, err := h.vehicles.GetVerificationInfo(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, info)
}

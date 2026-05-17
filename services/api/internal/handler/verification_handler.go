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

// VerificationHandler handles verification routes.
type VerificationHandler struct {
	verification *service.VerificationService
}

func NewVerificationHandler(verification *service.VerificationService) *VerificationHandler {
	return &VerificationHandler{verification: verification}
}

func (h *VerificationHandler) ListNearbyCenters(c *fiber.Ctx) error {
	lat, err1 := strconv.ParseFloat(c.Query("lat"), 64)
	lng, err2 := strconv.ParseFloat(c.Query("lng"), 64)
	if err1 != nil || err2 != nil {
		return response.Fail(c, apperrors.BadRequest("lat and lng are required"))
	}
	radius, _ := strconv.ParseFloat(c.Query("radius"), 64)
	limit, _ := strconv.Atoi(c.Query("limit"))
	centers, err := h.verification.ListNearbyCenters(c.Context(), domain.NearbyCentersQuery{
		Lat: lat, Lng: lng, Radius: radius, Limit: limit,
	})
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"centers": centers})
}

func (h *VerificationHandler) GetCenter(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid center id"))
	}
	center, err := h.verification.GetCenter(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, center)
}

func (h *VerificationHandler) CreateRequest(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	var in domain.CreateVerificationRequestInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	vr, err := h.verification.CreateRequest(c.Context(), claims.Sub, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusCreated, vr)
}

func (h *VerificationHandler) ListRequests(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	list, err := h.verification.ListRequests(c.Context(), claims.Sub)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"requests": list})
}

func (h *VerificationHandler) GetRequest(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request id"))
	}
	vr, err := h.verification.GetRequest(c.Context(), claims.Sub, id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, vr)
}

func (h *VerificationHandler) PresignDocument(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request id"))
	}
	var in domain.PresignUploadInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	out, err := h.verification.PresignDocument(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, out)
}

func (h *VerificationHandler) ConfirmDocument(c *fiber.Ctx) error {
	claims, _ := middleware.GetClaims(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request id"))
	}
	var in domain.ConfirmUploadInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	vr, err := h.verification.ConfirmDocument(c.Context(), claims.Sub, id, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, vr)
}

package payment

import (
	"github.com/gofiber/fiber/v2"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/middleware"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// Handler exposes payment HTTP endpoints.
type Handler struct {
	payments *service.PaymentService
}

// NewHandler creates a payment Handler.
func NewHandler(payments *service.PaymentService) *Handler {
	return &Handler{payments: payments}
}

// CreateVerification starts PayHere checkout for an approved verification request.
func (h *Handler) CreateVerification(c *fiber.Ctx) error {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		return response.Fail(c, apperrors.Unauthorized("missing auth context"))
	}
	var in domain.CreateVerificationPaymentInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	out, err := h.payments.CreateVerificationCheckout(c.Context(), claims.Sub, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, out)
}

// CreateListing starts PayHere checkout for a marketplace listing.
func (h *Handler) CreateListing(c *fiber.Ctx) error {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		return response.Fail(c, apperrors.Unauthorized("missing auth context"))
	}
	var in domain.CreateListingPaymentInput
	if err := c.BodyParser(&in); err != nil {
		return response.Fail(c, apperrors.BadRequest("invalid request body"))
	}
	out, err := h.payments.CreateListingCheckout(c.Context(), claims.Sub, in)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, out)
}

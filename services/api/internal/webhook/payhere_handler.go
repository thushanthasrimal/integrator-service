package webhook

import (
	"github.com/gofiber/fiber/v2"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/service"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// PayHereHandler handles PayHere server-to-server notifications.
type PayHereHandler struct {
	payments *service.PaymentService
}

// NewPayHereHandler creates a PayHere webhook handler.
func NewPayHereHandler(payments *service.PaymentService) *PayHereHandler {
	return &PayHereHandler{payments: payments}
}

// Notify receives PayHere payment webhooks (no JWT — md5sig verified).
func (h *PayHereHandler) Notify(c *fiber.Ctx) error {
	payload := domain.PayHereWebhookPayload{
		MerchantID:      c.FormValue("merchant_id"),
		OrderID:         c.FormValue("order_id"),
		PaymentID:       c.FormValue("payment_id"),
		PayHereAmount:   c.FormValue("payhere_amount"),
		PayHereCurrency: c.FormValue("payhere_currency"),
		StatusCode:      c.FormValue("status_code"),
		MD5Sig:          c.FormValue("md5sig"),
	}
	if err := h.payments.HandleWebhook(c.Context(), payload); err != nil {
		return response.Fail(c, err)
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{"received": true})
}

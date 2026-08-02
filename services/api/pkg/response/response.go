package response

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// ErrorBody is the standard API error envelope.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error metadata for clients.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSON sends a success JSON payload.
func JSON(c *fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(data)
}

// Fail maps AppError (or unknown errors) to the standard error response.
func Fail(c *fiber.Ctx, err error) error {
	if appErr, ok := err.(*apperrors.AppError); ok {
		return c.Status(appErr.Status).JSON(ErrorBody{
			Error: ErrorDetail{
				Code:    appErr.Code,
				Message: appErr.Message,
			},
		})
	}
	slog.Error("unhandled API error", "err", err, "path", c.Path(), "method", c.Method())
	return c.Status(fiber.StatusInternalServerError).JSON(ErrorBody{
		Error: ErrorDetail{
			Code:    "INTERNAL_ERROR",
			Message: "An unexpected error occurred",
		},
	})
}

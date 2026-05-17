package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Logger logs HTTP requests with structured fields.
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()
		if status == 0 {
			status = fiber.StatusInternalServerError
		}
		attrs := []any{
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", c.Locals("request_id"),
		}
		if err != nil {
			attrs = append(attrs, "error", err.Error())
			slog.Error("request", attrs...)
			return err
		}
		slog.Info("request", attrs...)
		return nil
	}
}

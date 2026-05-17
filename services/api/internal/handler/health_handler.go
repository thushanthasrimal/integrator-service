package handler

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/response"
)

// HealthHandler serves health and readiness probes.
type HealthHandler struct {
	db *postgres.DB
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(db *postgres.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// Health returns service status.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	status := "ok"
	dbStatus := "disabled"
	if h.db != nil {
		if err := h.db.Ping(context.Background()); err != nil {
			dbStatus = "down"
			status = "degraded"
		} else {
			dbStatus = "up"
		}
	}
	return response.JSON(c, fiber.StatusOK, fiber.Map{
		"status":   status,
		"database": dbStatus,
		"service":  "gearhound-api",
	})
}

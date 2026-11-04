package handlers

import (
	"errors"

	"euromillones/internal/services"

	"github.com/gofiber/fiber/v2"
)

type SyncHandler struct {
	service *services.SyncService
}

func NewSyncHandler(service *services.SyncService) *SyncHandler {
	return &SyncHandler{service: service}
}

func (h *SyncHandler) Sync(c *fiber.Ctx) error {
	result, err := h.service.Sync()
	if errors.Is(err, services.ErrSyncInProgress) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	}
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(result)
}

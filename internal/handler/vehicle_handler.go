package handler

import (
	"agritech-backend/internal/repository"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type VehicleHandler struct {
	vehicleRepo *repository.VehicleRepository
}

func NewVehicleHandler(db *gorm.DB) *VehicleHandler {
	return &VehicleHandler{
		vehicleRepo: repository.NewVehicleRepository(db),
	}
}

// GetVehicleTypes retrieves all vehicle types (public endpoint)
func (h *VehicleHandler) GetVehicleTypes(c *fiber.Ctx) error {
	vehicles, err := h.vehicleRepo.FindAll()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to fetch vehicle types",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    vehicles,
		"message": "These are the available vehicle types for pooling",
	})
}

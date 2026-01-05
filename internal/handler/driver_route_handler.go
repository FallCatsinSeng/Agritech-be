package handler

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"agritech-backend/internal/usecase"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DriverRouteHandler struct {
	routeRepo      *repository.DriverRouteRepository
	matchingService *usecase.DriverMatchingService
}

func NewDriverRouteHandler(db *gorm.DB) *DriverRouteHandler {
	return &DriverRouteHandler{
		routeRepo:      repository.NewDriverRouteRepository(db),
		matchingService: usecase.NewDriverMatchingService(db),
	}
}

// CreateRoute handles POST /driver/routes
func (h *DriverRouteHandler) CreateRoute(c *fiber.Ctx) error {
	driverID, ok := c.Locals("user_id").(string)
	if !ok || driverID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "Unauthorized",
		})
	}

	var req struct {
		VehicleType      string    `json:"vehicle_type"`
		OriginLat        float64   `json:"origin_lat"`
		OriginLong       float64   `json:"origin_long"`
		OriginAddress    string    `json:"origin_address"`
		DestLat          float64   `json:"dest_lat"`
		DestLong         float64   `json:"dest_long"`
		DestAddress      string    `json:"dest_address"`
		DepartureTime    string    `json:"departure_time"`
		EstimatedArrival string    `json:"estimated_arrival"`
		MinPricePerKg    float64   `json:"min_price_per_kg"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Get vehicle capacity
	var vehicle entity.VehicleType
	if err := c.Locals("db").(*gorm.DB).Where("code = ?", req.VehicleType).First(&vehicle).Error; err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid vehicle type",
		})
	}

	// Parse times
	departureTime, err := time.Parse("2006-01-02 15:04", req.DepartureTime)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid departure time format. Use YYYY-MM-DD HH:MM",
		})
	}

	estimatedArrival, err := time.Parse("2006-01-02 15:04", req.EstimatedArrival)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid arrival time format",
		})
	}

	route := &entity.DriverRoute{
		DriverID:         driverID,
		VehicleType:      req.VehicleType,
		MaxCapacityKg:    vehicle.MaxCapacity,
		CurrentLoadKg:    0,
		OriginLat:        req.OriginLat,
		OriginLong:       req.OriginLong,
		OriginAddress:    req.OriginAddress,
		DestLat:          req.DestLat,
		DestLong:         req.DestLong,
		DestAddress:      req.DestAddress,
		DepartureTime:    departureTime,
		EstimatedArrival: estimatedArrival,
		MinPricePerKg:    req.MinPricePerKg,
		Status:           entity.RouteStatusAvailable,
	}

	if err := h.routeRepo.Create(route); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to create route",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    route,
		"message": "Route registered successfully",
	})
}

// GetMyRoutes handles GET /driver/routes
func (h *DriverRouteHandler) GetMyRoutes(c *fiber.Ctx) error {
	driverID, ok := c.Locals("user_id").(string)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	routes, err := h.routeRepo.FindByDriverID(driverID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Failed to fetch routes"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    routes,
	})
}

// GetRoute handles GET /driver/routes/:id
func (h *DriverRouteHandler) GetRoute(c *fiber.Ctx) error {
	routeID := c.Params("id")
	
	route, err := h.routeRepo.FindByID(routeID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "error": "Route not found"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    route,
	})
}

// GetAvailableRequests handles GET /driver/routes/:id/available-requests
func (h *DriverRouteHandler) GetAvailableRequests(c *fiber.Ctx) error {
	routeID := c.Params("id")
	driverID := c.Locals("user_id").(string)

	// Verify ownership
	route, err := h.routeRepo.FindByID(routeID)
	if err != nil || route.DriverID != driverID {
		return c.Status(403).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	matches, err := h.matchingService.FindMatchingRequestsForRoute(routeID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Failed to find matches"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    matches,
		"meta": fiber.Map{
			"total_matches":    len(matches),
			"available_capacity": route.AvailableKg,
		},
	})
}

// AcceptRequest handles POST /driver/routes/:id/accept-request/:request_id
func (h *DriverRouteHandler) AcceptRequest(c *fiber.Ctx) error {
	routeID := c.Params("id")
	requestID := c.Params("request_id")
	driverID := c.Locals("user_id").(string)

	err := h.matchingService.AcceptRequest(routeID, requestID, driverID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Request accepted successfully",
	})
}

// UpdateRoute handles PUT /driver/routes/:id
func (h *DriverRouteHandler) UpdateRoute(c *fiber.Ctx) error {
	routeID := c.Params("id")
	driverID := c.Locals("user_id").(string)

	route, err := h.routeRepo.FindByID(routeID)
	if err != nil || route.DriverID != driverID {
		return c.Status(403).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	var updates map[string]interface{}
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// Don't allow capacity updates directly
	delete(updates, "current_load_kg")
	delete(updates, "max_capacity_kg")

	if err := h.routeRepo.Update(route); err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Update failed"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    route,
	})
}

// DeleteRoute handles DELETE /driver/routes/:id
func (h *DriverRouteHandler) DeleteRoute(c *fiber.Ctx) error {
	routeID := c.Params("id")
	driverID := c.Locals("user_id").(string)

	route, err := h.routeRepo.FindByID(routeID)
	if err != nil || route.DriverID != driverID {
		return c.Status(403).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	if route.CurrentLoadKg > 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Cannot delete route with active assignments",
		})
	}

	if err := h.routeRepo.Delete(routeID); err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Delete failed"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Route deleted",
	})
}

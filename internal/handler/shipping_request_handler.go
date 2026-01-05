package handler

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"agritech-backend/internal/usecase"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ShippingRequestHandler struct {
	requestRepo     *repository.ShippingRequestRepository
	addressRepo     *repository.AddressRepository
	matchingService *usecase.DriverMatchingService
}

func NewShippingRequestHandler(db *gorm.DB) *ShippingRequestHandler {
	return &ShippingRequestHandler{
		requestRepo:     repository.NewShippingRequestRepository(db),
		addressRepo:     repository.NewAddressRepository(db),
		matchingService: usecase.NewDriverMatchingService(db),
	}
}

// CreateRequest handles POST /shipping-requests
func (h *ShippingRequestHandler) CreateRequest(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	var req struct {
		PickupAddressID      *uint   `json:"pickup_address_id"`
		DestinationAddressID *uint   `json:"destination_address_id"`
		PickupLat            float64 `json:"pickup_lat"`
		PickupLong           float64 `json:"pickup_long"`
		PickupAddress        string  `json:"pickup_address"`
		DestLat              float64 `json:"dest_lat"`
		DestLong             float64 `json:"dest_long"`
		DestAddress          string  `json:"dest_address"`
		WeightKg             float64 `json:"weight_kg"`
		MaxBudget            float64 `json:"max_budget"`
		PickupTimeStart      string  `json:"pickup_time_start"`
		PickupTimeEnd        string  `json:"pickup_time_end"`
		ExpectedDelivery     string  `json:"expected_delivery"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	// If address IDs provided, get coordinates from addresses
	var pickupLat, pickupLong, destLat, destLong float64
	var pickupAddr, destAddr string

	if req.PickupAddressID != nil {
		addr, err := h.addressRepo.FindByID(*req.PickupAddressID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "Pickup address not found"})
		}
		pickupLat, pickupLong = addr.Latitude, addr.Longitude
		pickupAddr = addr.FullAddress
	} else {
		pickupLat, pickupLong = req.PickupLat, req.PickupLong
		pickupAddr = req.PickupAddress
	}

	if req.DestinationAddressID != nil {
		addr, err := h.addressRepo.FindByID(*req.DestinationAddressID)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "Destination address not found"})
		}
		destLat, destLong = addr.Latitude, addr.Longitude
		destAddr = addr.FullAddress
	} else {
		destLat, destLong = req.DestLat, req.DestLong
		destAddr = req.DestAddress
	}

	// Parse times
	pickupStart, _ := time.Parse("2006-01-02 15:04", req.PickupTimeStart)
	pickupEnd, _ := time.Parse("2006-01-02 15:04", req.PickupTimeEnd)
	expectedDelivery, _ := time.Parse("2006-01-02 15:04", req.ExpectedDelivery)

	request := &entity.ShippingRequest{
		UserID:           userID,
		PickupLat:        pickupLat,
		PickupLong:       pickupLong,
		PickupAddress:    pickupAddr,
		DestLat:          destLat,
		DestLong:         destLong,
		DestAddress:      destAddr,
		WeightKg:         req.WeightKg,
		MaxBudget:        req.MaxBudget,
		PickupTimeStart:  pickupStart,
		PickupTimeEnd:    pickupEnd,
		ExpectedDelivery: expectedDelivery,
		FlexibleRoute:    true,
		Status:           entity.RequestStatusOpen,
	}

	if err := h.requestRepo.Create(request); err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Failed to create request"})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    request,
		"message": "Shipping request created successfully",
	})
}

// GetMyRequests handles GET /shipping-requests
func (h *ShippingRequestHandler) GetMyRequests(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)

	requests, err := h.requestRepo.FindByUserID(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Failed to fetch requests"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    requests,
	})
}

// GetRequest handles GET /shipping-requests/:id
func (h *ShippingRequestHandler) GetRequest(c *fiber.Ctx) error {
	requestID := c.Params("id")

	request, err := h.requestRepo.FindByID(requestID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "error": "Request not found"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    request,
	})
}

// GetAvailableRoutes handles GET /shipping-requests/:id/available-routes
func (h *ShippingRequestHandler) GetAvailableRoutes(c *fiber.Ctx) error {
	requestID := c.Params("id")
	userID := c.Locals("user_id").(string)

	// Verify ownership
	request, err := h.requestRepo.FindByID(requestID)
	if err != nil || request.UserID != userID {
		return c.Status(403).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	matches, err := h.matchingService.FindMatchingRoutesForRequest(requestID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Failed to find matches"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    matches,
		"meta": fiber.Map{
			"total_matches": len(matches),
		},
	})
}

// AcceptRoute handles POST /shipping-requests/:id/accept-route/:route_id
func (h *ShippingRequestHandler) AcceptRoute(c *fiber.Ctx) error {
	requestID := c.Params("id")
	routeID := c.Params("route_id")
	userID := c.Locals("user_id").(string)

	err := h.matchingService.AcceptRoute(requestID, routeID, userID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Route accepted successfully",
	})
}

// UpdateRequest handles PUT /shipping-requests/:id
func (h *ShippingRequestHandler) UpdateRequest(c *fiber.Ctx) error {
	requestID := c.Params("id")
	userID := c.Locals("user_id").(string)

	request, err := h.requestRepo.FindByID(requestID)
	if err != nil || request.UserID != userID {
		return c.Status(403).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	if request.Status != entity.RequestStatusOpen {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Cannot update assigned request",
		})
	}

	if err := c.BodyParser(request); err != nil {
		return c.Status(400).JSON(fiber.Map{"success": false, "error": "Invalid request"})
	}

	if err := h.requestRepo.Update(request); err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Update failed"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    request,
	})
}

// DeleteRequest handles DELETE /shipping-requests/:id
func (h *ShippingRequestHandler) DeleteRequest(c *fiber.Ctx) error {
	requestID := c.Params("id")
	userID := c.Locals("user_id").(string)

	request, err := h.requestRepo.FindByID(requestID)
	if err != nil || request.UserID != userID {
		return c.Status(403).JSON(fiber.Map{"success": false, "error": "Unauthorized"})
	}

	if request.Status != entity.RequestStatusOpen {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Cannot delete assigned request",
		})
	}

	if err := h.requestRepo.Delete(requestID); err != nil {
		return c.Status(500).JSON(fiber.Map{"success": false, "error": "Delete failed"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Request deleted",
	})
}

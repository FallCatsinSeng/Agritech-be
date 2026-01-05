package handler

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AddressHandler struct {
	addressRepo *repository.AddressRepository
}

func NewAddressHandler(db *gorm.DB) *AddressHandler {
	return &AddressHandler{
		addressRepo: repository.NewAddressRepository(db),
	}
}

// CreateAddress creates a new address for the authenticated user
func (h *AddressHandler) CreateAddress(c *fiber.Ctx) error {
	var address entity.Address
	if err := c.BodyParser(&address); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Get user_id from JWT token
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	// Auto-set user_id
	address.UserID = userID

	// Validate required fields
	if address.FullAddress == "" || address.Latitude == 0 || address.Longitude == 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Full address, latitude, and longitude are required",
		})
	}

	err := h.addressRepo.Create(&address)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to create address",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"data":    address,
		"message": "Address created successfully",
	})
}

// GetMyAddresses retrieves all addresses for the authenticated user
func (h *AddressHandler) GetMyAddresses(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	addresses, err := h.addressRepo.FindByUserID(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to fetch addresses",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    addresses,
	})
}

// GetAddress retrieves a single address by ID
func (h *AddressHandler) GetAddress(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid address ID",
		})
	}

	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	address, err := h.addressRepo.FindByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Address not found",
		})
	}

	// Authorization: ensure user owns this address
	if address.UserID != userID {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "You don't have permission to access this address",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    address,
	})
}

// UpdateAddress updates an existing address
func (h *AddressHandler) UpdateAddress(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid address ID",
		})
	}

	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	// Get existing address
	address, err := h.addressRepo.FindByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Address not found",
		})
	}

	// Authorization: ensure user owns this address
	if address.UserID != userID {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "You don't have permission to update this address",
		})
	}

	// Parse updates
	if err := c.BodyParser(&address); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Preserve ownership
	address.UserID = userID

	err = h.addressRepo.Update(address)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to update address",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    address,
		"message": "Address updated successfully",
	})
}

// DeleteAddress deletes an address
func (h *AddressHandler) DeleteAddress(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid address ID",
		})
	}

	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	// Get existing address
	address, err := h.addressRepo.FindByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Address not found",
		})
	}

	// Authorization: ensure user owns this address
	if address.UserID != userID {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "You don't have permission to delete this address",
		})
	}

	err = h.addressRepo.Delete(uint(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to delete address",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Address deleted successfully",
	})
}

// SetDefaultAddress sets an address as the default
func (h *AddressHandler) SetDefaultAddress(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid address ID",
		})
	}

	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	// Verify ownership
	address, err := h.addressRepo.FindByID(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Address not found",
		})
	}

	if address.UserID != userID {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "You don't have permission to modify this address",
		})
	}

	err = h.addressRepo.SetDefault(userID, uint(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to set default address",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Default address updated successfully",
	})
}

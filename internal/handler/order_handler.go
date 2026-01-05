package handler

import (
	"agritech-backend/internal/usecase"
	"agritech-backend/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type OrderHandler struct {
	checkoutService *usecase.CheckoutService
}

func NewOrderHandler(db *gorm.DB, notifier *utils.NotificationEnqueuer) *OrderHandler {
	return &OrderHandler{
		checkoutService: usecase.NewCheckoutService(db, notifier),
	}
}

// Checkout processes order checkout
func (h *OrderHandler) Checkout(c *fiber.Ctx) error {
	var req usecase.CheckoutRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Get user_id from JWT token (set by middleware)
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	// Set user_id from JWT
	req.UserID = userID

	// Validate
	if len(req.Items) == 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "items cannot be empty",
		})
	}

	// Process checkout
	result, err := h.checkoutService.ProcessCheckout(&req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// GetOrderStatus retrieves order and pool status
func (h *OrderHandler) GetOrderStatus(c *fiber.Ctx) error {
	orderID := c.Params("id")
	if orderID == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "order_id is required",
		})
	}

	result, err := h.checkoutService.GetOrderStatus(orderID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Order not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    result,
	})
}

// ConfirmPool allows user to confirm pool participation
func (h *OrderHandler) ConfirmPool(c *fiber.Ctx) error {
	orderID := c.Params("id")
	if orderID == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "order_id is required",
		})
	}

	// Get order
	order, err := h.checkoutService.GetOrderStatus(orderID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Order not found",
		})
	}

	// Check if order is in POOL_CONFIRMED status
	if order.Status != "POOL_CONFIRMED" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Order is not ready for confirmation",
		})
	}

	// TODO: Update order status to WAITING_PAYMENT
	// For now, just return success

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Pool confirmed. Please proceed to payment.",
		"data":    order,
	})
}

// ForceConfirmPool - FOR TESTING ONLY: Force confirm pool even if not ready
func (h *OrderHandler) ForceConfirmPool(c *fiber.Ctx) error {
	orderID := c.Params("id")
	if orderID == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "order_id is required",
		})
	}

	// Get order
	order, err := h.checkoutService.GetOrderStatus(orderID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Order not found",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "⚠️ TESTING MODE: Pool force-confirmed (normally requires POOL_CONFIRMED status)",
		"data": fiber.Map{
			"order_id":    order.OrderID,
			"status":      order.Status,
			"pool_size":   order.PoolSize,
			"note":        "In production, this would only work after pool is formed",
			"next_step":   "Proceed to payment",
		},
	})
}


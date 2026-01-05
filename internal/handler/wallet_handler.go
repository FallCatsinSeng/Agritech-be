package handler

import (
	"agritech-backend/internal/usecase"
	"agritech-backend/pkg/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type WalletHandler struct {
	walletService *usecase.WalletService
}

func NewWalletHandler(db *gorm.DB, notifier *utils.NotificationEnqueuer) *WalletHandler {
	return &WalletHandler{
		walletService: usecase.NewWalletService(db, notifier),
	}
}

// GetWalletBalance retrieves user's wallet balance
func (h *WalletHandler) GetWalletBalance(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	balance, err := h.walletService.GetBalance(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to fetch wallet balance",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"balance": balance,
		},
	})
}

// TopUpWallet adds funds to user's wallet
func (h *WalletHandler) TopUpWallet(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Amount must be greater than 0",
		})
	}

	wallet, err := h.walletService.TopUp(userID, req.Amount)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    wallet,
		"message": "Top-up successful",
	})
}

// GetTransactionHistory retrieves user's transaction history
func (h *WalletHandler) GetTransactionHistory(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	page, _ := strconv.Atoi(c.Query("page", "1"))
	offset := (page - 1) * limit

	transactions, err := h.walletService.GetTransactionHistory(userID, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to fetch transaction history",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    transactions,
		"meta": fiber.Map{
			"page":  page,
			"limit": limit,
			"total": len(transactions),
		},
	})
}

// PayOrder processes payment for an order using wallet balance
func (h *WalletHandler) PayOrder(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	orderID := c.Params("id")
	if orderID == "" {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Order ID is required",
		})
	}

	err := h.walletService.DeductForOrder(userID, orderID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	// Get updated balance
	balance, _ := h.walletService.GetBalance(userID)

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Payment successful",
		"data": fiber.Map{
			"order_id":       orderID,
			"remaining_balance": balance,
		},
	})
}

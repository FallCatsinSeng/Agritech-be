package handler

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type CartHandler struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewCartHandler(db *gorm.DB) *CartHandler {
	return &CartHandler{
		cartRepo:    repository.NewCartRepository(db),
		productRepo: repository.NewProductRepository(db),
	}
}

// GetMyCart retrieves user's cart with all items
func (h *CartHandler) GetMyCart(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	cart, err := h.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to fetch cart",
		})
	}

	// Get cart with items
	cartWithItems, err := h.cartRepo.GetCartWithItems(cart.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to fetch cart items",
		})
	}

	// Calculate total
	var totalAmount float64
	var totalItems int
	for _, item := range cartWithItems.Items {
		totalAmount += item.Product.PricePerKg * item.Quantity
		totalItems++
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    cartWithItems,
		"summary": fiber.Map{
			"total_items":  totalItems,
			"total_amount": totalAmount,
		},
	})
}

// AddToCart adds a product to cart
func (h *CartHandler) AddToCart(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	var req struct {
		ProductID uint    `json:"product_id"`
		Quantity  float64 `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Validate
	if req.ProductID == 0 || req.Quantity <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Product ID and quantity are required",
		})
	}

	// Check if product exists
	product, err := h.productRepo.FindByID(req.ProductID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Product not found",
		})
	}

	// Check availability
	if product.AvailableQty < req.Quantity {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Insufficient product quantity",
		})
	}

	// Get or create cart
	cart, err := h.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get cart",
		})
	}

	// Add item
	item := &entity.CartItem{
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}
	err = h.cartRepo.AddItem(cart.ID, item)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to add item to cart",
		})
	}

	// Get updated cart
	updatedCart, _ := h.cartRepo.GetCartWithItems(cart.ID)

	return c.JSON(fiber.Map{
		"success": true,
		"data":    updatedCart,
		"message": "Item added to cart",
	})
}

// UpdateCartItem updates cart item quantity
func (h *CartHandler) UpdateCartItem(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	itemID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid item ID",
		})
	}

	var req struct {
		Quantity float64 `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	if req.Quantity <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Quantity must be greater than 0",
		})
	}

	// Get cart item to verify ownership
	cartItem, err := h.cartRepo.FindCartItemByID(uint(itemID))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Cart item not found",
		})
	}

	// Verify the cart belongs to the user
	cart, err := h.cartRepo.FindOrCreateByUserID(userID)
	if err != nil || cart.ID != cartItem.CartID {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "You don't have permission to modify this cart item",
		})
	}

	// Check product availability
	if cartItem.Product.AvailableQty < req.Quantity {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Insufficient product quantity",
		})
	}

	// Update quantity
	err = h.cartRepo.UpdateItemQuantity(uint(itemID), req.Quantity)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to update cart item",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Cart item updated",
	})
}

// RemoveFromCart removes an item from cart
func (h *CartHandler) RemoveFromCart(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	itemID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid item ID",
		})
	}

	// Get cart item to verify ownership
	cartItem, err := h.cartRepo.FindCartItemByID(uint(itemID))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Cart item not found",
		})
	}

	// Verify the cart belongs to the user
	cart, err := h.cartRepo.FindOrCreateByUserID(userID)
	if err != nil || cart.ID != cartItem.CartID {
		return c.Status(403).JSON(fiber.Map{
			"success": false,
			"error":   "You don't have permission to modify this cart item",
		})
	}

	// Remove item
	err = h.cartRepo.RemoveItem(uint(itemID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to remove cart item",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Item removed from cart",
	})
}

// ClearCart removes all items from cart
func (h *CartHandler) ClearCart(c *fiber.Ctx) error {
	userID, ok := c.Locals("user_id").(string)
	if !ok || userID == "" {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"error":   "User ID not found in token",
		})
	}

	cart, err := h.cartRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to get cart",
		})
	}

	err = h.cartRepo.ClearCart(cart.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to clear cart",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Cart cleared successfully",
	})
}

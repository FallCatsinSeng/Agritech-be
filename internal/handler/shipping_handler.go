package handler

import (
	"agritech-backend/internal/repository"
	"agritech-backend/internal/usecase"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ShippingHandler struct {
	pricingService *usecase.PricingService
	poolMatcher    *usecase.PoolMatcher
	addressRepo    *repository.AddressRepository
	productRepo    *repository.ProductRepository
}

func NewShippingHandler(db *gorm.DB) *ShippingHandler {
	return &ShippingHandler{
		pricingService: usecase.NewPricingService(db),
		poolMatcher:    usecase.NewPoolMatcher(db),
		addressRepo:    repository.NewAddressRepository(db),
		productRepo:    repository.NewProductRepository(db),
	}
}

// EstimateRequest represents the request body for shipping estimation
type EstimateRequest struct {
	OriginLat    float64 `json:"origin_lat"`
	OriginLon    float64 `json:"origin_lon"`
	DestLat      float64 `json:"dest_lat"`
	DestLon      float64 `json:"dest_lon"`
	Weight       float64 `json:"weight"`
	DeliveryDate string  `json:"delivery_date"` // YYYY-MM-DD
}

// EstimateByAddressRequest represents shipping estimate using address IDs
type EstimateByAddressRequest struct {
	OriginAddressID      uint    `json:"origin_address_id"`      // Seller's address
	DestinationAddressID uint    `json:"destination_address_id"` // Buyer's address
	Weight               float64 `json:"weight"`
	DeliveryDate         string  `json:"delivery_date"` // YYYY-MM-DD
}

// EstimateByProductRequest for quick estimate based on product
type EstimateByProductRequest struct {
	ProductID            uint    `json:"product_id"`
	DestinationAddressID uint    `json:"destination_address_id"`
	Quantity             float64 `json:"quantity"` // in kg
	DeliveryDate         string  `json:"delivery_date"`
}

// GetShippingEstimate provides pricing estimate with coordinates
func (h *ShippingHandler) GetShippingEstimate(c *fiber.Ctx) error {
	var req EstimateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Validate inputs
	if req.Weight <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Weight must be greater than 0",
		})
	}

	// Parse delivery date
	deliveryDate, err := time.Parse("2006-01-02", req.DeliveryDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid delivery date format. Use YYYY-MM-DD",
		})
	}

	// Check if delivery date is in the future
	if deliveryDate.Before(time.Now().AddDate(0, 0, 2)) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Delivery date must be at least 2 days from now",
		})
	}

	// Find pool candidates
	candidates, err := h.poolMatcher.FindPoolCandidates(
		req.OriginLat, req.OriginLon,
		req.DestLat, req.DestLon,
		req.Weight,
		15.0, // 15% tolerance
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to find pool candidates",
		})
	}

	// Calculate shipping options
	option, err := h.pricingService.CalculateShippingOptions(
		req.OriginLat, req.OriginLon,
		req.DestLat, req.DestLon,
		req.Weight,
		candidates,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to calculate shipping cost",
		})
	}

	// Calculate cut-off time (24 hours before delivery)
	cutoffTime := deliveryDate.Add(-24 * time.Hour)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"service_type":      option.ServiceType,
			"vehicle_type":      option.VehicleType,
			"price_solo":        option.EstimatedMax,
			"price_pool":        option.EstimatedMin,
			"potential_savings": option.PotentialSavings,
			"distance_km":       option.Distance,
			"pool_size":         option.PoolSize,
			"delivery_date":     deliveryDate.Format("2006-01-02"),
			"pool_cutoff":       cutoffTime.Format("2006-01-02 15:04:05"),
			"message":           getEstimateMessage(option),
		},
	})
}

// GetShippingEstimateByAddress calculates shipping using address IDs
func (h *ShippingHandler) GetShippingEstimateByAddress(c *fiber.Ctx) error {
	var req EstimateByAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Validate
	if req.Weight <= 0 {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Weight must be greater than 0",
		})
	}

	// Get origin address
	originAddr, err := h.addressRepo.FindByID(req.OriginAddressID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Origin address not found",
		})
	}

	// Get destination address
	destAddr, err := h.addressRepo.FindByID(req.DestinationAddressID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Destination address not found",
		})
	}

	// Parse delivery date
	deliveryDate, err := time.Parse("2006-01-02", req.DeliveryDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid delivery date format",
		})
	}

	if deliveryDate.Before(time.Now().AddDate(0, 0, 2)) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Delivery date must be at least 2 days from now",
		})
	}

	// Find pool candidates
	candidates, _ := h.poolMatcher.FindPoolCandidates(
		originAddr.Latitude, originAddr.Longitude,
		destAddr.Latitude, destAddr.Longitude,
		req.Weight,
		15.0,
	)

	// Calculate shipping
	option, err := h.pricingService.CalculateShippingOptions(
		originAddr.Latitude, originAddr.Longitude,
		destAddr.Latitude, destAddr.Longitude,
		req.Weight,
		candidates,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to calculate shipping",
		})
	}

	cutoffTime := deliveryDate.Add(-24 * time.Hour)

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"origin_address":    originAddr.FullAddress,
			"destination_address": destAddr.FullAddress,
			"service_type":      option.ServiceType,
			"vehicle_type":      option.VehicleType,
			"price_solo":        option.EstimatedMax,
			"price_pool":        option.EstimatedMin,
			"potential_savings": option.PotentialSavings,
			"distance_km":       option.Distance,
			"pool_size":         option.PoolSize,
			"delivery_date":     deliveryDate.Format("2006-01-02"),
			"pool_cutoff":       cutoffTime.Format("2006-01-02 15:04:05"),
			"message":           getEstimateMessage(option),
		},
	})
}

// GetShippingEstimateByProduct quick estimate for a specific product
func (h *ShippingHandler) GetShippingEstimateByProduct(c *fiber.Ctx) error {
	var req EstimateByProductRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Invalid request body",
		})
	}

	// Get product
	product, err := h.productRepo.FindByID(req.ProductID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Product not found",
		})
	}

	// Check stock
	if product.AvailableQty < req.Quantity {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"error":   "Insufficient stock",
		})
	}

	// Get destination address
	destAddr, err := h.addressRepo.FindByID(req.DestinationAddressID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"error":   "Destination address not found",
		})
	}

	// Get product origin (assume from OriginAddress or default seller location)
	var originLat, originLon float64
	if product.OriginAddress != nil {
		originLat = product.OriginAddress.Latitude
		originLon = product.OriginAddress.Longitude
	} else {
		// Default to Central Java if no origin
		originLat = -7.5000
		originLon = 110.0000
	}

	// Calculate
	candidates, _ := h.poolMatcher.FindPoolCandidates(
		originLat, originLon,
		destAddr.Latitude, destAddr.Longitude,
		req.Quantity,
		15.0,
	)

	option, err := h.pricingService.CalculateShippingOptions(
		originLat, originLon,
		destAddr.Latitude, destAddr.Longitude,
		req.Quantity,
		candidates,
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"error":   "Failed to calculate shipping",
		})
	}

	// Calculate totals
	itemsTotal := product.PricePerKg * req.Quantity
	grandTotalSolo := itemsTotal + option.EstimatedMax
	grandTotalPool := itemsTotal + option.EstimatedMin

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"product_name":        product.Name,
			"product_price":       product.PricePerKg,
			"quantity_kg":         req.Quantity,
			"items_total":         itemsTotal,
			"shipping_solo":       option.EstimatedMax,
			"shipping_pool":       option.EstimatedMin,
			"grand_total_solo":    grandTotalSolo,
			"grand_total_pool":    grandTotalPool,
			"potential_savings":   option.PotentialSavings,
			"distance_km":         option.Distance,
			"vehicle_type":        option.VehicleType,
			"destination_address": destAddr.FullAddress,
			"message":             getEstimateMessage(option),
		},
	})
}

func getEstimateMessage(option *usecase.ShippingOption) string {
	if option.PoolSize > 1 {
		return "Pool tersedia! Hemat hingga Rp " + formatMoney(option.PotentialSavings)
	}
	return "Belum ada pool. Harga dapat turun jika ada peserta lain."
}

func formatMoney(amount float64) string {
	return fmt.Sprintf("%.0f", amount)
}

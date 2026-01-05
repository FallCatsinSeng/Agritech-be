package usecase

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"agritech-backend/pkg/utils"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type CheckoutService struct {
	db              *gorm.DB
	orderRepo       *repository.OrderRepository
	productRepo     *repository.ProductRepository
	poolGroupRepo   *repository.PoolGroupRepository
	pricingService  *PricingService
	poolMatcher     *PoolMatcher
	poolManager     *PoolManager
}

func NewCheckoutService(db *gorm.DB, notifier *utils.NotificationEnqueuer) *CheckoutService {
	return &CheckoutService{
		db:             db,
		orderRepo:      repository.NewOrderRepository(db),
		productRepo:    repository.NewProductRepository(db),
		poolGroupRepo:  repository.NewPoolGroupRepository(db),
		pricingService: NewPricingService(db),
		poolMatcher:    NewPoolMatcher(db),
		poolManager:    NewPoolManager(db, notifier),
	}
}

// CheckoutRequest represents checkout input
type CheckoutRequest struct {
	UserID            string             `json:"user_id"`
	Items             []CheckoutItem     `json:"items"`
	DeliveryAddressID uint               `json:"delivery_address_id"`
	ExpectedDelivery  string             `json:"expected_delivery"` // YYYY-MM-DD
}

type CheckoutItem struct {
	ProductID uint    `json:"product_id"`
	Quantity  float64 `json:"quantity"`
}

// CheckoutResponse represents checkout result
type CheckoutResponse struct {
	OrderID           string  `json:"order_id"`
	Status            string  `json:"status"`
	ServiceType       string  `json:"service_type"`
	ItemsTotal        float64 `json:"items_total"`
	ShippingCostMin   float64 `json:"shipping_cost_min"`
	ShippingCostMax   float64 `json:"shipping_cost_max"`
	GrandTotal        float64 `json:"grand_total"`
	PoolSize          int     `json:"pool_size"`
	PotentialSavings  float64 `json:"potential_savings"`
	ExpectedDelivery  string  `json:"expected_delivery"`
	PoolCutoff        string  `json:"pool_cutoff"`
	Message           string  `json:"message"`
}

// ProcessCheckout creates order and attempts to find pool
func (cs *CheckoutService) ProcessCheckout(req *CheckoutRequest) (*CheckoutResponse, error) {
	// Parse delivery date
	deliveryDate, err := time.Parse("2006-01-02", req.ExpectedDelivery)
	if err != nil {
		return nil, fmt.Errorf("invalid delivery date format")
	}

	// Validate delivery date (must be at least 2 days from now)
	if deliveryDate.Before(time.Now().AddDate(0, 0, 2)) {
		return nil, fmt.Errorf("delivery date must be at least 2 days from now")
	}

	// Calculate cut-off (24h before delivery)
	cutoffDate := deliveryDate.Add(-24 * time.Hour)

	// Calculate items total and weight
	var itemsTotal float64
	var totalWeight float64
	var orderItems []entity.OrderItem
	var sellerID string
	var pickupLat, pickupLon float64

	for _, item := range req.Items {
		product, err := cs.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %d not found", item.ProductID)
		}

		// Check stock
		if product.AvailableQty < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s", product.Name)
		}

		subtotal := product.PricePerKg * item.Quantity
		itemsTotal += subtotal
		totalWeight += item.Quantity

		// Store seller info (assume single seller for MVP)
		if sellerID == "" {
			sellerID = product.SellerID
			// Get pickup location from product's origin address or seller's default address
			if product.OriginAddress != nil {
				pickupLat = product.OriginAddress.Latitude
				pickupLon = product.OriginAddress.Longitude
			}
		}

		orderItems = append(orderItems, entity.OrderItem{
			ProductID:   product.ID,
			ProductName: product.Name,
			Quantity:    item.Quantity,
			Price:       product.PricePerKg,
			SubTotal:    subtotal,
		})
	}

	// Get delivery address (for destination coordinates)
	// For now, we'll need to pass this in the request or fetch from user's addresses
	// Simplified: assume coordinates are provided
	destLat := -6.9000  // TODO: Get from actual address
	destLon := 110.4000

	// Find pool candidates
	candidates, err := cs.poolMatcher.FindPoolCandidates(
		pickupLat, pickupLon,
		destLat, destLon,
		totalWeight,
		15.0, // 15% tolerance
	)
	if err != nil {
		return nil, err
	}

	// Calculate shipping options
	option, err := cs.pricingService.CalculateShippingOptions(
		pickupLat, pickupLon,
		destLat, destLon,
		totalWeight,
		candidates,
	)
	if err != nil {
		return nil, err
	}

	// Create order
	order := &entity.Order{
		UserID:               req.UserID,
		SellerID:             sellerID,
		PickupLat:            pickupLat,
		PickupLong:           pickupLon,
		DestLat:              destLat,
		DestLong:             destLon,
		Status:               entity.StatusWaitingPool,
		ServiceType:          option.ServiceType,
		TotalWeight:          totalWeight,
		ItemsTotal:           itemsTotal,
		ShippingCost:         option.EstimatedMax, // Initially set to max (solo price)
		EstimatedShippingMin: option.EstimatedMin,
		EstimatedShippingMax: option.EstimatedMax,
		AppFee:               itemsTotal * 0.03, // 3% platform fee
		GrandTotal:           itemsTotal + option.EstimatedMax + (itemsTotal * 0.03),
		ExpectedDeliveryAt:   &deliveryDate,
		PoolCutoffAt:         &cutoffDate,
	}

	// Save address snapshots as JSON
	pickupAddressJSON, _ := json.Marshal(map[string]interface{}{
		"lat": pickupLat,
		"lon": pickupLon,
	})
	destAddressJSON, _ := json.Marshal(map[string]interface{}{
		"lat": destLat,
		"lon": destLon,
	})
	order.PickupAddressJSON = string(pickupAddressJSON)
	order.DestAddressJSON = string(destAddressJSON)

	// Create order in database
	err = cs.orderRepo.Create(order)
	if err != nil {
		return nil, err
	}

	// Create order items
	for i := range orderItems {
		orderItems[i].OrderID = order.ID
		cs.db.Create(&orderItems[i])
	}

	// Try to match with existing pool or create new pool
	if len(candidates) > 0 {
		// Find best pool group
		poolGroup, err := cs.poolMatcher.FindBestPoolGroup(
			pickupLat, pickupLon,
			destLat, destLon,
			totalWeight,
		)

		if err == nil && poolGroup != nil {
			// Add to existing pool
			cs.poolManager.AddOrderToPool(order, poolGroup)
			order.Status = entity.StatusPoolConfirmed
		} else {
			// Create new pool
			cs.poolManager.CreatePoolFromOrder(order)
		}
	}

	// Build response
	message := "Menunggu pool terbentuk. Harga dapat turun jika ada peserta lain."
	if option.PoolSize > 1 {
		message = fmt.Sprintf("Pool tersedia dengan %d peserta! Hemat hingga Rp %.0f", 
			option.PoolSize, option.PotentialSavings)
	}

	return &CheckoutResponse{
		OrderID:          order.ID,
		Status:           order.Status,
		ServiceType:      order.ServiceType,
		ItemsTotal:       order.ItemsTotal,
		ShippingCostMin:  order.EstimatedShippingMin,
		ShippingCostMax:  order.EstimatedShippingMax,
		GrandTotal:       order.GrandTotal,
		PoolSize:         option.PoolSize,
		PotentialSavings: option.PotentialSavings,
		ExpectedDelivery: deliveryDate.Format("2006-01-02"),
		PoolCutoff:       cutoffDate.Format("2006-01-02 15:04:05"),
		Message:          message,
	}, nil
}

// GetOrderStatus retrieves order and pool status
func (cs *CheckoutService) GetOrderStatus(orderID string) (*CheckoutResponse, error) {
	order, err := cs.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, err
	}

	poolSize := 1
	if order.PoolGroupID != nil {
		poolGroup, _ := cs.poolGroupRepo.FindByID(*order.PoolGroupID)
		if poolGroup != nil {
			poolSize = len(poolGroup.Orders)
		}
	}

	return &CheckoutResponse{
		OrderID:          order.ID,
		Status:           order.Status,
		ServiceType:      order.ServiceType,
		ItemsTotal:       order.ItemsTotal,
		ShippingCostMin:  order.EstimatedShippingMin,
		ShippingCostMax:  order.EstimatedShippingMax,
		GrandTotal:       order.GrandTotal,
		PoolSize:         poolSize,
		PotentialSavings: order.EstimatedShippingMax - order.ShippingCost,
		ExpectedDelivery: order.ExpectedDeliveryAt.Format("2006-01-02"),
		PoolCutoff:       order.PoolCutoffAt.Format("2006-01-02 15:04:05"),
		Message:          getStatusMessage(order),
	}, nil
}

func getStatusMessage(order *entity.Order) string {
	switch order.Status {
	case entity.StatusWaitingPool:
		return "Menunggu pool terbentuk"
	case entity.StatusPoolConfirmed:
		return "Pool terkonfirmasi! Lanjutkan ke pembayaran"
	case entity.StatusPoolTimeoutSolo:
		return "Tidak ada pool, diupgrade ke pengiriman solo"
	case entity.StatusWaitingPayment:
		return "Menunggu pembayaran"
	case entity.StatusPaid:
		return "Pembayaran berhasil, menunggu panen"
	default:
		return order.Status
	}
}

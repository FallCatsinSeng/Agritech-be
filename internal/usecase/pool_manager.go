package usecase

import (
	"agritech-backend/internal/entity"
	"agritech-backend/pkg/utils"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type PoolManager struct {
	db             *gorm.DB
	pricingService *PricingService
	poolMatcher    *PoolMatcher
	notifier       *utils.NotificationEnqueuer
}

func NewPoolManager(db *gorm.DB, notifier *utils.NotificationEnqueuer) *PoolManager {
	return &PoolManager{
		db:             db,
		pricingService: NewPricingService(db),
		poolMatcher:    NewPoolMatcher(db),
		notifier:       notifier,
	}
}

// CreatePoolFromOrder creates a new pool group from an order
func (pm *PoolManager) CreatePoolFromOrder(order *entity.Order) (*entity.PoolGroup, error) {
	// Calculate route distance
	distance := utils.Haversine(
		order.PickupLat, order.PickupLong,
		order.DestLat, order.DestLong,
	)

	// Select vehicle
	vehicleType := pm.pricingService.SelectVehicleType(order.TotalWeight)

	// Get vehicle pricing
	var vehicle entity.VehicleType
	err := pm.db.Where("code = ?", vehicleType).First(&vehicle).Error
	if err != nil {
		return nil, err
	}

	// Calculate base cost
	baseCost := vehicle.BaseFare + (distance * vehicle.RatePerKM)

	// Create pool group
	poolGroup := &entity.PoolGroup{
		VehicleType:   vehicleType,
		Status:        entity.PoolStatusForming,
		TotalWeight:   order.TotalWeight,
		TotalDistance: distance,
		BaseCost:      baseCost,
	}

	err = pm.db.Create(poolGroup).Error
	if err != nil {
		return nil, err
	}

	// Assign order to pool
	order.PoolGroupID = &poolGroup.ID
	order.ServiceType = entity.ServiceTypePool
	order.ShippingCost = baseCost // Initially, user pays full cost alone

	err = pm.db.Save(order).Error
	if err != nil {
		return nil, err
	}

	return poolGroup, nil
}

// AddOrderToPool adds a new order to an existing pool group
func (pm *PoolManager) AddOrderToPool(order *entity.Order, poolGroup *entity.PoolGroup) error {
	// Store old prices before adding to pool (for notification)
	var existingOrders []entity.Order
	pm.db.Where("pool_group_id = ?", poolGroup.ID).Find(&existingOrders)
	oldPrices := make(map[string]float64)
	for _, o := range existingOrders {
		oldPrices[o.ID] = o.ShippingCost
	}

	// Update pool stats
	poolGroup.TotalWeight += order.TotalWeight
	
	// Recalculate route (simplified: average distance)
	orderDistance := utils.Haversine(
		order.PickupLat, order.PickupLong,
		order.DestLat, order.DestLong,
	)
	
	numExisting := len(existingOrders)
	
	// Average distance
	poolGroup.TotalDistance = (poolGroup.TotalDistance*float64(numExisting) + orderDistance) / float64(numExisting+1)
	
	// Check if vehicle type needs upgrade
	newVehicleType := pm.pricingService.SelectVehicleType(poolGroup.TotalWeight)
	if newVehicleType != poolGroup.VehicleType {
		poolGroup.VehicleType = newVehicleType
		
		// Recalculate base cost with new vehicle
		var vehicle entity.VehicleType
		pm.db.Where("code = ?", newVehicleType).First(&vehicle)
		poolGroup.BaseCost = vehicle.BaseFare + (poolGroup.TotalDistance * vehicle.RatePerKM)
	}
	
	// Save pool group
	err := pm.db.Save(poolGroup).Error
	if err != nil {
		return err
	}
	
	// Assign order to pool
	order.PoolGroupID = &poolGroup.ID
	order.ServiceType = entity.ServiceTypePool
	order.Status = entity.StatusPoolConfirmed
	
	err = pm.db.Save(order).Error
	if err != nil {
		return err
	}
	
	// Recalculate prices for ALL orders in pool
	err = pm.pricingService.RecalculatePricesForPool(poolGroup.ID)
	if err != nil {
		return err
	}

	// 💰 NOTIFICATION: Send price drop notifications to all pool members
	var updatedOrders []entity.Order
	pm.db.Where("pool_group_id = ?", poolGroup.ID).Find(&updatedOrders)
	for _, o := range updatedOrders {
		if oldPrice, exists := oldPrices[o.ID]; exists && o.ShippingCost < oldPrice {
			// Price dropped! Send notification
			task, err := utils.NewPriceDropTask(o.ID, oldPrice, o.ShippingCost)
			if err == nil && pm.notifier != nil {
				pm.notifier.Enqueue(task)
			}
		}
	}

	return nil
}

// ConfirmPool locks the pool and prepares for shipment
func (pm *PoolManager) ConfirmPool(poolGroupID string) error {
	var poolGroup entity.PoolGroup
	err := pm.db.Preload("Orders").Where("id = ?", poolGroupID).First(&poolGroup).Error
	if err != nil {
		return err
	}

	// Update status
	poolGroup.Status = entity.PoolStatusConfirmed
	
	// Collect order IDs for notification
	orderIDs := make([]string, 0, len(poolGroup.Orders))
	
	// Update all orders to POOL_CONFIRMED
	for i := range poolGroup.Orders {
		poolGroup.Orders[i].Status = entity.StatusPoolConfirmed
		pm.db.Save(&poolGroup.Orders[i])
		orderIDs = append(orderIDs, poolGroup.Orders[i].ID)
	}
	
	err = pm.db.Save(&poolGroup).Error
	if err != nil {
		return err
	}

	// 🎉 NOTIFICATION: Pool formed! Notify all members
	task, err := utils.NewPoolFormedTask(poolGroup.ID, orderIDs)
	if err == nil && pm.notifier != nil {
		pm.notifier.Enqueue(task)
	}

	return nil
}

// CheckPoolTimeout checks for orders that have passed their cut-off time
func (pm *PoolManager) CheckPoolTimeout() error {
	var expiredOrders []entity.Order
	
	// Find orders where cut-off has passed
	err := pm.db.Where("status = ? AND pool_cutoff_at < ?",
		entity.StatusWaitingPool,
		time.Now(),
	).Find(&expiredOrders).Error
	
	if err != nil {
		return err
	}
	
	for i := range expiredOrders {
		order := &expiredOrders[i]
		
		// Upgrade to SOLO
		order.ServiceType = entity.ServiceTypeSolo
		order.ShippingCost = order.EstimatedShippingMax
		order.Status = entity.StatusPoolTimeoutSolo
		
		pm.db.Save(order)
		
		// 📦 NOTIFICATION: Order status changed to POOL_TIMEOUT_SOLO
		task, err := utils.NewOrderStatusTask(order.ID, order.Status)
		if err == nil && pm.notifier != nil {
			pm.notifier.Enqueue(task)
		}
		
		fmt.Printf("Order %s upgraded to SOLO (timeout)\n", order.ID)
	}
	
	return nil
}

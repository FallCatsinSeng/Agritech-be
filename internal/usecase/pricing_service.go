package usecase

import (
	"agritech-backend/internal/entity"
	"agritech-backend/pkg/utils"

	"gorm.io/gorm"
)

type PricingService struct {
	db *gorm.DB
}

func NewPricingService(db *gorm.DB) *PricingService {
	return &PricingService{db: db}
}

// ShippingOption represents pricing options for an order
type ShippingOption struct {
	ServiceType       string  `json:"service_type"` // SOLO or POOL
	VehicleType       string  `json:"vehicle_type"` // MOTOR, PICKUP, TRUCK
	EstimatedMin      float64 `json:"estimated_min"` // Pool price (best case)
	EstimatedMax      float64 `json:"estimated_max"` // Solo price (worst case)
	Distance          float64 `json:"distance"` // in KM
	PoolSize          int     `json:"pool_size"` // Number of participants
	PotentialSavings  float64 `json:"potential_savings"` // Max - Min
}

// CalculateShippingOptions calculates both pool and solo pricing
func (ps *PricingService) CalculateShippingOptions(
	originLat, originLon, destLat, destLon float64,
	weight float64,
	poolCandidates []PoolCandidate,
) (*ShippingOption, error) {

	// Calculate distance
	distance := utils.Haversine(originLat, originLon, destLat, destLon)

	// Select vehicle based on weight
	vehicleType := ps.SelectVehicleType(weight)

	// Get vehicle pricing
	var vehicle entity.VehicleType
	err := ps.db.Where("code = ?", vehicleType).First(&vehicle).Error
	if err != nil {
		return nil, err
	}

	// Calculate SOLO price
	soloPrice := vehicle.BaseFare + (distance * vehicle.RatePerKM) + (weight * vehicle.RatePerKG)

	// If no pool candidates, return solo price only
	if len(poolCandidates) == 0 {
		return &ShippingOption{
			ServiceType:  entity.ServiceTypeSolo,
			VehicleType:  vehicleType,
			EstimatedMin: soloPrice,
			EstimatedMax: soloPrice,
			Distance:     distance,
			PoolSize:     1,
			PotentialSavings: 0,
		}, nil
	}

	// Calculate POOL price
	// Sum all weights
	totalWeight := weight
	for _, candidate := range poolCandidates {
		totalWeight += candidate.Order.TotalWeight
	}

	// Select vehicle for pool (might be bigger vehicle)
	poolVehicleType := ps.SelectVehicleType(totalWeight)
	var poolVehicle entity.VehicleType
	err = ps.db.Where("code = ?", poolVehicleType).First(&poolVehicle).Error
	if err != nil {
		return nil, err
	}

	// Calculate combined route distance (simplified: use average)
	// TODO: Implement proper route optimization
	avgDistance := distance
	for _, candidate := range poolCandidates {
		candidateDist := utils.Haversine(
			candidate.Order.PickupLat, candidate.Order.PickupLong,
			candidate.Order.DestLat, candidate.Order.DestLong,
		)
		avgDistance += candidateDist
	}
	avgDistance = avgDistance / float64(len(poolCandidates)+1)

	// Total pool cost
	poolTotalCost := poolVehicle.BaseFare + (avgDistance * poolVehicle.RatePerKM)

	// Fair share: Base cost split equally + weight surcharge
	numParticipants := len(poolCandidates) + 1
	baseShare := poolTotalCost / float64(numParticipants)
	
	// Weight surcharge: 30% of total cost, divided by weight ratio
	weightSurcharge := (weight / totalWeight) * poolTotalCost * 0.3
	
	poolPrice := baseShare + weightSurcharge

	return &ShippingOption{
		ServiceType:      entity.ServiceTypePool,
		VehicleType:      poolVehicleType,
		EstimatedMin:     poolPrice,
		EstimatedMax:     soloPrice,
		Distance:         distance,
		PoolSize:         numParticipants,
		PotentialSavings: soloPrice - poolPrice,
	}, nil
}

// SelectVehicleType selects appropriate vehicle based on weight
func (ps *PricingService) SelectVehicleType(weight float64) string {
	if weight <= 20 {
		return entity.VehicleMotor
	} else if weight <= 500 {
		return entity.VehiclePickup
	}
	return entity.VehicleTruck
}

// RecalculatePricesForPool recalculates prices for all orders in a pool
// This is called when a new participant joins
func (ps *PricingService) RecalculatePricesForPool(poolGroupID string) error {
	var poolGroup entity.PoolGroup
	err := ps.db.Preload("Orders").Where("id = ?", poolGroupID).First(&poolGroup).Error
	if err != nil {
		return err
	}

	// Get vehicle pricing
	var vehicle entity.VehicleType
	err = ps.db.Where("code = ?", poolGroup.VehicleType).First(&vehicle).Error
	if err != nil {
		return err
	}

	numParticipants := len(poolGroup.Orders)
	totalWeight := poolGroup.TotalWeight

	// Recalculate for each order
	for i := range poolGroup.Orders {
		order := &poolGroup.Orders[i]
		
		// Base share
		baseShare := poolGroup.BaseCost / float64(numParticipants)
		
		// Weight surcharge
		weightSurcharge := (order.TotalWeight / totalWeight) * poolGroup.BaseCost * 0.3
		
		// Update shipping cost
		order.ShippingCost = baseShare + weightSurcharge
		
		// Save to database
		ps.db.Save(order)
	}

	return nil
}

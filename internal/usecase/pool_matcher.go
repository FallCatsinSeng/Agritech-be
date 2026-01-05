package usecase

import (
	"agritech-backend/internal/entity"
	"agritech-backend/pkg/utils"

	"gorm.io/gorm"
)

type PoolMatcher struct {
	db *gorm.DB
}

func NewPoolMatcher(db *gorm.DB) *PoolMatcher {
	return &PoolMatcher{db: db}
}

// PoolCandidate represents a potential pool match
type PoolCandidate struct {
	Order         *entity.Order
	Detour        float64 // Percentage of detour
	SharedRoute   bool    // Whether routes overlap significantly
}

// FindPoolCandidates finds orders that can be pooled with the given order
func (pm *PoolMatcher) FindPoolCandidates(
	originLat, originLon, destLat, destLon float64,
	weight float64,
	tolerancePercent float64,
) ([]PoolCandidate, error) {

	var waitingOrders []entity.Order

	// Query orders that are waiting for pool
	err := pm.db.Where("status = ?", entity.StatusWaitingPool).
		Where("total_weight + ? <= ?", weight, 1500.0). // Max capacity check
		Find(&waitingOrders).Error

	if err != nil {
		return nil, err
	}

	var candidates []PoolCandidate

	for _, order := range waitingOrders {
		// Check if routes are similar using geo calculation
		isSimilar := utils.IsRouteSimilar(
			originLat, originLon, destLat, destLon,
			order.PickupLat, order.PickupLong, order.DestLat, order.DestLong,
			tolerancePercent,
		)

		if isSimilar {
			// Calculate exact detour percentage
			directDist := utils.Haversine(originLat, originLon, destLat, destLon)
			
			// Combined route distance
			d1 := utils.Haversine(originLat, originLon, order.PickupLat, order.PickupLong)
			d2 := utils.Haversine(order.PickupLat, order.PickupLong, order.DestLat, order.DestLong)
			d3 := utils.Haversine(order.DestLat, order.DestLong, destLat, destLon)
			combinedDist := d1 + d2 + d3

			detourPct := ((combinedDist - directDist) / directDist) * 100

			candidates = append(candidates, PoolCandidate{
				Order:       &order,
				Detour:      detourPct,
				SharedRoute: true,
			})
		}
	}

	return candidates, nil
}

// FindBestPoolGroup finds the best existing PoolGroup for a new order
func (pm *PoolMatcher) FindBestPoolGroup(
	originLat, originLon, destLat, destLon float64,
	weight float64,
) (*entity.PoolGroup, error) {

	var poolGroups []entity.PoolGroup

	// Find pool groups that are still forming (not yet confirmed)
	err := pm.db.Where("status = ?", entity.PoolStatusForming).
		Preload("Orders").
		Find(&poolGroups).Error

	if err != nil {
		return nil, err
	}

	// For now, return the first matching pool group
	// TODO: Implement smarter selection (least detour, most participants, etc.)
	for _, pg := range poolGroups {
		if pg.TotalWeight+weight <= 1500.0 { // Max capacity check
			return &pg, nil
		}
	}

	return nil, nil // No suitable pool found
}

package repository

import (
	"agritech-backend/internal/entity"
	"time"

	"gorm.io/gorm"
)

type DriverRouteRepository struct {
	db *gorm.DB
}

func NewDriverRouteRepository(db *gorm.DB) *DriverRouteRepository {
	return &DriverRouteRepository{db: db}
}

// Create creates a new driver route
func (r *DriverRouteRepository) Create(route *entity.DriverRoute) error {
	// Calculate available capacity
	route.AvailableKg = route.MaxCapacityKg - route.CurrentLoadKg
	return r.db.Create(route).Error
}

// FindByID finds route by ID with assignments
func (r *DriverRouteRepository) FindByID(id string) (*entity.DriverRoute, error) {
	var route entity.DriverRoute
	err := r.db.Preload("Driver").Preload("Assignments").First(&route, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	
	// Calculate available capacity
	route.AvailableKg = route.MaxCapacityKg - route.CurrentLoadKg
	return &route, nil
}

// FindByDriverID finds all routes for a driver
func (r *DriverRouteRepository) FindByDriverID(driverID string) ([]entity.DriverRoute, error) {
	var routes []entity.DriverRoute
	err := r.db.Where("driver_id = ?", driverID).
		Order("departure_time DESC").
		Find(&routes).Error
	
	// Calculate available capacity for all routes
	for i := range routes {
		routes[i].AvailableKg = routes[i].MaxCapacityKg - routes[i].CurrentLoadKg
	}
	
	return routes, err
}

// FindAvailableRoutes finds routes that are available for matching
func (r *DriverRouteRepository) FindAvailableRoutes(minDepartureTime, maxDepartureTime time.Time) ([]entity.DriverRoute, error) {
	var routes []entity.DriverRoute
	err := r.db.Where("status = ? AND departure_time BETWEEN ? AND ?", 
		entity.RouteStatusAvailable, minDepartureTime, maxDepartureTime).
		Where("max_capacity_kg > current_load_kg"). // Has available capacity
		Order("departure_time ASC").
		Find(&routes).Error
	
	// Calculate available capacity
	for i := range routes {
		routes[i].AvailableKg = routes[i].MaxCapacityKg - routes[i].CurrentLoadKg
	}
	
	return routes, err
}

// Update updates route information
func (r *DriverRouteRepository) Update(route *entity.DriverRoute) error {
	// Recalculate available capacity
	route.AvailableKg = route.MaxCapacityKg - route.CurrentLoadKg
	return r.db.Save(route).Error
}

// UpdateCapacity updates current load (ATOMIC)
func (r *DriverRouteRepository) UpdateCapacity(routeID string, weightDelta float64, tx *gorm.DB) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	
	// Atomic update
	return db.Model(&entity.DriverRoute{}).
		Where("id = ?", routeID).
		Update("current_load_kg", gorm.Expr("current_load_kg + ?", weightDelta)).
		Error
}

// Delete soft deletes a route
func (r *DriverRouteRepository) Delete(id string) error {
	return r.db.Delete(&entity.DriverRoute{}, "id = ?", id).Error
}

// FindAvailableRoutesByArea finds routes near origin and destination
func (r *DriverRouteRepository) FindAvailableRoutesByArea(
	originLat, originLon, destLat, destLon float64,
	radiusKm float64,
	departureStart, departureEnd time.Time,
) ([]entity.DriverRoute, error) {
	var routes []entity.DriverRoute
	
	// Use Haversine formula for distance calculation
	// This is simplified - in production, use PostGIS or spatial index
	query := `
		SELECT * FROM driver_routes
		WHERE status = ?
		AND departure_time BETWEEN ? AND ?
		AND current_load_kg < max_capacity_kg
		AND deleted_at IS NULL
		AND (
			-- Origin is within radius
			(6371 * acos(
				cos(radians(?)) * cos(radians(origin_lat)) * 
				cos(radians(origin_long) - radians(?)) + 
				sin(radians(?)) * sin(radians(origin_lat))
			)) <= ?
			OR
			-- Destination is within radius
			(6371 * acos(
				cos(radians(?)) * cos(radians(dest_lat)) * 
				cos(radians(dest_long) - radians(?)) + 
				sin(radians(?)) * sin(radians(dest_lat))
			)) <= ?
		)
		ORDER BY departure_time ASC
	`
	
	err := r.db.Raw(query,
		entity.RouteStatusAvailable,
		departureStart, departureEnd,
		originLat, originLon, originLat, radiusKm,
		destLat, destLon, destLat, radiusKm,
	).Scan(&routes).Error
	
	// Calculate available capacity
	for i := range routes {
		routes[i].AvailableKg = routes[i].MaxCapacityKg - routes[i].CurrentLoadKg
	}
	
	return routes, err
}

// CheckCapacity checks if route has enough capacity
func (r *DriverRouteRepository) CheckCapacity(routeID string, requiredWeight float64) (bool, error) {
	var route entity.DriverRoute
	err := r.db.Select("max_capacity_kg, current_load_kg").
		First(&route, "id = ?", routeID).Error
	
	if err != nil {
		return false, err
	}
	
	availableKg := route.MaxCapacityKg - route.CurrentLoadKg
	return availableKg >= requiredWeight, nil
}

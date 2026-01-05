package repository

import (
	"agritech-backend/internal/entity"
	"time"

	"gorm.io/gorm"
)

type ShippingRequestRepository struct {
	db *gorm.DB
}

func NewShippingRequestRepository(db *gorm.DB) *ShippingRequestRepository {
	return &ShippingRequestRepository{db: db}
}

// Create creates a new shipping request
func (r *ShippingRequestRepository) Create(request *entity.ShippingRequest) error {
	return r.db.Create(request).Error
}

// FindByID finds request by ID
func (r *ShippingRequestRepository) FindByID(id string) (*entity.ShippingRequest, error) {
	var request entity.ShippingRequest
	err := r.db.Preload("User").Preload("MatchedRoute").
		First(&request, "id = ?", id).Error
	return &request, err
}

// FindByUserID finds all requests for a user
func (r *ShippingRequestRepository) FindByUserID(userID string) ([]entity.ShippingRequest, error) {
	var requests []entity.ShippingRequest
	err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&requests).Error
	return requests, err
}

// FindOpenRequests finds all open requests within timeframe
func (r *ShippingRequestRepository) FindOpenRequests(
	pickupStart, pickupEnd time.Time,
) ([]entity.ShippingRequest, error) {
	var requests []entity.ShippingRequest
	err := r.db.Where("status = ?", entity.RequestStatusOpen).
		Where("pickup_time_start BETWEEN ? AND ?", pickupStart, pickupEnd).
		Find(&requests).Error
	return requests, err
}

// FindOpenRequestsByArea finds open requests near pickup and destination
func (r *ShippingRequestRepository) FindOpenRequestsByArea(
	pickupLat, pickupLon, destLat, destLon float64,
	radiusKm float64,
) ([]entity.ShippingRequest, error) {
	var requests []entity.ShippingRequest
	
	// Simplified distance query
	query := `
		SELECT * FROM shipping_requests
		WHERE status = ?
		AND deleted_at IS NULL
		AND (
			-- Pickup is within radius
			(6371 * acos(
				cos(radians(?)) * cos(radians(pickup_lat)) * 
				cos(radians(pickup_long) - radians(?)) + 
				sin(radians(?)) * sin(radians(pickup_lat))
			)) <= ?
			OR
			-- Destination is within radius
			(6371 * acos(
				cos(radians(?)) * cos(radians(dest_lat)) * 
				cos(radians(dest_long) - radians(?)) + 
				sin(radians(?)) * sin(radians(dest_lat))
			)) <= ?
		)
		ORDER BY created_at ASC
	`
	
	err := r.db.Raw(query,
		entity.RequestStatusOpen,
		pickupLat, pickupLon, pickupLat, radiusKm,
		destLat, destLon, destLat, radiusKm,
	).Scan(&requests).Error
	
	return requests, err
}

// Update updates request
func (r *ShippingRequestRepository) Update(request *entity.ShippingRequest) error {
	return r.db.Save(request).Error
}

// UpdateStatus updates request status
func (r *ShippingRequestRepository) UpdateStatus(requestID, status string, tx *gorm.DB) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	
	return db.Model(&entity.ShippingRequest{}).
		Where("id = ?", requestID).
		Update("status", status).
		Error
}

// AssignToRoute assigns request to a driver route
func (r *ShippingRequestRepository) AssignToRoute(requestID, routeID string, tx *gorm.DB) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	
	return db.Model(&entity.ShippingRequest{}).
		Where("id = ?", requestID).
		Updates(map[string]interface{}{
			"matched_route_id": routeID,
			"status":          entity.RequestStatusAccepted,
		}).Error
}

// Delete soft deletes a request
func (r *ShippingRequestRepository) Delete(id string) error {
	return r.db.Delete(&entity.ShippingRequest{}, "id = ?", id).Error
}

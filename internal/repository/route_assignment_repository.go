package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type RouteAssignmentRepository struct {
	db *gorm.DB
}

func NewRouteAssignmentRepository(db *gorm.DB) *RouteAssignmentRepository {
	return &RouteAssignmentRepository{db: db}
}

// Create creates a new route assignment
func (r *RouteAssignmentRepository) Create(assignment *entity.RouteAssignment, tx *gorm.DB) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.Create(assignment).Error
}

// FindByRouteID finds all assignments for a driver route
func (r *RouteAssignmentRepository) FindByRouteID(routeID string) ([]entity.RouteAssignment, error) {
	var assignments []entity.RouteAssignment
	err := r.db.Preload("ShippingRequest").
		Where("driver_route_id = ?", routeID).
		Order("sequence_number ASC").
		Find(&assignments).Error
	return assignments, err
}

// FindByRequestID finds assignment for a shipping request
func (r *RouteAssignmentRepository) FindByRequestID(requestID string) (*entity.RouteAssignment, error) {
	var assignment entity.RouteAssignment
	err := r.db.Preload("DriverRoute").
		Where("shipping_request_id = ?", requestID).
		First(&assignment).Error
	return &assignment, err
}

// FindByID finds assignment by ID
func (r *RouteAssignmentRepository) FindByID(id uint) (*entity.RouteAssignment, error) {
	var assignment entity.RouteAssignment
	err := r.db.Preload("DriverRoute").Preload("ShippingRequest").
		First(&assignment, id).Error
	return &assignment, err
}

// Update updates assignment
func (r *RouteAssignmentRepository) Update(assignment *entity.RouteAssignment) error {
	return r.db.Save(assignment).Error
}

// UpdateStatus updates assignment status
func (r *RouteAssignmentRepository) UpdateStatus(id uint, status string) error {
	return r.db.Model(&entity.RouteAssignment{}).
		Where("id = ?", id).
		Update("status", status).
		Error
}

// GetTotalAllocatedWeight gets total weight allocated to a route
func (r *RouteAssignmentRepository) GetTotalAllocatedWeight(routeID string) (float64, error) {
	var total float64
	err := r.db.Model(&entity.RouteAssignment{}).
		Where("driver_route_id = ? AND status != ?", routeID, entity.AssignmentStatusCancelled).
		Select("COALESCE(SUM(allocated_weight), 0)").
		Scan(&total).Error
	return total, err
}

// GetNextSequenceNumber gets next sequence number for a route
func (r *RouteAssignmentRepository) GetNextSequenceNumber(routeID string) (int, error) {
	var maxSeq int
	err := r.db.Model(&entity.RouteAssignment{}).
		Where("driver_route_id = ?", routeID).
		Select("COALESCE(MAX(sequence_number), 0)").
		Scan(&maxSeq).Error
	return maxSeq + 1, err
}

// Delete soft deletes an assignment
func (r *RouteAssignmentRepository) Delete(id uint) error {
	return r.db.Delete(&entity.RouteAssignment{}, id).Error
}

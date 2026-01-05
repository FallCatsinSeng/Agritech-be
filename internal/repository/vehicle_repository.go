package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type VehicleRepository struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) *VehicleRepository {
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) FindAll() ([]entity.VehicleType, error) {
	var vehicles []entity.VehicleType
	err := r.db.Find(&vehicles).Error
	return vehicles, err
}

func (r *VehicleRepository) FindByCode(code string) (*entity.VehicleType, error) {
	var vehicle entity.VehicleType
	err := r.db.Where("code = ?", code).First(&vehicle).Error
	return &vehicle, err
}

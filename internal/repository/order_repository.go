package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *entity.Order) error {
	return r.db.Create(order).Error
}

func (r *OrderRepository) FindByID(id string) (*entity.Order, error) {
	var order entity.Order
	err := r.db.Preload("Items").
		Preload("Packages").
		Preload("PoolGroup").
		Where("id = ?", id).
		First(&order).Error
	return &order, err
}

func (r *OrderRepository) FindByUserID(userID string) ([]entity.Order, error) {
	var orders []entity.Order
	err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) Update(order *entity.Order) error {
	return r.db.Save(order).Error
}

func (r *OrderRepository) FindWaitingPool() ([]entity.Order, error) {
	var orders []entity.Order
	err := r.db.Where("status = ?", entity.StatusWaitingPool).
		Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) FindExpiredPools() ([]entity.Order, error) {
	var orders []entity.Order
	err := r.db.Where("status = ? AND pool_cutoff_at < NOW()",
		entity.StatusWaitingPool).
		Find(&orders).Error
	return orders, err
}

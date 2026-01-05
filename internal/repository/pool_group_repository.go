package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type PoolGroupRepository struct {
	db *gorm.DB
}

func NewPoolGroupRepository(db *gorm.DB) *PoolGroupRepository {
	return &PoolGroupRepository{db: db}
}

func (r *PoolGroupRepository) Create(poolGroup *entity.PoolGroup) error {
	return r.db.Create(poolGroup).Error
}

func (r *PoolGroupRepository) FindByID(id string) (*entity.PoolGroup, error) {
	var poolGroup entity.PoolGroup
	err := r.db.Preload("Orders").
		Where("id = ?", id).
		First(&poolGroup).Error
	return &poolGroup, err
}

func (r *PoolGroupRepository) Update(poolGroup *entity.PoolGroup) error {
	return r.db.Save(poolGroup).Error
}

func (r *PoolGroupRepository) FindForming() ([]entity.PoolGroup, error) {
	var poolGroups []entity.PoolGroup
	err := r.db.Where("status = ?", entity.PoolStatusForming).
		Preload("Orders").
		Find(&poolGroups).Error
	return poolGroups, err
}

package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepository) FindByID(id uint) (*entity.Product, error) {
	var product entity.Product
	err := r.db.Preload("Seller").
		Preload("OriginAddress").
		Where("id = ?", id).
		First(&product).Error
	return &product, err
}

func (r *ProductRepository) FindAll(limit, offset int) ([]entity.Product, error) {
	var products []entity.Product
	err := r.db.Preload("Seller").
		Limit(limit).
		Offset(offset).
		Find(&products).Error
	return products, err
}

func (r *ProductRepository) Update(product *entity.Product) error {
	return r.db.Save(product).Error
}

func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Product{}, id).Error
}

func (r *ProductRepository) FindBySellerID(sellerID string) ([]entity.Product, error) {
	var products []entity.Product
	err := r.db.Where("seller_id = ?", sellerID).Find(&products).Error
	return products, err
}

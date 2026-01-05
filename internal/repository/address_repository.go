package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type AddressRepository struct {
	db *gorm.DB
}

func NewAddressRepository(db *gorm.DB) *AddressRepository {
	return &AddressRepository{db: db}
}

func (r *AddressRepository) Create(address *entity.Address) error {
	return r.db.Create(address).Error
}

func (r *AddressRepository) FindByUserID(userID string) ([]entity.Address, error) {
	var addresses []entity.Address
	err := r.db.Where("user_id = ?", userID).
		Order("is_default DESC, created_at DESC").
		Find(&addresses).Error
	return addresses, err
}

func (r *AddressRepository) FindByID(id uint) (*entity.Address, error) {
	var address entity.Address
	err := r.db.Where("id = ?", id).First(&address).Error
	return &address, err
}

func (r *AddressRepository) Update(address *entity.Address) error {
	return r.db.Save(address).Error
}

func (r *AddressRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Address{}, id).Error
}

// SetDefault sets an address as default and unsets all others for the user
func (r *AddressRepository) SetDefault(userID string, addressID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// First, unset all defaults for this user
		if err := tx.Model(&entity.Address{}).
			Where("user_id = ?", userID).
			Update("is_default", false).Error; err != nil {
			return err
		}

		// Then set the specified address as default
		if err := tx.Model(&entity.Address{}).
			Where("id = ? AND user_id = ?", addressID, userID).
			Update("is_default", true).Error; err != nil {
			return err
		}

		return nil
	})
}

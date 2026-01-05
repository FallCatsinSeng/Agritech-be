package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type CartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// FindOrCreateByUserID finds or creates a cart for a user
func (r *CartRepository) FindOrCreateByUserID(userID string) (*entity.Cart, error) {
	var cart entity.Cart
	err := r.db.Where("user_id = ?", userID).FirstOrCreate(&cart, entity.Cart{
		UserID: userID,
	}).Error
	return &cart, err
}

// GetCartWithItems retrieves cart with all items and product details
func (r *CartRepository) GetCartWithItems(cartID string) (*entity.Cart, error) {
	var cart entity.Cart
	err := r.db.Preload("Items.Product.Seller").
		Where("id = ?", cartID).
		First(&cart).Error
	return &cart, err
}

// AddItem adds an item to cart or updates quantity if already exists
func (r *CartRepository) AddItem(cartID string, item *entity.CartItem) error {
	// Check if item already exists in cart
	var existingItem entity.CartItem
	err := r.db.Where("cart_id = ? AND product_id = ?", cartID, item.ProductID).First(&existingItem).Error
	
	if err == gorm.ErrRecordNotFound {
		// Create new item
		item.CartID = cartID
		return r.db.Create(item).Error
	} else if err != nil {
		return err
	}

	// Update existing item quantity
	existingItem.Quantity += item.Quantity
	return r.db.Save(&existingItem).Error
}

// UpdateItemQuantity updates cart item quantity
func (r *CartRepository) UpdateItemQuantity(itemID uint, quantity float64) error {
	return r.db.Model(&entity.CartItem{}).
		Where("id = ?", itemID).
		Update("quantity", quantity).Error
}

// RemoveItem removes an item from cart
func (r *CartRepository) RemoveItem(itemID uint) error {
	return r.db.Delete(&entity.CartItem{}, itemID).Error
}

// ClearCart removes all items from cart
func (r *CartRepository) ClearCart(cartID string) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&entity.CartItem{}).Error
}

// FindCartItemByID finds a cart item by ID
func (r *CartRepository) FindCartItemByID(itemID uint) (*entity.CartItem, error) {
	var item entity.CartItem
	err := r.db.Preload("Product").Where("id = ?", itemID).First(&item).Error
	return &item, err
}

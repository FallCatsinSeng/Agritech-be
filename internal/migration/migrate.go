package migration

import (
	"agritech-backend/internal/entity"
	"log"

	"gorm.io/gorm"
)

// AutoMigrate runs GORM auto-migration for all models
func AutoMigrate(db *gorm.DB) error {
	log.Println("🔄 Running auto-migration...")

	err := db.AutoMigrate(
		&entity.User{},
		&entity.Address{},
		&entity.Product{},
		&entity.Cart{},
		&entity.CartItem{},
		&entity.VehicleType{},
		&entity.PoolGroup{},
		&entity.Order{},
		&entity.OrderItem{},
		&entity.Package{},
		&entity.Shipment{},
		&entity.Wallet{},
		&entity.WalletTransaction{},
		&entity.DriverRoute{},
		&entity.ShippingRequest{},
		&entity.RouteAssignment{},
	)

	if err != nil {
		return err
	}

	log.Println("✅ Migration completed successfully")
	return nil
}

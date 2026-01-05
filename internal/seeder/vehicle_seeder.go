package seeder

import (
	"agritech-backend/internal/entity"
	"log"

	"gorm.io/gorm"
)

// SeedVehicleTypes populates VehicleType table with initial data
func SeedVehicleTypes(db *gorm.DB) error {
	log.Println("🌱 Seeding VehicleTypes...")

	vehicles := []entity.VehicleType{
		{
			Code:        entity.VehicleMotor,
			Name:        "Motor/Sepeda Motor",
			MaxCapacity: 20.0, // 20 kg
			BaseFare:    15000,
			RatePerKM:   2000,  // Rp 2.000/km
			RatePerKG:   500,   // Rp 500/kg
		},
		{
			Code:        entity.VehiclePickup,
			Name:        "Pickup/Mobil Bak",
			MaxCapacity: 500.0, // 500 kg
			BaseFare:    50000,
			RatePerKM:   3500,  // Rp 3.500/km
			RatePerKG:   300,   // Rp 300/kg
		},
		{
			Code:        entity.VehicleTruck,
			Name:        "Truk Engkel",
			MaxCapacity: 1500.0, // 1.5 ton
			BaseFare:    150000,
			RatePerKM:   5000,  // Rp 5.000/km
			RatePerKG:   200,   // Rp 200/kg
		},
	}

	for _, v := range vehicles {
		// Use FirstOrCreate to avoid duplicates
		result := db.Where("code = ?", v.Code).FirstOrCreate(&v)
		if result.Error != nil {
			return result.Error
		}
	}

	log.Println("✅ VehicleTypes seeded successfully")
	return nil
}

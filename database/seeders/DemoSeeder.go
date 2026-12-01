package seeders

import (
	"time"

	"github.com/mulyo-go/framework/database/seeder"
	"github.com/mulyo-go/framework/helper"
	"gorm.io/gorm"
)

func init() {
	seeder.Register("DemoSeeder", SeedDemoData)
}

// SeedDemoData inserts default admin user and sample products if tables are empty.
func SeedDemoData(db *gorm.DB) error {
	now := time.Now()

	var userCount int64
	if err := db.Table("users").Count(&userCount).Error; err == nil && userCount == 0 {
		hash, err := helper.HashPassword("password")
		if err != nil {
			return err
		}
		if err := db.Table("users").Create(map[string]any{
			"name":       "Administrator",
			"email":      "admin@mulyo-go.local",
			"password":   hash,
			"role":       "admin",
			"created_at": now,
			"updated_at": now,
		}).Error; err != nil {
			return err
		}
	}

	var prodCount int64
	if err := db.Table("products").Count(&prodCount).Error; err == nil && prodCount == 0 {
		samples := []map[string]any{
			{"sku": "MG-001", "name": "Mechanical Keyboard 75%", "category": "Hardware", "price": 1250000, "stock": 18, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-002", "name": "Ergonomic Wireless Mouse", "category": "Hardware", "price": 680000, "stock": 34, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-003", "name": "USB-C 4K Docking Station", "category": "Accessories", "price": 1490000, "stock": 12, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-004", "name": "27-inch IPS Monitor", "category": "Display", "price": 3850000, "stock": 7, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-005", "name": "Noise Cancelling Headset", "category": "Audio", "price": 1950000, "stock": 9, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-006", "name": "NVMe SSD 1TB Gen4", "category": "Storage", "price": 1350000, "stock": 25, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-007", "name": "Aluminum Laptop Stand", "category": "Accessories", "price": 320000, "stock": 40, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-008", "name": "USB Condenser Microphone", "category": "Audio", "price": 890000, "stock": 0, "status": "inactive", "created_at": now, "updated_at": now},
			{"sku": "MG-009", "name": "Webcam 1080p 60fps", "category": "Accessories", "price": 760000, "stock": 15, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-010", "name": "Desk Mat Wool Felt", "category": "Workspace", "price": 245000, "stock": 52, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-011", "name": "Monitor Light Bar", "category": "Workspace", "price": 540000, "stock": 14, "status": "active", "created_at": now, "updated_at": now},
			{"sku": "MG-012", "name": "Thunderbolt 4 Cable 2m", "category": "Accessories", "price": 410000, "stock": 29, "status": "active", "created_at": now, "updated_at": now},
		}
		if err := db.Table("products").Create(&samples).Error; err != nil {
			return err
		}
	}

	return nil
}

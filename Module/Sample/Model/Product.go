package model

import "time"

// Product represents a sample catalog item stored in SQLite/MySQL/Postgres.
type Product struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	SKU       string     `gorm:"size:64;uniqueIndex;not null" json:"sku"`
	Name      string     `gorm:"size:180;not null" json:"name"`
	Category  string     `gorm:"size:100;default:General" json:"category"`
	Price     float64    `gorm:"type:decimal(14,2);default:0" json:"price"`
	Stock     int        `gorm:"default:0" json:"stock"`
	Status    string     `gorm:"size:30;default:active" json:"status"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

func (Product) TableName() string {
	return "products"
}

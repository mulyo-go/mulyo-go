package migrations

import (
	"github.com/mulyo-go/framework/database/migration"
	"github.com/mulyo-go/framework/database/schema"
	"gorm.io/gorm"
)

func init() {
	migration.Register("2026_12_01_000002_create_products_table",
		func(db *gorm.DB) error {
			return schema.Create(db, "products", func(table *schema.Blueprint) {
				table.ID()
				table.String("sku", 64).Unique().NotNull()
				table.String("name", 180).NotNull()
				table.String("category", 100).Default("General")
				table.Decimal("price", 14, 2).Default(0)
				table.Integer("stock").Default(0)
				table.String("status", 30).Default("active")
				table.Timestamps()
				table.SoftDeletes()
			})
		},
		func(db *gorm.DB) error {
			return schema.DropIfExists(db, "products")
		},
	)
}

package migrations

import (
	"github.com/mulyo-go/framework/database/migration"
	"github.com/mulyo-go/framework/database/schema"
	"gorm.io/gorm"
)

func init() {
	migration.Register("2026_12_01_000001_create_users_table",
		func(db *gorm.DB) error {
			return schema.Create(db, "users", func(table *schema.Blueprint) {
				table.ID()
				table.String("name", 150).NotNull()
				table.String("email", 191).Unique().NotNull()
				table.String("password", 255).NotNull()
				table.String("role", 50).Default("user")
				table.Timestamps()
			})
		},
		func(db *gorm.DB) error {
			return schema.DropIfExists(db, "users")
		},
	)
}

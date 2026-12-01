package bootstrap

import (
	"embed"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	fwapp "github.com/mulyo-go/framework/app"
	"github.com/mulyo-go/framework/auth"
	"github.com/mulyo-go/framework/config"
	"github.com/mulyo-go/framework/database/migration"
	"github.com/mulyo-go/framework/gbr"
	"github.com/mulyo-go/framework/i18n"
	"github.com/mulyo-go/framework/middleware"
	_ "mulyo-go/database/migrations"
	"mulyo-go/database/seeders"
	"mulyo-go/routes"
)

var (
	webFS    embed.FS
	hasWebFS bool
)

// SetWebFS stores the embedded filesystem for static web assets.
func SetWebFS(f embed.FS) {
	webFS = f
	hasWebFS = true
}

// NewApp initializes configuration, database, templates, middleware, health checks, and routes.
func NewApp() *gin.Engine {
	application := fwapp.New()
	r := application.Router

	setupSampleDatabase()

	_ = i18n.LoadDir("lang")
	auth.WireGBR()
	gbr.LoadTemplates()

	middleware.RegisterStatic(r, middleware.StaticConfig{
		WebFS:    webFS,
		HasWebFS: hasWebFS,
	})

	application.UseDefaultMiddleware().RegisterHealth()
	r.Use(i18n.Middleware())

	config.ErrorHandler = func(c *gin.Context, status int) {
		p := c.Request.URL.Path
		if filepath.Ext(p) != "" || strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/public/") ||
			strings.HasPrefix(p, "/asset/") || strings.HasPrefix(p, "/assets/") ||
			strings.HasPrefix(p, "/storage/") || p == "/favicon.ico" {
			c.Status(status)
			return
		}
		gbr.RenderError(c, status)
	}

	if config.RoutingMode() != "manual" {
		routes.RegisterWebRoutes(r)
	}
	config.SetWebRoutes(routes.RegisterWebRoutes)
	config.SetApiRoutes(routes.RegisterApiRoutes)
	config.RegisterRoutes(r)

	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if filepath.Ext(p) != "" || strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/public/") ||
			strings.HasPrefix(p, "/asset/") || strings.HasPrefix(p, "/assets/") ||
			strings.HasPrefix(p, "/storage/") {
			c.Status(http.StatusNotFound)
			return
		}
		gbr.RenderError(c, http.StatusNotFound)
	})

	return r
}

// setupSampleDatabase runs pending migrations and seeds initial demo data in non-production
// environments so first-install SQLite works immediately without manual setup.
func setupSampleDatabase() {
	db := config.DefaultDB()
	if db == nil {
		return
	}
	if err := migration.New(db).RunPending(); err != nil {
		log.Printf("[bootstrap] auto-migrate warning: %v", err)
		return
	}
	if config.Env("APP_ENV", "local") != "production" {
		if err := seeders.SeedDemoData(db); err != nil {
			log.Printf("[bootstrap] demo seeder warning: %v", err)
		}
	}
}

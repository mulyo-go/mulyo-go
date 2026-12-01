package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterApiRoutes registers JSON API endpoints.
func RegisterApiRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status": "ok",
			})
		})
	}
}

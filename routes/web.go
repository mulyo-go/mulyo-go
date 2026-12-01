package routes

import (
	"github.com/gin-gonic/gin"
	authController "mulyo-go/Module/Auth/Controller"
	homeController "mulyo-go/Module/Home/Controller"
)

// RegisterWebRoutes registers custom web routes.
// In auto routing mode (ROUTING_MODE=auto), HMVC routes are automatically dispatched
// via /:module/:controller/:action. Define explicit/custom routes here when needed.
func RegisterWebRoutes(r *gin.Engine) {
	welcome := &homeController.WelcomeController{}
	r.GET("/", func(c *gin.Context) {
		welcome.SetRequestContext(c, "Home", "WelcomeController", "Index")
		welcome.Index(c)
	})
	r.HEAD("/", func(c *gin.Context) {
		welcome.SetRequestContext(c, "Home", "WelcomeController", "Index")
		welcome.Index(c)
	})

	authCtrl := &authController.AuthController{}
	authGroup := r.Group("/auth")
	{
		authGroup.GET("/login", func(c *gin.Context) {
			authCtrl.SetRequestContext(c, "Auth", "AuthController", "Login")
			authCtrl.Login(c)
		})
		authGroup.POST("/login", func(c *gin.Context) {
			authCtrl.SetRequestContext(c, "Auth", "AuthController", "Login")
			authCtrl.Login(c)
		})
		authGroup.GET("/register", func(c *gin.Context) {
			authCtrl.SetRequestContext(c, "Auth", "AuthController", "Register")
			authCtrl.Register(c)
		})
		authGroup.POST("/register", func(c *gin.Context) {
			authCtrl.SetRequestContext(c, "Auth", "AuthController", "Register")
			authCtrl.Register(c)
		})
		authGroup.GET("/logout", func(c *gin.Context) {
			authCtrl.SetRequestContext(c, "Auth", "AuthController", "Logout")
			authCtrl.Logout(c)
		})
		authGroup.POST("/logout", func(c *gin.Context) {
			authCtrl.SetRequestContext(c, "Auth", "AuthController", "Logout")
			authCtrl.Logout(c)
		})
	}
}

package registry

import (
	"github.com/mulyo-go/framework/http/dispatcher"
	authController "mulyo-go/Module/Auth/Controller"
	homeController "mulyo-go/Module/Home/Controller"
	sampleController "mulyo-go/Module/Sample/Controller"
)

// RegisterControllers registers all HMVC module controllers with the auto-dispatcher.
// New controllers generated via `mulyo-go make:controller` are automatically appended here.
func RegisterControllers() {
	dispatcher.RegisterController(&homeController.WelcomeController{})
	dispatcher.RegisterController(&authController.AuthController{})
	dispatcher.RegisterController(&sampleController.ProductController{})
}

package controller

import (
	"runtime"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/mulyo-go/framework/config"
	controllers "mulyo-go/app/Http/Controllers"
)

// WelcomeController serves the default landing page.
type WelcomeController struct {
	controllers.BaseController
}

func (c *WelcomeController) Index(ctx *gin.Context) {
	cacheDriver := "memory"
	if config.RedisClient != nil {
		cacheDriver = "redis"
	}

	c.Render(ctx, "Home/View/Welcome/Index", gin.H{
		"Title":            "Welcome",
		"GoVersion":        runtime.Version(),
		"FrameworkVersion": detectFrameworkVersion(),
		"AppEnv":           config.Env("APP_ENV", "local"),
		"RoutingMode":      config.RoutingMode(),
		"CacheDriver":      cacheDriver,
	})
}

func detectFrameworkVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "github.com/mulyo-go/framework" {
				if dep.Version != "" && dep.Version != "(devel)" {
					return dep.Version
				}
			}
		}
	}
	return "v1.2.x"
}

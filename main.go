package main

import (
	"net/http"
	"os"

	_ "github.com/mulyo-go/framework/console"
	_ "mulyo-go/app/Console"
	_ "mulyo-go/database/migrations"
	_ "mulyo-go/database/seeders"

	"github.com/mulyo-go/framework/console"
	"github.com/mulyo-go/framework/gbr"
	"mulyo-go/bootstrap"
	"mulyo-go/config/registry"
)

func main() {
	// Bind embedded filesystems for templates, modules, and static assets
	gbr.SetFS(TemplateFS, ModuleFS)
	bootstrap.SetWebFS(WebFS)

	console.SetAppBootstrapper(func() {
		registry.RegisterControllers()
	})
	console.SetAppFactory(func() http.Handler {
		return bootstrap.NewApp()
	})

	if len(os.Args) <= 1 {
		console.PrintHelp()
		return
	}
	os.Exit(console.Execute(os.Args[1:]))
}

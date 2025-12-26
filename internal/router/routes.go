package router

import (
	"github.com/andinianst93/go-app/internal/pages"
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Setup configures all application routes
func Setup() {
	// Home page
	app.Route("/", func() app.Composer {
		return &pages.Home{}
	})

	// Form page
	app.Route("/form", func() app.Composer {
		return &pages.FormPage{}
	})

	// About page
	app.Route("/about", func() app.Composer {
		return &pages.About{}
	})

	// 404 Not Found
	app.RouteWithRegexp(".*", func() app.Composer {
		return &pages.NotFound{}
	})
}

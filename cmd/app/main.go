package main

import (
	"log"
	"net/http"

	"github.com/andinianst93/go-app/internal/router"
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

func main() {
	// Setup routes
	router.Setup()

	// Run on browser (client-side)
	app.RunWhenOnBrowser()

	// Configure HTTP handler (server-side)
	http.Handle("/", &app.Handler{
		Name:        "Go App Boilerplate",
		Title:       "Go App Boilerplate",
		Description: "A modern boilerplate for building web applications with Go and WebAssembly",
		Author:      "Your Name",
		Keywords: []string{
			"go",
			"webassembly",
			"pwa",
			"go-app",
			"tailwind",
		},
		Styles: []string{
			"/web/output.css",
		},
		CacheableResources: []string{
			"/web/output.css",
		},
	})

	// Serve static files (CSS, images, etc.)
	http.Handle("/web/", http.StripPrefix("/web/", http.FileServer(http.Dir("./web"))))

	// Start server
	addr := ":8080"
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

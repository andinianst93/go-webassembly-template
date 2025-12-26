package pages

import (
	"github.com/andinianst93/go-app/internal/components"
	"github.com/andinianst93/go-app/internal/layouts"
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// About is the about page component
type About struct {
	app.Compo
}

func (a *About) Render() app.UI {
	return &layouts.Base{
		Title:   "About",
		ShowNav: true,
		NavItems: []layouts.NavItem{
			{Label: "Home", Path: "/", Active: false},
			{Label: "Form", Path: "/form", Active: false},
			{Label: "About", Path: "/about", Active: true},
		},
		Content: a.renderContent(),
	}
}

func (a *About) renderContent() app.UI {
	return app.Div().
		Class("max-w-4xl mx-auto").
		Body(
			// Main About Card
			&components.Card{
				Title:    "About This Project",
				Subtitle: "A modern boilerplate for building web applications with Go and WebAssembly",
				Padding:  "lg",
				Shadow:   true,
				Children: []app.UI{
					app.P().
						Class("text-gray-300 mb-4").
						Text("This is a boilerplate project designed to help you quickly start building web applications using the go-app framework. It provides a solid foundation with best practices, reusable components, and a clean architecture."),
					app.P().
						Class("text-gray-300 mb-4").
						Text("The go-app framework allows you to build progressive web apps (PWAs) with Go and WebAssembly, giving you the power of Go on the frontend while maintaining excellent performance and user experience."),
				},
			},

			// Technology Stack
			app.Div().
				Class("mt-6").
				Body(
					&components.Card{
						Title:   "Technology Stack",
						Padding: "lg",
						Shadow:  true,
						Children: []app.UI{
							a.renderTechItem(
								"Go",
								"Fast, statically typed programming language",
								"bg-blue-600",
							),
							a.renderTechItem(
								"WebAssembly",
								"Run Go code in the browser with near-native performance",
								"bg-purple-600",
							),
						},
					},
				),

			// Features
			app.Div().
				Class("mt-6 grid grid-cols-1 md:grid-cols-2 gap-6").
				Body(
					&components.Card{
						Title:   "Key Features",
						Padding: "lg",
						Shadow:  true,
						Children: []app.UI{
							a.renderFeatureList([]string{
								"Component-based architecture",
								"Reusable UI components",
								"Layout system with navbar",
								"Form validation",
								"Routing setup",
								"Dark theme by default",
								"Responsive design",
								"Hot reload for CSS",
							}),
						},
					},
					&components.Card{
						Title:   "Project Structure",
						Padding: "lg",
						Shadow:  true,
						Children: []app.UI{
							a.renderFeatureList([]string{
								"cmd/ - Application entry point",
								"internal/components/ - Reusable components",
								"internal/pages/ - Page components",
								"internal/layouts/ - Layout wrappers",
								"internal/router/ - Route configuration",
								"internal/utils/ - Helper functions",
								"web/ - Static assets & CSS",
							}),
						},
					},
				),

			// Getting Started
			app.Div().
				Class("mt-6").
				Body(
					&components.Card{
						Title:   "Getting Started",
						Padding: "lg",
						Shadow:  true,
						Children: []app.UI{
							a.renderStep(
								"1",
								"Install Dependencies",
								"npm install",
							),
							a.renderStep(
								"2",
								"Build CSS",
								"npm run build:css",
							),
							a.renderStep(
								"3",
								"Build & Run",
								"make build && make run",
							),
							a.renderStep(
								"4",
								"Open Browser",
								"Navigate to http://localhost:8080",
							),
							app.Div().
								Class("mt-6 pt-6 border-t border-gray-700").
								Body(
									app.P().
										Class("text-gray-300 mb-4").
										Text("For development with hot reload:"),
									app.Pre().
										Class("bg-gray-900 p-4 rounded text-sm text-green-400 overflow-x-auto").
										Text("npm run watch:css"),
								),
						},
					},
				),

			// Links
			app.Div().
				Class("mt-6 flex flex-wrap gap-4 justify-center").
				Body(
					&components.Button{
						Text:    "View Documentation",
						Variant: "primary",
						OnClick: func() {
							app.Window().Get("open").Invoke("https://go-app.dev")
						},
					},
					&components.Button{
						Text:    "GitHub Repository",
						Variant: "secondary",
						OnClick: func() {
							app.Window().Get("open").Invoke("https://github.com/andinianst93/go-webassembly-template")
						},
					},
					&components.Button{
						Text:    "Back to Home",
						Variant: "outline",
						OnClick: func() {
							app.Window().Get("location").Set("href", "/")
						},
					},
				),
		)
}

func (a *About) renderTechItem(name, description, colorClass string) app.UI {
	return app.Div().
		Class("mb-4 pb-4 border-b border-gray-700 last:border-0 last:mb-0 last:pb-0").
		Body(
			app.Div().
				Class("flex items-center mb-2").
				Body(
					app.Span().
						Class("px-3 py-1 rounded-full text-white text-sm font-medium mr-3 "+colorClass).
						Text(name),
				),
			app.P().
				Class("text-gray-400 text-sm").
				Text(description),
		)
}

func (a *About) renderFeatureList(features []string) app.UI {
	items := make([]app.UI, len(features))
	for i, feature := range features {
		items[i] = app.Li().
			Class("flex items-start mb-2").
			Body(
				app.Span().
					Class("text-green-400 mr-2 mt-0.5").
					Text("✓"),
				app.Span().
					Class("text-gray-300 text-sm").
					Text(feature),
			)
	}

	return app.Ul().
		Class("space-y-1").
		Body(items...)
}

func (a *About) renderStep(number, title, command string) app.UI {
	return app.Div().
		Class("mb-4").
		Body(
			app.Div().
				Class("flex items-start").
				Body(
					app.Span().
						Class("flex-shrink-0 w-8 h-8 bg-blue-600 rounded-full flex items-center justify-center text-white font-bold text-sm mr-3").
						Text(number),
					app.Div().
						Class("flex-1").
						Body(
							app.P().
								Class("text-white font-medium mb-1").
								Text(title),
							app.Pre().
								Class("bg-gray-900 px-3 py-2 rounded text-sm text-green-400 overflow-x-auto").
								Text(command),
						),
				),
		)
}

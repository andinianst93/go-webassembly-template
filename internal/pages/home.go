package pages

import (
	"github.com/andinianst93/go-app/internal/components"
	"github.com/andinianst93/go-app/internal/layouts"
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Home is the home page component
type Home struct {
	app.Compo
}

func (h *Home) Render() app.UI {
	return &layouts.Base{
		Title:   "Welcome to Go App",
		ShowNav: true,
		NavItems: []layouts.NavItem{
			{Label: "Home", Path: "/", Active: true},
			{Label: "Form", Path: "/form", Active: false},
			{Label: "About", Path: "/about", Active: false},
		},
		Content: h.renderContent(),
	}
}

func (h *Home) renderContent() app.UI {
	return app.Div().
		Class("grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6").
		Body(
			// Welcome Card
			&components.Card{
				Title:    "Welcome! 👋",
				Subtitle: "Get started with go-app framework",
				Padding:  "lg",
				Shadow:   true,
				Children: []app.UI{
					app.P().
						Class("text-gray-300 mb-4").
						Text("This is a boilerplate for building web applications with Go and WebAssembly using the go-app framework."),
					&components.Button{
						Text:      "Get Started",
						Variant:   "primary",
						FullWidth: true,
						OnClick: func() {
							app.Window().Get("location").Set("href", "/form")
						},
					},
				},
			},

			// Features Card
			&components.Card{
				Title:   "Features ✨",
				Padding: "lg",
				Shadow:  true,
				Children: []app.UI{
					app.Ul().
						Class("space-y-2 text-gray-300").
						Body(
							app.Li().
								Class("flex items-start").
								Body(
									app.Span().Class("text-green-400 mr-2").Text("✓"),
									app.Text("Tailwind CSS v4 integrated"),
								),
							app.Li().
								Class("flex items-start").
								Body(
									app.Span().Class("text-green-400 mr-2").Text("✓"),
									app.Text("Reusable components"),
								),
							app.Li().
								Class("flex items-start").
								Body(
									app.Span().Class("text-green-400 mr-2").Text("✓"),
									app.Text("Layout system"),
								),
							app.Li().
								Class("flex items-start").
								Body(
									app.Span().Class("text-green-400 mr-2").Text("✓"),
									app.Text("Router setup"),
								),
							app.Li().
								Class("flex items-start").
								Body(
									app.Span().Class("text-green-400 mr-2").Text("✓"),
									app.Text("Hot reload CSS"),
								),
						),
				},
			},

			// Documentation Card
			&components.Card{
				Title:     "Documentation 📚",
				Padding:   "lg",
				Shadow:    true,
				Hoverable: true,
				Children: []app.UI{
					app.P().
						Class("text-gray-300 mb-4").
						Text("Learn more about go-app framework and best practices."),
					&components.Button{
						Text:      "View Docs",
						Variant:   "outline",
						FullWidth: true,
						OnClick: func() {
							app.Window().Get("open").Invoke("https://go-app.dev")
						},
					},
				},
			},

			// Stats Card
			&components.Card{
				Title:   "Quick Stats 📊",
				Padding: "lg",
				Shadow:  true,
				Children: []app.UI{
					app.Div().
						Class("grid grid-cols-2 gap-4").
						Body(
							h.renderStat("Components", "15+", "text-blue-400"),
							h.renderStat("Pages", "3", "text-green-400"),
							h.renderStat("Layouts", "2", "text-purple-400"),
							h.renderStat("Utils", "5+", "text-yellow-400"),
						),
				},
			},

			// Tech Stack Card
			&components.Card{
				Title:   "Tech Stack 🚀",
				Padding: "lg",
				Shadow:  true,
				Children: []app.UI{
					app.Div().
						Class("flex flex-wrap gap-2").
						Body(
							h.renderBadge("Go", "bg-blue-600"),
							h.renderBadge("WebAssembly", "bg-purple-600"),
							h.renderBadge("Tailwind CSS", "bg-cyan-600"),
						),
				},
			},

			// Call to Action Card
			&components.Card{
				Title:   "Start Building 🛠️",
				Padding: "lg",
				Shadow:  true,
				Children: []app.UI{
					app.P().
						Class("text-gray-300 mb-4").
						Text("Ready to build your next project? Check out the form example to see components in action."),
					app.Div().
						Class("flex gap-2").
						Body(
							&components.Button{
								Text:    "View Form",
								Variant: "primary",
								OnClick: func() {
									app.Window().Get("location").Set("href", "/form")
								},
							},
							&components.Button{
								Text:    "GitHub",
								Variant: "secondary",
								OnClick: func() {
									app.Window().Get("open").Invoke("https://github.com/andinianst93/go-webassembly-template")
								},
							},
						),
				},
			},
		)
}

func (h *Home) renderStat(label, value, colorClass string) app.UI {
	return app.Div().
		Class("text-center").
		Body(
			app.P().
				Class("text-2xl font-bold "+colorClass).
				Text(value),
			app.P().
				Class("text-gray-400 text-sm mt-1").
				Text(label),
		)
}

func (h *Home) renderBadge(text, bgClass string) app.UI {
	return app.Span().
		Class("px-3 py-1 rounded-full text-white text-sm font-medium " + bgClass).
		Text(text)
}

package pages

import (
	"github.com/andinianst93/go-app/internal/components"
	"github.com/andinianst93/go-app/internal/layouts"
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// NotFound is the 404 error page component
type NotFound struct {
	app.Compo
}

func (n *NotFound) Render() app.UI {
	return &layouts.Container{
		MaxWidth: "md",
		Content: &components.Card{
			Padding: "lg",
			Shadow:  true,
			Children: []app.UI{
				app.Div().
					Class("text-center").
					Body(
						// 404 Icon/Number
						app.Div().
							Class("mb-6").
							Body(
								app.H1().
									Class("text-8xl font-bold text-blue-400 mb-2").
									Text("404"),
								app.Div().
									Class("text-6xl mb-4").
									Text("🔍"),
							),

						// Error Message
						app.H2().
							Class("text-2xl font-bold text-white mb-2").
							Text("Page Not Found"),
						app.P().
							Class("text-gray-400 mb-8").
							Text("Sorry, the page you're looking for doesn't exist or has been moved."),

						// Action Buttons
						app.Div().
							Class("flex flex-col sm:flex-row gap-3 justify-center").
							Body(
								&components.Button{
									Text:    "Go to Home",
									Variant: "primary",
									Size:    "lg",
									OnClick: func() {
										app.Window().Get("location").Set("href", "/")
									},
								},
								&components.Button{
									Text:    "Go Back",
									Variant: "secondary",
									Size:    "lg",
									OnClick: func() {
										app.Window().Get("history").Call("back")
									},
								},
							),

						// Helpful Links
						app.Div().
							Class("mt-8 pt-8 border-t border-gray-700").
							Body(
								app.P().
									Class("text-gray-400 text-sm mb-4").
									Text("Here are some helpful links:"),
								app.Div().
									Class("flex flex-wrap gap-4 justify-center").
									Body(
										app.A().
											Href("/").
											Class("text-blue-400 hover:text-blue-300 text-sm underline").
											Text("Home"),
										app.A().
											Href("/form").
											Class("text-blue-400 hover:text-blue-300 text-sm underline").
											Text("Contact Form"),
										app.A().
											Href("/about").
											Class("text-blue-400 hover:text-blue-300 text-sm underline").
											Text("About"),
									),
							),
					),
			},
		},
	}
}

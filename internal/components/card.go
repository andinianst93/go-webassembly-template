package components

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Card is a reusable card component with Tailwind styling
type Card struct {
	app.Compo

	// Props
	Title       string
	Subtitle    string
	Header      app.UI
	Footer      app.UI
	Children    []app.UI
	Padding     string // sm, md, lg
	Hoverable   bool
	BorderColor string
	Shadow      bool
}

func (c *Card) Render() app.UI {
	// Base classes
	baseClasses := "bg-gray-800 rounded-lg border border-gray-700"

	// Padding variants
	paddingClasses := ""
	switch c.Padding {
	case "sm":
		paddingClasses = "p-4"
	case "lg":
		paddingClasses = "p-8"
	default: // md
		paddingClasses = "p-6"
	}

	// Hoverable
	hoverClasses := ""
	if c.Hoverable {
		hoverClasses = "hover:border-gray-600 transition cursor-pointer"
	}

	// Shadow
	shadowClasses := ""
	if c.Shadow {
		shadowClasses = "shadow-xl"
	}

	// Border color override
	borderClasses := ""
	if c.BorderColor != "" {
		borderClasses = "border-" + c.BorderColor
	}

	// Combine classes
	cardClasses := baseClasses + " " + shadowClasses + " " + hoverClasses
	if borderClasses != "" {
		cardClasses += " " + borderClasses
	}

	return app.Div().
		Class(cardClasses).
		Body(
			// Custom Header
			app.If(c.Header != nil, func() app.UI {
				return app.Div().
					Class("border-b border-gray-700 " + paddingClasses).
					Body(c.Header)
			}),

			// Title and Subtitle
			app.If(c.Title != "" || c.Subtitle != "", func() app.UI {
				return app.Div().
					Class("border-b border-gray-700 "+paddingClasses).
					Body(
						app.If(c.Title != "", func() app.UI {
							return app.H3().
								Class("text-xl font-bold text-white").
								Text(c.Title)
						}),
						app.If(c.Subtitle != "", func() app.UI {
							return app.P().
								Class("text-gray-400 text-sm mt-1").
								Text(c.Subtitle)
						}),
					)
			}),

			// Body/Children
			app.If(len(c.Children) > 0, func() app.UI {
				return app.Div().
					Class(paddingClasses).
					Body(c.Children...)
			}),

			// Footer
			app.If(c.Footer != nil, func() app.UI {
				return app.Div().
					Class("border-t border-gray-700 " + paddingClasses).
					Body(c.Footer)
			}),
		)
}

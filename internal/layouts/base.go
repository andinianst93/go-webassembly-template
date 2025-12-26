package layouts

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Base is the main layout wrapper with navbar
type Base struct {
	app.Compo

	// Props
	Title    string
	Content  app.UI
	ShowNav  bool
	NavItems []NavItem
}

type NavItem struct {
	Label  string
	Path   string
	Icon   string
	Active bool
}

func (b *Base) Render() app.UI {
	return app.Div().
		Class("min-h-screen bg-gradient-to-br from-gray-900 to-gray-800").
		Body(
			// Navbar
			app.If(b.ShowNav, func() app.UI {
				return b.renderNavbar()
			}),

			// Main Content
			app.Main().
				Class("container mx-auto px-4 py-8").
				Body(
					app.If(b.Title != "", func() app.UI {
						return app.H1().
							Class("text-3xl font-bold text-white mb-6").
							Text(b.Title)
					}),
					b.Content,
				),
		)
}

func (b *Base) renderNavbar() app.UI {
	return app.Nav().
		Class("bg-gray-900 border-b border-gray-700").
		Body(
			app.Div().
				Class("container mx-auto px-4").
				Body(
					app.Div().
						Class("flex items-center justify-between h-16").
						Body(
							// Logo/Brand
							app.Div().
								Class("flex items-center").
								Body(
									app.A().
										Href("/").
										Class("text-2xl font-bold text-white hover:text-blue-400 transition").
										Text("Go App"),
								),

							// Nav Links
							app.If(len(b.NavItems) > 0, func() app.UI {
								return app.Div().
									Class("hidden md:flex space-x-4").
									Body(b.renderNavItems()...)
							}),

							// Mobile Menu Button
							app.Button().
								Class("md:hidden text-gray-300 hover:text-white focus:outline-none").
								Body(
									app.Raw(`<svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
										<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"></path>
									</svg>`),
								),
						),
				),
		)
}

func (b *Base) renderNavItems() []app.UI {
	items := make([]app.UI, 0, len(b.NavItems))

	for _, item := range b.NavItems {
		activeClass := ""
		if item.Active {
			activeClass = "text-blue-400 border-b-2 border-blue-400"
		} else {
			activeClass = "text-gray-300 hover:text-white"
		}

		items = append(items, app.A().
			Href(item.Path).
			Class("px-3 py-2 rounded-md text-sm font-medium transition "+activeClass).
			Body(
				app.If(item.Icon != "", func() app.UI {
					return app.Span().Class("mr-2").Text(item.Icon)
				}),
				app.Text(item.Label),
			),
		)
	}

	return items
}

// Container is a simple centered container layout
type Container struct {
	app.Compo

	// Props
	Content  app.UI
	MaxWidth string // sm, md, lg, xl, 2xl
}

func (c *Container) Render() app.UI {
	maxWidthClass := ""
	switch c.MaxWidth {
	case "sm":
		maxWidthClass = "max-w-sm"
	case "md":
		maxWidthClass = "max-w-md"
	case "lg":
		maxWidthClass = "max-w-lg"
	case "xl":
		maxWidthClass = "max-w-xl"
	case "2xl":
		maxWidthClass = "max-w-2xl"
	default:
		maxWidthClass = "max-w-7xl"
	}

	return app.Div().
		Class("min-h-screen bg-gradient-to-br from-gray-900 to-gray-800 flex items-center justify-center p-4").
		Body(
			app.Div().
				Class("w-full " + maxWidthClass).
				Body(c.Content),
		)
}

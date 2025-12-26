package components

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Button is a reusable button component with Tailwind styling
type Button struct {
	app.Compo

	// Props
	Text      string
	Type      string // button, submit, reset
	Variant   string // primary, secondary, danger, success, outline
	Size      string // sm, md, lg
	Disabled  bool
	Loading   bool
	FullWidth bool
	Icon      app.UI

	// Events
	OnClick func()
}

func (b *Button) Render() app.UI {
	buttonType := b.Type
	if buttonType == "" {
		buttonType = "button"
	}

	// Base classes
	baseClasses := "inline-flex items-center justify-center font-medium rounded-lg transition focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-offset-gray-900 cursor-pointer"

	// Size variants
	sizeClasses := ""
	switch b.Size {
	case "sm":
		sizeClasses = "px-3 py-1.5 text-sm"
	case "lg":
		sizeClasses = "px-8 py-3 text-lg"
	default: // md
		sizeClasses = "px-6 py-2 text-base"
	}

	// Color variants
	variantClasses := ""
	switch b.Variant {
	case "secondary":
		variantClasses = "bg-gray-700 text-white border border-gray-600 hover:bg-gray-600 focus:ring-gray-500"
	case "danger":
		variantClasses = "bg-red-600 text-white hover:bg-red-700 focus:ring-red-500"
	case "success":
		variantClasses = "bg-green-600 text-white hover:bg-green-700 focus:ring-green-500"
	case "outline":
		variantClasses = "bg-transparent text-blue-500 border border-blue-500 hover:bg-blue-500 hover:text-white focus:ring-blue-500"
	default: // primary
		variantClasses = "bg-blue-600 text-white hover:bg-blue-700 focus:ring-blue-500"
	}

	// State classes
	stateClasses := ""
	if b.Disabled || b.Loading {
		stateClasses = "opacity-50 cursor-not-allowed"
	}

	// Full width
	widthClasses := ""
	if b.FullWidth {
		widthClasses = "w-full"
	}

	// Combine all classes
	buttonClasses := baseClasses + " " + sizeClasses + " " + variantClasses + " " + stateClasses + " " + widthClasses

	// Button text
	text := b.Text
	if b.Loading {
		text = "Loading..."
	}

	return app.Button().
		Class(buttonClasses).
		Type(buttonType).
		Disabled(b.Disabled || b.Loading).
		OnClick(func(ctx app.Context, e app.Event) {
			if b.OnClick != nil && !b.Disabled && !b.Loading {
				b.OnClick()
			}
		}).
		Body(
			// Icon
			app.If(b.Icon != nil && !b.Loading, func() app.UI {
				return app.Span().
					Class("mr-2").
					Body(b.Icon)
			}),

			// Loading spinner
			app.If(b.Loading, func() app.UI {
				return app.Span().
					Class("mr-2").
					Body(
						app.Raw(`<svg class="animate-spin h-5 w-5 inline" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
							<circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
							<path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
						</svg>`),
					)
			}),

			// Text
			app.Text(text),
		)
}

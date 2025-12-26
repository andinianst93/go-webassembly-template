package components

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Input is a reusable input component with Tailwind styling
type Input struct {
	app.Compo

	// Props
	Label       string
	Type        string
	Placeholder string
	Value       string
	Required    bool
	Disabled    bool
	Error       string
	ID          string
	Name        string

	// Events
	OnChange func(value string)
	OnBlur   func()
	OnFocus  func()
}

func (i *Input) Render() app.UI {
	inputType := i.Type
	if inputType == "" {
		inputType = "text"
	}

	inputID := i.ID
	if inputID == "" && i.Name != "" {
		inputID = i.Name
	}

	// Base classes
	inputClasses := "w-full px-4 py-2 bg-gray-700 border rounded-lg text-white placeholder-gray-400 transition focus:outline-none focus:ring-2"

	// Add border color based on error state
	if i.Error != "" {
		inputClasses += " border-red-500 focus:border-red-500 focus:ring-red-500"
	} else {
		inputClasses += " border-gray-600 focus:border-blue-500 focus:ring-blue-500"
	}

	// Disabled state
	if i.Disabled {
		inputClasses += " opacity-50 cursor-not-allowed"
	}

	return app.Div().
		Class("mb-4").
		Body(
			// Label
			app.If(i.Label != "", func() app.UI {
				return app.Label().
					For(inputID).
					Class("block text-gray-300 text-sm font-medium mb-2").
					Body(
						app.Text(i.Label),
						app.If(i.Required, func() app.UI {
							return app.Span().
								Class("text-red-500 ml-1").
								Text("*")
						}),
					)
			}),

			// Input field
			app.Input().
				ID(inputID).
				Name(i.Name).
				Class(inputClasses).
				Type(inputType).
				Placeholder(i.Placeholder).
				Value(i.Value).
				Required(i.Required).
				Disabled(i.Disabled).
				OnChange(func(ctx app.Context, e app.Event) {
					if i.OnChange != nil {
						value := ctx.JSSrc().Get("value").String()
						i.OnChange(value)
					}
				}).
				OnBlur(func(ctx app.Context, e app.Event) {
					if i.OnBlur != nil {
						i.OnBlur()
					}
				}).
				OnFocus(func(ctx app.Context, e app.Event) {
					if i.OnFocus != nil {
						i.OnFocus()
					}
				}),

			// Error message
			app.If(i.Error != "", func() app.UI {
				return app.P().
					Class("text-red-500 text-sm mt-1").
					Text(i.Error)
			}),
		)
}

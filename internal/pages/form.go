package pages

import (
	"github.com/andinianst93/go-app/internal/components"
	"github.com/andinianst93/go-app/internal/layouts"
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// FormPage is the contact form page component
type FormPage struct {
	app.Compo

	// Form fields
	name    string
	email   string
	message string

	// Validation errors
	nameError    string
	emailError   string
	messageError string

	// State
	loading   bool
	submitted bool
}

func (f *FormPage) Render() app.UI {
	return &layouts.Base{
		Title:   "Contact Form",
		ShowNav: true,
		NavItems: []layouts.NavItem{
			{Label: "Home", Path: "/", Active: false},
			{Label: "Form", Path: "/form", Active: true},
			{Label: "About", Path: "/about", Active: false},
		},
		Content: f.renderContent(),
	}
}

func (f *FormPage) renderContent() app.UI {
	return app.Div().
		Class("max-w-2xl mx-auto").
		Body(
			&components.Card{
				Title:    "Get in Touch",
				Subtitle: "Fill out the form below and we'll get back to you soon.",
				Padding:  "lg",
				Shadow:   true,
				Children: []app.UI{
					// Success Message
					app.If(f.submitted, func() app.UI {
						return app.Div().
							Class("mb-6 p-4 bg-green-900 border border-green-700 rounded-lg").
							Body(
								app.Div().
									Class("flex items-center").
									Body(
										app.Span().
											Class("text-green-400 text-xl mr-2").
											Text("✓"),
										app.P().
											Class("text-green-200 font-medium").
											Text("Message sent successfully!"),
									),
								app.P().
									Class("text-green-300 text-sm mt-2").
									Text("We'll get back to you as soon as possible."),
							)
					}),

					// Name Input
					&components.Input{
						Label:       "Full Name",
						Type:        "text",
						Placeholder: "John Doe",
						Value:       f.name,
						Required:    true,
						Error:       f.nameError,
						Name:        "name",
						OnChange: func(value string) {
							f.name = value
							f.nameError = ""
							f.submitted = false
						},
					},

					// Email Input
					&components.Input{
						Label:       "Email Address",
						Type:        "email",
						Placeholder: "john@example.com",
						Value:       f.email,
						Required:    true,
						Error:       f.emailError,
						Name:        "email",
						OnChange: func(value string) {
							f.email = value
							f.emailError = ""
							f.submitted = false
						},
					},

					// Message Textarea
					f.renderTextarea(),

					// Form Actions
					app.Div().
						Class("flex gap-3 mt-6").
						Body(
							&components.Button{
								Text:      "Send Message",
								Variant:   "primary",
								Loading:   f.loading,
								FullWidth: false,
								OnClick: func() {
									f.handleSubmit()
								},
							},
							&components.Button{
								Text:     "Clear",
								Variant:  "secondary",
								Disabled: f.loading,
								OnClick: func() {
									f.clearForm()
								},
							},
						),

					// Form Data Preview (for demo)
					app.If(f.name != "" || f.email != "" || f.message != "", func() app.UI {
						return app.Div().
							Class("mt-6 p-4 bg-gray-700 rounded-lg border border-gray-600").
							Body(
								app.P().
									Class("text-gray-300 text-sm font-medium mb-2").
									Text("Form Preview:"),
								app.If(f.name != "", func() app.UI {
									return app.P().
										Class("text-gray-400 text-sm").
										Text("Name: " + f.name)
								}),
								app.If(f.email != "", func() app.UI {
									return app.P().
										Class("text-gray-400 text-sm").
										Text("Email: " + f.email)
								}),
								app.If(f.message != "", func() app.UI {
									return app.P().
										Class("text-gray-400 text-sm").
										Text("Message: " + f.message)
								}),
							)
					}),
				},
			},

			// Info Cards
			app.Div().
				Class("grid grid-cols-1 md:grid-cols-3 gap-4 mt-6").
				Body(
					f.renderInfoCard("📧", "Email", "xxxx@qq.com"),
					f.renderInfoCard("📱", "Phone", "+86 (111) 123-4567"),
					f.renderInfoCard("📍", "Location", "Chengdu, China"),
				),
		)
}

func (f *FormPage) renderTextarea() app.UI {
	textareaClasses := "w-full px-4 py-2 bg-gray-700 border rounded-lg text-white placeholder-gray-400 transition focus:outline-none focus:ring-2 resize-none"

	if f.messageError != "" {
		textareaClasses += " border-red-500 focus:border-red-500 focus:ring-red-500"
	} else {
		textareaClasses += " border-gray-600 focus:border-blue-500 focus:ring-blue-500"
	}

	return app.Div().
		Class("mb-4").
		Body(
			app.Label().
				For("message").
				Class("block text-gray-300 text-sm font-medium mb-2").
				Body(
					app.Text("Message"),
					app.Span().
						Class("text-red-500 ml-1").
						Text("*"),
				),
			app.Textarea().
				ID("message").
				Name("message").
				Class(textareaClasses).
				Placeholder("Type your message here...").
				Text(f.message).
				Rows(5).
				OnChange(func(ctx app.Context, e app.Event) {
					f.message = ctx.JSSrc().Get("value").String()
					f.messageError = ""
					f.submitted = false
				}),
			app.If(f.messageError != "", func() app.UI {
				return app.P().
					Class("text-red-500 text-sm mt-1").
					Text(f.messageError)
			}),
		)
}

func (f *FormPage) renderInfoCard(icon, title, info string) app.UI {
	return &components.Card{
		Padding: "md",
		Shadow:  false,
		Children: []app.UI{
			app.Div().
				Class("text-center").
				Body(
					app.P().
						Class("text-3xl mb-2").
						Text(icon),
					app.P().
						Class("text-white font-medium text-sm").
						Text(title),
					app.P().
						Class("text-gray-400 text-xs mt-1").
						Text(info),
				),
		},
	}
}

func (f *FormPage) handleSubmit() {
	// Reset errors
	f.nameError = ""
	f.emailError = ""
	f.messageError = ""

	// Validate
	valid := true

	if f.name == "" {
		f.nameError = "Name is required"
		valid = false
	} else if len(f.name) < 2 {
		f.nameError = "Name must be at least 2 characters"
		valid = false
	}

	if f.email == "" {
		f.emailError = "Email is required"
		valid = false
	} else if !f.isValidEmail(f.email) {
		f.emailError = "Please enter a valid email address"
		valid = false
	}

	if f.message == "" {
		f.messageError = "Message is required"
		valid = false
	} else if len(f.message) < 10 {
		f.messageError = "Message must be at least 10 characters"
		valid = false
	}

	if !valid {
		return
	}

	// Simulate API call
	f.loading = true

	go func() {
		// Simulate network delay
		// time.Sleep(1 * time.Second)

		// Update state after async operation
		f.loading = false
		f.submitted = true

		// Log form data (in real app, send to server)
		app.Log("Form submitted:", f.name, f.email, f.message)

		// Clear form after successful submission
		// Uncomment if you want to clear after submit
		// f.clearForm()
	}()
}

func (f *FormPage) clearForm() {
	f.name = ""
	f.email = ""
	f.message = ""
	f.nameError = ""
	f.emailError = ""
	f.messageError = ""
	f.submitted = false
}

func (f *FormPage) isValidEmail(email string) bool {
	// Simple email validation
	if len(email) < 3 {
		return false
	}

	hasAt := false
	hasDot := false

	for i, char := range email {
		if char == '@' {
			if i == 0 || i == len(email)-1 {
				return false
			}
			hasAt = true
		}
		if char == '.' && hasAt {
			if i == len(email)-1 {
				return false
			}
			hasDot = true
		}
	}

	return hasAt && hasDot
}

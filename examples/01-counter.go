package examples

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// Counter is a simple counter component demonstrating state management
// This is Example 1 from the tutorial
type Counter struct {
	app.Compo
	count int
}

func (c *Counter) Render() app.UI {
	return app.Div().
		Class("max-w-md mx-auto mt-8 p-6 bg-gray-800 rounded-lg shadow-xl border border-gray-700").
		Body(
			app.H2().
				Class("text-2xl font-bold text-white mb-4").
				Text("Counter Example"),

			app.P().
				Class("text-gray-300 mb-4").
				Text("This demonstrates basic state management in go-app."),

			// Display count
			app.Div().
				Class("text-center mb-6").
				Body(
					app.P().
						Class("text-gray-400 text-sm mb-2").
						Text("Current Count:"),
					app.P().
						Class("text-5xl font-bold text-blue-400").
						Textf("%d", c.count),
				),

			// Buttons
			app.Div().
				Class("flex gap-2 justify-center").
				Body(
					app.Button().
						Class("px-6 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition").
						Text("Decrement").
						OnClick(c.decrement),

					app.Button().
						Class("px-6 py-2 bg-gray-600 text-white rounded-lg hover:bg-gray-700 transition").
						Text("Reset").
						OnClick(c.reset),

					app.Button().
						Class("px-6 py-2 bg-green-600 text-white rounded-lg hover:bg-green-700 transition").
						Text("Increment").
						OnClick(c.increment),
				),

			// Info box
			app.Div().
				Class("mt-6 p-4 bg-blue-900 border border-blue-700 rounded-lg").
				Body(
					app.P().
						Class("text-blue-200 text-sm").
						Text("💡 Tip: The count is stored in component state. When you click a button, the state updates and the component automatically re-renders."),
				),
		)
}

func (c *Counter) increment(ctx app.Context, e app.Event) {
	c.count++
	app.Log("Count incremented to:", c.count)
}

func (c *Counter) decrement(ctx app.Context, e app.Event) {
	c.count--
	app.Log("Count decremented to:", c.count)
}

func (c *Counter) reset(ctx app.Context, e app.Event) {
	c.count = 0
	app.Log("Count reset to 0")
}

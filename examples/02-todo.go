package examples

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// TodoList demonstrates state management with arrays and CRUD operations
// This is Example 2 from the tutorial
type TodoList struct {
	app.Compo
	todos     []Todo
	inputText string
	nextID    int
}

type Todo struct {
	ID        int
	Text      string
	Completed bool
}

func (t *TodoList) Render() app.UI {
	return app.Div().
		Class("max-w-2xl mx-auto mt-8 p-6 bg-gray-800 rounded-lg shadow-xl border border-gray-700").
		Body(
			// Header
			app.H2().
				Class("text-2xl font-bold text-white mb-2").
				Text("Todo List Example"),
			app.P().
				Class("text-gray-300 mb-6").
				Text("This demonstrates array state management and CRUD operations."),

			// Input form
			app.Div().
				Class("flex gap-2 mb-6").
				Body(
					app.Input().
						Class("flex-1 px-4 py-2 bg-gray-700 border border-gray-600 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500").
						Type("text").
						Placeholder("What needs to be done?").
						Value(t.inputText).
						OnChange(t.handleInputChange).
						OnKeyPress(t.handleKeyPress),

					app.Button().
						Class("px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition disabled:opacity-50 disabled:cursor-not-allowed").
						Text("Add").
						Disabled(t.inputText == "").
						OnClick(t.addTodo),
				),

			// Todo list
			app.If(len(t.todos) == 0, func() app.UI {
				return app.Div().
					Class("text-center py-12 text-gray-400").
					Body(
						app.P().
							Class("text-5xl mb-4").
							Text("📝"),
						app.P().Text("No todos yet. Add one above!"),
					)
			}),

			app.If(len(t.todos) > 0, func() app.UI {
				return app.Div().Body(
					// Stats
					app.Div().
						Class("flex justify-between text-sm text-gray-400 mb-4").
						Body(
							app.Span().Textf("Total: %d", len(t.todos)),
							app.Span().Textf("Completed: %d", t.getCompletedCount()),
							app.Span().Textf("Active: %d", len(t.todos)-t.getCompletedCount()),
						),

					// Todo items
					app.Ul().
						Class("space-y-2").
						Body(t.renderTodos()...),

					// Clear completed button
					app.If(t.getCompletedCount() > 0, func() app.UI {
						return app.Button().
							Class("mt-4 px-4 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700 transition text-sm").
							Text("Clear Completed").
							OnClick(t.clearCompleted)
					}),
				)
			}),

			// Info box
			app.Div().
				Class("mt-6 p-4 bg-blue-900 border border-blue-700 rounded-lg").
				Body(
					app.P().
						Class("text-blue-200 text-sm").
						Text("💡 Tip: This demonstrates managing an array of items in component state. Try adding, completing, and deleting todos!"),
				),
		)
}

func (t *TodoList) renderTodos() []app.UI {
	items := make([]app.UI, len(t.todos))

	for i, todo := range t.todos {
		todo := todo // Capture loop variable
		index := i

		items[i] = app.Li().
			Class("flex items-center gap-3 p-3 bg-gray-700 rounded-lg border border-gray-600 hover:border-gray-500 transition").
			Body(
				// Checkbox
				app.Input().
					Class("w-5 h-5 text-blue-600 bg-gray-600 border-gray-500 rounded focus:ring-2 focus:ring-blue-500 cursor-pointer").
					Type("checkbox").
					Checked(todo.Completed).
					OnChange(func(ctx app.Context, e app.Event) {
						t.toggleTodo(index)
					}),

				// Text
				app.Span().
					Class(func() string {
						if todo.Completed {
							return "flex-1 text-gray-400 line-through"
						}
						return "flex-1 text-white"
					}()).
					Text(todo.Text),

				// Delete button
				app.Button().
					Class("px-3 py-1 bg-red-600 text-white rounded hover:bg-red-700 transition text-sm").
					Text("Delete").
					OnClick(func(ctx app.Context, e app.Event) {
						t.deleteTodo(index)
					}),
			)
	}

	return items
}

func (t *TodoList) handleInputChange(ctx app.Context, e app.Event) {
	t.inputText = ctx.JSSrc().Get("value").String()
}

func (t *TodoList) handleKeyPress(ctx app.Context, e app.Event) {
	if e.Get("key").String() == "Enter" && t.inputText != "" {
		t.addTodoAction()
	}
}

func (t *TodoList) addTodo(ctx app.Context, e app.Event) {
	t.addTodoAction()
}

func (t *TodoList) addTodoAction() {
	if t.inputText == "" {
		return
	}

	newTodo := Todo{
		ID:        t.nextID,
		Text:      t.inputText,
		Completed: false,
	}

	t.todos = append(t.todos, newTodo)
	t.nextID++
	t.inputText = ""

	app.Log("Todo added:", newTodo.Text)
}

func (t *TodoList) toggleTodo(index int) {
	if index >= 0 && index < len(t.todos) {
		t.todos[index].Completed = !t.todos[index].Completed
		app.Log("Todo toggled:", t.todos[index].Text, "Completed:", t.todos[index].Completed)
	}
}

func (t *TodoList) deleteTodo(index int) {
	if index >= 0 && index < len(t.todos) {
		deletedText := t.todos[index].Text
		t.todos = append(t.todos[:index], t.todos[index+1:]...)
		app.Log("Todo deleted:", deletedText)
	}
}

func (t *TodoList) clearCompleted(ctx app.Context, e app.Event) {
	newTodos := []Todo{}
	for _, todo := range t.todos {
		if !todo.Completed {
			newTodos = append(newTodos, todo)
		}
	}
	t.todos = newTodos
	app.Log("Completed todos cleared")
}

func (t *TodoList) getCompletedCount() int {
	count := 0
	for _, todo := range t.todos {
		if todo.Completed {
			count++
		}
	}
	return count
}

# Go-App Examples

This directory contains practical examples demonstrating various features of the go-app framework. Each example is self-contained and focuses on specific concepts.

## 📚 Available Examples

### 01 - Counter
**File**: `01-counter.go`  
**Concepts**: Basic state management, event handlers, component rendering

A simple counter demonstrating:
- State management with struct fields
- Event handlers (onClick)
- Component re-rendering
- Tailwind CSS styling

**Key Learning**:
- How to define component state
- How to handle button clicks
- How components automatically re-render when state changes

---

### 02 - Todo List
**File**: `02-todo.go`  
**Concepts**: Array state management, CRUD operations, conditional rendering

A todo list application demonstrating:
- Managing arrays in state
- Adding/deleting items
- Toggling item status
- Conditional rendering with `app.If()`
- Key props for list items

**Key Learning**:
- How to work with arrays in state
- CRUD operations (Create, Read, Update, Delete)
- Rendering lists efficiently with keys
- Conditional UI based on state

---

## 🚀 How to Use These Examples

### Method 1: Create a Test Page

1. Create a new page in `internal/pages/examples.go`:

```go
package pages

import (
    "github.com/andinianst93/go-app/examples"
    "github.com/andinianst93/go-app/internal/layouts"
    "github.com/maxence-charriere/go-app/v10/pkg/app"
)

type Examples struct {
    app.Compo
}

func (e *Examples) Render() app.UI {
    return &layouts.Base{
        Title:   "Examples",
        ShowNav: true,
        NavItems: []layouts.NavItem{
            {Label: "Home", Path: "/", Active: false},
            {Label: "Examples", Path: "/examples", Active: true},
        },
        Content: app.Div().
            Class("space-y-8").
            Body(
                // Counter Example
                &examples.Counter{},
                
                // Todo Example
                &examples.TodoList{},
            ),
    }
}
```

2. Add route in `internal/router/routes.go`:

```go
app.Route("/examples", func() app.Composer {
    return &pages.Examples{}
})
```

3. Build and run:

```bash
make build
make run
```

4. Visit `http://localhost:8080/examples`

---

### Method 2: Integrate into Existing Pages

You can also use these examples as components in your existing pages:

```go
import "github.com/andinianst93/go-app/examples"

// In your page's Render() method:
&examples.Counter{}
```

---

## 📖 Learning Path

We recommend going through the examples in order:

1. **Start with Counter** - Learn the basics of state and events
2. **Move to Todo List** - Understand array management and CRUD
3. **Read the Tutorial** - Check `TUTORIAL.md` for comprehensive guide

---

## 🎯 Challenge Yourself

After understanding each example, try these challenges:

### Counter Challenges
- [ ] Add a "Step" input to increment/decrement by custom amounts
- [ ] Add min/max limits for the counter
- [ ] Show history of all count changes
- [ ] Add animation when count changes

### Todo Challenges
- [ ] Add edit functionality for todo text
- [ ] Add priority levels (high, medium, low)
- [ ] Add due dates
- [ ] Add filter buttons (All, Active, Completed)
- [ ] Add search/filter functionality
- [ ] Persist todos to localStorage
- [ ] Add drag-and-drop reordering

---

## 💡 Tips for Learning

### Understanding Component Structure

Every go-app component follows this pattern:

```go
type MyComponent struct {
    app.Compo          // Always embed this
    // State fields
    count int
    text  string
}

func (c *MyComponent) Render() app.UI {
    // Return UI
    return app.Div().Body(...)
}
```

### State Management Rules

1. **State = Struct Fields**: Any field in your component struct is state
2. **Updates Trigger Re-renders**: Changing state in an event handler triggers re-render
3. **Immutability Not Required**: Unlike React, you can mutate state directly

```go
// This is fine in go-app!
c.count++
c.todos = append(c.todos, newTodo)
```

### Event Handler Signature

All event handlers use this signature:

```go
func (c *Component) handler(ctx app.Context, e app.Event) {
    // Access event data
    value := ctx.JSSrc().Get("value").String()
    
    // Update state
    c.someField = value
    
    // Component re-renders automatically
}
```

### Getting Values from Events

```go
// Input value
value := ctx.JSSrc().Get("value").String()

// Checkbox checked
checked := ctx.JSSrc().Get("checked").Bool()

// Number value
num := ctx.JSSrc().Get("value").Int()

// Prevent default behavior
e.PreventDefault()
```

---

## 🔍 Common Patterns

### Conditional Rendering

```go
app.If(condition, func() app.UI {
    return app.Div().Text("Shown when true")
})

// With else
app.If(condition, func() app.UI {
    return app.Div().Text("True")
}).Else(func() app.UI {
    return app.Div().Text("False")
})
```

### Rendering Lists

```go
items := make([]app.UI, len(data))
for i, item := range data {
    items[i] = app.Li().Text(item.Name)
}
return app.Ul().Body(items...)
```

**Note**: Unlike React, go-app doesn't require explicit keys for list items. The framework handles DOM updates efficiently without them.

### Form Inputs

```go
app.Input().
    Type("text").
    Value(c.inputValue).
    Placeholder("Enter text...").
    OnChange(func(ctx app.Context, e app.Event) {
        c.inputValue = ctx.JSSrc().Get("value").String()
    })
```

---

## 📚 Next Steps

1. **Complete the Tutorial**: Read `TUTORIAL.md` for comprehensive coverage
2. **Build Your Own**: Try building something from scratch
3. **Check the Docs**: Visit [go-app.dev](https://go-app.dev) for full documentation
4. **Join the Community**: Get help and share your projects

---

## 🐛 Troubleshooting

### Example Not Showing

Make sure you:
1. Added the route in `router/routes.go`
2. Rebuilt the project: `make build`
3. Restarted the server: `make run`

### CSS Not Applying

1. Rebuild CSS: `npm run build:css`
2. Check that Tailwind is scanning the examples directory
3. Verify `web/output.css` exists and has content

### State Not Updating

1. Make sure you're updating the state in an event handler
2. Component should re-render automatically after event handlers
3. Check browser console for any errors

---

## 🤝 Contributing

Have a great example to add? Create a new file following the pattern:

```
XX-example-name.go
```

Include:
- Clear comments explaining concepts
- Inline documentation
- Error handling
- Tailwind styling
- Info boxes with tips

---

**Happy Learning! 🚀**

For questions or issues, check:
- Main README: `../README.md`
- Tutorial: `../TUTORIAL.md`
- Documentation: https://go-app.dev
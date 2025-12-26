# Quick Start Guide

Get up and running with Go-App in 5 minutes! 🚀

## Prerequisites

- Go 1.21+ installed
- Node.js 18+ installed
- Basic Go knowledge

## Installation

```bash
# 1. Clone this repository
git clone <your-repo-url>
cd go-app

# 2. Install dependencies
npm install
go mod download

# 3. Build CSS
npm run build:css

# 4. Build and run
make build
make run
```

Visit `http://localhost:8080` - You should see your app running! 🎉

## Your First Component

Let's create a simple greeting component.

### Step 1: Create the Component

Create `internal/components/greeting.go`:

```go
package components

import "github.com/maxence-charriere/go-app/v10/pkg/app"

type Greeting struct {
    app.Compo
    Name string
}

func (g *Greeting) Render() app.UI {
    return app.Div().
        Class("p-6 bg-blue-600 text-white rounded-lg").
        Body(
            app.H2().
                Class("text-2xl font-bold mb-2").
                Textf("Hello, %s!", g.Name),
            app.P().Text("Welcome to Go-App!"),
        )
}
```

### Step 2: Use It in a Page

Update `internal/pages/home.go` to include your component:

```go
import "github.com/andinianst93/go-app/internal/components"

// In the renderContent() method, add:
&components.Greeting{
    Name: "World",
}
```

### Step 3: Rebuild and See It

```bash
make build
make run
```

Refresh your browser - you'll see your greeting! 🎊

## Add a New Page

### Step 1: Create Page Component

Create `internal/pages/playground.go`:

```go
package pages

import (
    "github.com/andinianst93/go-app/internal/layouts"
    "github.com/maxence-charriere/go-app/v10/pkg/app"
)

type Playground struct {
    app.Compo
    counter int
}

func (p *Playground) Render() app.UI {
    return &layouts.Base{
        Title:   "Playground",
        ShowNav: true,
        NavItems: []layouts.NavItem{
            {Label: "Home", Path: "/", Active: false},
            {Label: "Playground", Path: "/playground", Active: true},
        },
        Content: app.Div().
            Class("text-center").
            Body(
                app.H2().
                    Class("text-3xl font-bold text-white mb-4").
                    Text("Playground"),
                
                app.P().
                    Class("text-5xl font-bold text-blue-400 mb-6").
                    Textf("%d", p.counter),
                
                app.Button().
                    Class("px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700").
                    Text("Click Me!").
                    OnClick(func(ctx app.Context, e app.Event) {
                        p.counter++
                    }),
            ),
    }
}
```

### Step 2: Add Route

In `internal/router/routes.go`, add:

```go
app.Route("/playground", func() app.Composer {
    return &pages.Playground{}
})
```

### Step 3: Build and Visit

```bash
make build
make run
```

Visit `http://localhost:8080/playground` 🎮

## Common Tasks

### Add a New Component

```bash
# 1. Create file in internal/components/
touch internal/components/mycomponent.go

# 2. Define component
type MyComponent struct {
    app.Compo
    // Your props
}

func (c *MyComponent) Render() app.UI {
    return app.Div().Body(...)
}

# 3. Use it anywhere
&components.MyComponent{}
```

### Work with State

```go
type Counter struct {
    app.Compo
    count int  // This is state!
}

// Update state in event handler
func (c *Counter) increment(ctx app.Context, e app.Event) {
    c.count++  // Component re-renders automatically
}
```

### Handle Form Input

```go
type Form struct {
    app.Compo
    name string
}

func (f *Form) Render() app.UI {
    return app.Input().
        Value(f.name).
        OnChange(func(ctx app.Context, e app.Event) {
            f.name = ctx.JSSrc().Get("value").String()
            // Component re-renders with new value
        })
}
```

### Add Tailwind Styles

Just use classes directly:

```go
app.Div().
    Class("bg-gray-800 p-6 rounded-lg shadow-xl border border-gray-700")
```

### Navigate Between Pages

```go
// Using link
app.A().Href("/about").Text("About")

// Programmatically
app.Button().
    OnClick(func(ctx app.Context, e app.Event) {
        app.Window().Get("location").Set("href", "/about")
    })
```

## Development Workflow

### Watch CSS Changes

In one terminal:
```bash
npm run watch:css
```

### Run the App

In another terminal:
```bash
make build
make run
```

Now when you change Tailwind classes, CSS rebuilds automatically!

### After Changing Go Code

```bash
make build
make run
```

## Project Structure

```
go-app/
├── cmd/app/main.go         # Entry point - setup routes & server
├── internal/
│   ├── components/         # Reusable UI components
│   │   ├── button.go      # Button with variants
│   │   ├── input.go       # Input with validation
│   │   └── card.go        # Card container
│   ├── pages/             # Full page components
│   │   ├── home.go        # Home page
│   │   ├── form.go        # Form example
│   │   └── about.go       # About page
│   ├── layouts/           # Page wrappers
│   │   └── base.go        # Layout with navbar
│   └── router/            # Route configuration
│       └── routes.go      # Define routes here
├── web/
│   ├── input.css          # Tailwind input
│   └── output.css         # Generated CSS
└── examples/              # Learning examples
    ├── 01-counter.go      # Counter example
    └── 02-todo.go         # Todo list example
```

## Where to Add Things

| What                | Where                              |
|---------------------|-----------------------------------|
| New page            | `internal/pages/mypage.go`        |
| Reusable component  | `internal/components/mycomp.go`   |
| Route               | `internal/router/routes.go`       |
| Helper function     | `internal/utils/helpers.go`       |
| CSS customization   | `web/input.css`                   |

## Common Commands

```bash
# Build everything
make build

# Run the app
make run

# Build CSS
npm run build:css

# Watch CSS
npm run watch:css

# Clean build artifacts
make clean

# Rebuild everything
make rebuild

# Production build
make prod-build
```

## Troubleshooting

### CSS Not Showing

```bash
npm run build:css
make build
make run
```

### Component Not Rendering

1. Check you added the route in `router/routes.go`
2. Rebuild: `make build`
3. Check browser console (F12) for errors

### State Not Updating

State updates automatically after event handlers. Make sure you're modifying state inside an event handler:

```go
// ✅ Correct
app.Button().OnClick(func(ctx app.Context, e app.Event) {
    c.count++  // Works!
})

// ❌ Wrong
c.count++  // Outside event handler - won't trigger re-render
```

### Import Errors

Make sure your `go.mod` has the correct module name:

```go
module github.com/andinianst93/go-app
```

Then import with that prefix:

```go
import "github.com/andinianst93/go-app/internal/components"
```

## Next Steps

Now that you're up and running:

1. **📖 Read the [Tutorial](TUTORIAL.md)** - Deep dive into go-app concepts
2. **📝 Try [Examples](examples/)** - Counter, Todo list, and more
3. **🛠️ Build Something** - Create your own components and pages
4. **📚 Check [README](README.md)** - Full reference and advanced topics

## Quick Reference

### Component Template

```go
package components

import "github.com/maxence-charriere/go-app/v10/pkg/app"

type MyComponent struct {
    app.Compo
    // Props/State
    title string
    count int
}

func (c *MyComponent) Render() app.UI {
    return app.Div().Body(
        app.H1().Text(c.title),
        app.P().Textf("Count: %d", c.count),
    )
}
```

### Page Template

```go
package pages

import (
    "github.com/andinianst93/go-app/internal/layouts"
    "github.com/maxence-charriere/go-app/v10/pkg/app"
)

type MyPage struct {
    app.Compo
}

func (p *MyPage) Render() app.UI {
    return &layouts.Base{
        Title:   "My Page",
        ShowNav: true,
        Content: app.Div().Text("My content"),
    }
}
```

### Event Handler Template

```go
func (c *Component) handleClick(ctx app.Context, e app.Event) {
    // Get input value
    value := ctx.JSSrc().Get("value").String()
    
    // Update state
    c.someField = value
    
    // Component re-renders automatically
}
```

---

**You're ready to go! 🚀**

Start building, and check the [Tutorial](TUTORIAL.md) when you want to learn more!

**Questions?** Check the [FAQ](README.md) or visit [go-app.dev](https://go-app.dev)
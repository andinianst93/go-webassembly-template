# Go-App Tutorial: Building Web Apps with Go and WebAssembly

Welcome! This tutorial will guide you through building web applications with Go and WebAssembly using the go-app framework. It's structured like Next.js tutorials - step by step, from basics to advanced concepts.

## 📚 Table of Contents

1. [Introduction](#1-introduction)
2. [Understanding WebAssembly & Go-App](#2-understanding-webassembly--go-app)
3. [Your First Component](#3-your-first-component)
4. [Working with State](#4-working-with-state)
5. [Handling Events](#5-handling-events)
6. [Building Forms](#6-building-forms)
7. [Routing & Navigation](#7-routing--navigation)
8. [Component Composition](#8-component-composition)
9. [Styling with Tailwind](#9-styling-with-tailwind)
10. [API Communication](#10-api-communication)
11. [Advanced Patterns](#11-advanced-patterns)
12. [Performance Optimization](#12-performance-optimization)
13. [Deployment](#13-deployment)

---

## 1. Introduction

### What You'll Build

In this tutorial, you'll learn how to build modern web applications using Go instead of JavaScript. We'll build:

- Interactive UI components
- Forms with validation
- Dynamic routing
- API communication
- Reusable component library

### Prerequisites

- Basic Go knowledge
- Understanding of HTML/CSS
- Familiarity with web development concepts

### Setup Verification

Make sure your environment is ready:

```bash
# Check Go version (1.21+)
go version

# Check Node.js (18+)
node --version

# Verify the project builds
make build
make run
```

Visit `http://localhost:8080` - you should see the home page.

---

## 2. Understanding WebAssembly & Go-App

### What is WebAssembly?

WebAssembly (Wasm) is a binary instruction format that runs in web browsers at near-native speed. Go can compile to WebAssembly, letting you write frontend code in Go!

### The Go-App Framework

Go-app is a framework for building Progressive Web Apps (PWAs) with Go. It provides:

- **Component-based architecture** (like React)
- **Virtual DOM** for efficient rendering
- **Routing** for SPAs
- **State management**
- **PWA features** out of the box

### How It Works

```
┌─────────────┐
│   Go Code   │
└──────┬──────┘
       │ go build GOOS=js GOARCH=wasm
       ▼
┌─────────────┐
│  app.wasm   │ ──► Runs in Browser
└─────────────┘
```

**Key Concept**: Your Go code runs in the browser as WebAssembly!

---

## 3. Your First Component

### Creating a Simple Component

Create `internal/components/hello.go`:

```go
package components

import "github.com/maxence-charriere/go-app/v10/pkg/app"

type Hello struct {
    app.Compo
}

func (h *Hello) Render() app.UI {
    return app.Div().
        Class("p-4 bg-blue-600 text-white rounded").
        Body(
            app.H1().Text("Hello, WebAssembly!"),
            app.P().Text("This is a Go component running in your browser."),
        )
}
```

### Using Your Component

In `internal/pages/home.go`:

```go
import "github.com/andinianst93/go-app/internal/components"

// In your render method:
&components.Hello{}
```

### Component Structure

Every component needs:

1. **Embed `app.Compo`** - Provides component functionality
2. **Implement `Render()` method** - Returns `app.UI`

```go
type MyComponent struct {
    app.Compo  // 1. Embed
}

func (c *MyComponent) Render() app.UI {  // 2. Implement
    return app.Div().Text("My component")
}
```

### HTML Elements

Go-app provides methods for all HTML elements:

```go
app.Div()        // <div>
app.Span()       // <span>
app.H1()         // <h1>
app.P()          // <p>
app.Button()     // <button>
app.Input()      // <input>
app.A()          // <a>
// ... and many more
```

### Chaining Methods

Elements use method chaining:

```go
app.Div().
    Class("container").           // Add CSS class
    ID("main").                   // Set ID
    Body(                         // Set children
        app.H1().Text("Title"),
        app.P().Text("Content"),
    )
```

**Exercise**: Create a `Welcome` component that displays your name and favorite programming language.

---

## 4. Working with State

### Component State

State is data that can change over time. In Go-app, state is stored as struct fields:

```go
type Counter struct {
    app.Compo
    count int  // This is state!
}

func (c *Counter) Render() app.UI {
    return app.Div().
        Body(
            app.P().Textf("Count: %d", c.count),
            app.Button().
                Text("Increment").
                OnClick(c.handleClick),
        )
}

func (c *Counter) handleClick(ctx app.Context, e app.Event) {
    c.count++  // Update state
    // Component will re-render automatically
}
```

### Key Concepts

1. **State** = Struct fields
2. **Updating State** = Modify struct fields
3. **Re-rendering** = Happens automatically after events

### Multiple State Values

```go
type Form struct {
    app.Compo
    name    string
    email   string
    age     int
    checked bool
}
```

### State Best Practices

✅ **DO**:
```go
// Keep state in the component
type TodoList struct {
    app.Compo
    todos []string
}
```

❌ **DON'T**:
```go
// Don't use global variables for component state
var globalTodos []string  // Bad!
```

**Exercise**: Build a `LikeButton` component that shows "❤️ 0 likes" and increments when clicked.

---

## 5. Handling Events

### Click Events

```go
app.Button().
    Text("Click Me").
    OnClick(func(ctx app.Context, e app.Event) {
        app.Log("Button clicked!")
    })
```

### Input Events

```go
app.Input().
    OnChange(func(ctx app.Context, e app.Event) {
        value := ctx.JSSrc().Get("value").String()
        app.Log("Input changed:", value)
    })
```

### Common Events

```go
OnClick()       // Click event
OnChange()      // Input change
OnInput()       // Input (real-time)
OnSubmit()      // Form submit
OnFocus()       // Element focused
OnBlur()        // Element lost focus
OnKeyPress()    // Key pressed
OnMouseOver()   // Mouse hover
```

### Getting Event Data

```go
app.Input().OnChange(func(ctx app.Context, e app.Event) {
    // Get input value
    value := ctx.JSSrc().Get("value").String()
    
    // Get checkbox state
    checked := ctx.JSSrc().Get("checked").Bool()
    
    // Prevent default behavior
    e.PreventDefault()
})
```

### Updating Component from Events

```go
type TextInput struct {
    app.Compo
    text string
}

func (t *TextInput) Render() app.UI {
    return app.Div().Body(
        app.Input().
            Value(t.text).
            OnChange(func(ctx app.Context, e app.Event) {
                t.text = ctx.JSSrc().Get("value").String()
                // Component re-renders automatically!
            }),
        app.P().Text("You typed: " + t.text),
    )
}
```

### Event Handler Methods

You can also use methods as event handlers:

```go
func (t *TextInput) handleChange(ctx app.Context, e app.Event) {
    t.text = ctx.JSSrc().Get("value").String()
}

func (t *TextInput) Render() app.UI {
    return app.Input().OnChange(t.handleChange)
}
```

**Exercise**: Create a `SearchBox` component that displays search results as you type.

---

## 6. Building Forms

### Simple Form

```go
type ContactForm struct {
    app.Compo
    name    string
    email   string
    message string
}

func (f *ContactForm) Render() app.UI {
    return app.Form().
        OnSubmit(f.handleSubmit).
        Body(
            app.Input().
                Type("text").
                Placeholder("Name").
                Value(f.name).
                OnChange(func(ctx app.Context, e app.Event) {
                    f.name = ctx.JSSrc().Get("value").String()
                }),
            
            app.Input().
                Type("email").
                Placeholder("Email").
                Value(f.email).
                OnChange(func(ctx app.Context, e app.Event) {
                    f.email = ctx.JSSrc().Get("value").String()
                }),
            
            app.Textarea().
                Placeholder("Message").
                Text(f.message).
                OnChange(func(ctx app.Context, e app.Event) {
                    f.message = ctx.JSSrc().Get("value").String()
                }),
            
            app.Button().
                Type("submit").
                Text("Send"),
        )
}

func (f *ContactForm) handleSubmit(ctx app.Context, e app.Event) {
    e.PreventDefault()  // Prevent page reload
    app.Log("Form submitted:", f.name, f.email, f.message)
}
```

### Form Validation

```go
type ContactForm struct {
    app.Compo
    name      string
    email     string
    nameError string
    emailError string
}

func (f *ContactForm) validate() bool {
    f.nameError = ""
    f.emailError = ""
    valid := true
    
    if f.name == "" {
        f.nameError = "Name is required"
        valid = false
    }
    
    if f.email == "" {
        f.emailError = "Email is required"
        valid = false
    } else if !strings.Contains(f.email, "@") {
        f.emailError = "Invalid email"
        valid = false
    }
    
    return valid
}

func (f *ContactForm) Render() app.UI {
    return app.Div().Body(
        app.Input().
            Value(f.name).
            OnChange(func(ctx app.Context, e app.Event) {
                f.name = ctx.JSSrc().Get("value").String()
                f.nameError = ""  // Clear error on change
            }),
        
        app.If(f.nameError != "", func() app.UI {
            return app.P().
                Class("text-red-500").
                Text(f.nameError)
        }),
        
        // ... email input with error display
        
        app.Button().
            OnClick(func(ctx app.Context, e app.Event) {
                if f.validate() {
                    app.Log("Form is valid!")
                }
            }).
            Text("Submit"),
    )
}
```

### Form Patterns

**Controlled Inputs** (Recommended):
```go
// Value is controlled by component state
app.Input().
    Value(f.name).
    OnChange(func(ctx app.Context, e app.Event) {
        f.name = ctx.JSSrc().Get("value").String()
    })
```

**Select/Dropdown**:
```go
app.Select().
    Value(f.country).
    OnChange(func(ctx app.Context, e app.Event) {
        f.country = ctx.JSSrc().Get("value").String()
    }).
    Body(
        app.Option().Value("id").Text("Indonesia"),
        app.Option().Value("us").Text("United States"),
        app.Option().Value("sg").Text("Singapore"),
    )
```

**Checkbox**:
```go
app.Input().
    Type("checkbox").
    Checked(f.agreed).
    OnChange(func(ctx app.Context, e app.Event) {
        f.agreed = ctx.JSSrc().Get("checked").Bool()
    })
```

**Exercise**: Create a registration form with name, email, password, and checkbox for terms agreement. Add validation.

---

## 7. Routing & Navigation

### Defining Routes

In `internal/router/routes.go`:

```go
package router

import (
    "github.com/andinianst93/go-app/internal/pages"
    "github.com/maxence-charriere/go-app/v10/pkg/app"
)

func Setup() {
    // Simple route
    app.Route("/", func() app.Composer {
        return &pages.Home{}
    })
    
    // Route with path
    app.Route("/about", func() app.Composer {
        return &pages.About{}
    })
    
    // Route with parameter
    app.Route("/user/:id", func() app.Composer {
        return &pages.UserProfile{}
    })
    
    // Catch-all (404)
    app.RouteWithRegexp(".*", func() app.Composer {
        return &pages.NotFound{}
    })
}
```

### Navigation

**Using Links**:
```go
app.A().
    Href("/about").
    Text("About Us")
```

**Programmatic Navigation**:
```go
app.Button().
    OnClick(func(ctx app.Context, e app.Event) {
        // Navigate to a route
        app.Window().Get("location").Set("href", "/about")
    }).
    Text("Go to About")
```

**Go Back**:
```go
app.Button().
    OnClick(func(ctx app.Context, e app.Event) {
        app.Window().Get("history").Call("back")
    }).
    Text("Go Back")
```

### Getting Route Parameters

```go
type UserProfile struct {
    app.Compo
    userID string
}

func (u *UserProfile) OnNav(ctx app.Context) {
    // Get route parameter
    u.userID = ctx.Page().URL().Path
    // For /user/123, Path would be "/user/123"
    // Parse the ID from the path
}

func (u *UserProfile) Render() app.UI {
    return app.Div().Textf("User ID: %s", u.userID)
}
```

### Lifecycle: OnNav

`OnNav` is called when the component is navigated to:

```go
func (p *Page) OnNav(ctx app.Context) {
    // Called when route is accessed
    // Use for:
    // - Getting URL parameters
    // - Fetching data
    // - Setting initial state
}
```

### Query Parameters

```go
func (p *Page) OnNav(ctx app.Context) {
    // Get query parameter: /search?q=golang
    query := ctx.Page().URL().Query().Get("q")
    app.Log("Search query:", query)
}
```

**Exercise**: Create a blog with routes: `/` (list), `/post/:id` (detail), and `/about`.

---

## 8. Component Composition

### Parent-Child Components

**Child Component**:
```go
type Card struct {
    app.Compo
    Title string
    Body  string
}

func (c *Card) Render() app.UI {
    return app.Div().
        Class("border rounded p-4").
        Body(
            app.H3().Text(c.Title),
            app.P().Text(c.Body),
        )
}
```

**Parent Component**:
```go
type Dashboard struct {
    app.Compo
}

func (d *Dashboard) Render() app.UI {
    return app.Div().Body(
        &Card{
            Title: "Welcome",
            Body:  "This is a card component",
        },
        &Card{
            Title: "Another Card",
            Body:  "Cards are reusable!",
        },
    )
}
```

### Passing Data (Props)

```go
type Button struct {
    app.Compo
    Text    string
    Variant string  // "primary", "secondary"
    OnClick func()
}

func (b *Button) Render() app.UI {
    class := "px-4 py-2 rounded "
    if b.Variant == "primary" {
        class += "bg-blue-600 text-white"
    } else {
        class += "bg-gray-600 text-white"
    }
    
    return app.Button().
        Class(class).
        Text(b.Text).
        OnClick(func(ctx app.Context, e app.Event) {
            if b.OnClick != nil {
                b.OnClick()
            }
        })
}

// Usage:
&Button{
    Text: "Save",
    Variant: "primary",
    OnClick: func() {
        app.Log("Save clicked")
    },
}
```

### Children with app.UI

```go
type Panel struct {
    app.Compo
    Title    string
    Children []app.UI
}

func (p *Panel) Render() app.UI {
    return app.Div().
        Class("border rounded").
        Body(
            app.Div().
                Class("bg-gray-800 p-4").
                Body(app.H3().Text(p.Title)),
            app.Div().
                Class("p-4").
                Body(p.Children...),  // Spread children
        )
}

// Usage:
&Panel{
    Title: "My Panel",
    Children: []app.UI{
        app.P().Text("First paragraph"),
        app.P().Text("Second paragraph"),
    },
}
```

### Conditional Rendering

```go
app.If(condition, func() app.UI {
    return app.Div().Text("Shown when true")
})

// With else
app.If(user.IsLoggedIn, 
    func() app.UI {
        return app.Div().Text("Welcome back!")
    },
).Else(
    func() app.UI {
        return app.Div().Text("Please log in")
    },
)
```

### Lists and Loops

```go
type TodoList struct {
    app.Compo
    todos []string
}

func (t *TodoList) Render() app.UI {
    items := make([]app.UI, len(t.todos))
    
    for i, todo := range t.todos {
        items[i] = app.Li().
            Text(todo)
    }
    
    return app.Ul().Body(items...)
}
```

**Exercise**: Create a `ProductCard` component and a `ProductGrid` that displays multiple cards.

---

## 9. Styling with Tailwind

### Using Tailwind Classes

```go
app.Div().
    Class("bg-gray-800 text-white p-6 rounded-lg shadow-xl").
    Body(...)
```

### Responsive Design

```go
// Mobile-first approach
app.Div().
    Class("w-full md:w-1/2 lg:w-1/3").
    // Full width on mobile
    // Half width on tablet (md)
    // One-third width on desktop (lg)
```

### Common Patterns

**Card**:
```go
app.Div().
    Class("bg-gray-800 rounded-lg border border-gray-700 p-6 shadow-lg")
```

**Button**:
```go
app.Button().
    Class("px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition")
```

**Input**:
```go
app.Input().
    Class("w-full px-4 py-2 bg-gray-700 border border-gray-600 rounded-lg text-white focus:outline-none focus:ring-2 focus:ring-blue-500")
```

**Grid Layout**:
```go
app.Div().
    Class("grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6").
    Body(...)
```

**Flexbox**:
```go
app.Div().
    Class("flex items-center justify-between").
    Body(...)
```

### Dark Mode

This boilerplate uses dark mode by default:

```go
// Background colors
bg-gray-900  // Darkest background
bg-gray-800  // Card backgrounds
bg-gray-700  // Input backgrounds

// Text colors
text-white      // Primary text
text-gray-300   // Secondary text
text-gray-400   // Muted text

// Borders
border-gray-700  // Card borders
border-gray-600  // Input borders
```

### Custom Styles

For styles not in Tailwind, add to `web/input.css`:

```css
@import "tailwindcss";

@source "../cmd";
@source "../internal";

/* Custom styles */
.my-custom-class {
  /* your styles */
}
```

Then rebuild CSS:
```bash
npm run build:css
```

**Exercise**: Style a profile card with avatar, name, bio, and social links using Tailwind.

---

## 10. API Communication

### Making HTTP Requests

```go
type UserList struct {
    app.Compo
    users   []User
    loading bool
    error   string
}

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

func (u *UserList) OnMount(ctx app.Context) {
    u.fetchUsers()
}

func (u *UserList) fetchUsers() {
    u.loading = true
    
    go func() {
        resp, err := http.Get("https://api.example.com/users")
        if err != nil {
            u.error = err.Error()
            u.loading = false
            return
        }
        defer resp.Body.Close()
        
        var users []User
        if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
            u.error = err.Error()
            u.loading = false
            return
        }
        
        u.users = users
        u.loading = false
        // Component will re-render
    }()
}

func (u *UserList) Render() app.UI {
    return app.Div().Body(
        app.If(u.loading, func() app.UI {
            return app.P().Text("Loading...")
        }),
        
        app.If(u.error != "", func() app.UI {
            return app.P().
                Class("text-red-500").
                Text("Error: " + u.error)
        }),
        
        app.Range(u.users).Slice(func(i int) app.UI {
            return app.Li().Text(u.users[i].Name)
        }),
    )
}
```

### Lifecycle: OnMount

```go
func (c *Component) OnMount(ctx app.Context) {
    // Called when component is first added to DOM
    // Use for:
    // - Fetching initial data
    // - Setting up subscriptions
    // - Starting timers
}
```

### Lifecycle: OnDismount

```go
func (c *Component) OnDismount() {
    // Called when component is removed from DOM
    // Use for:
    // - Cleanup
    // - Canceling requests
    // - Stopping timers
}
```

### POST Request

```go
func (f *Form) submitData() {
    data := map[string]string{
        "name":  f.name,
        "email": f.email,
    }
    
    jsonData, _ := json.Marshal(data)
    
    go func() {
        resp, err := http.Post(
            "https://api.example.com/submit",
            "application/json",
            bytes.NewBuffer(jsonData),
        )
        if err != nil {
            app.Log("Error:", err)
            return
        }
        defer resp.Body.Close()
        
        if resp.StatusCode == 200 {
            app.Log("Success!")
        }
    }()
}
```

### Handling Async State

```go
type DataLoader struct {
    app.Compo
    data    interface{}
    loading bool
    error   error
}

func (d *DataLoader) loadData() {
    d.loading = true
    d.error = nil
    
    go func() {
        // Simulate API call
        time.Sleep(2 * time.Second)
        
        // Update state
        d.data = "Loaded data"
        d.loading = false
        // Component re-renders automatically
    }()
}
```

**Exercise**: Create a weather app that fetches and displays weather data from an API.

---

## 11. Advanced Patterns

### Context for Sharing State

Create a global state store:

```go
// internal/store/auth.go
package store

var currentUser *User

func SetUser(user *User) {
    currentUser = user
}

func GetUser() *User {
    return currentUser
}
```

Use in components:

```go
import "github.com/andinianst93/go-app/internal/store"

func (c *Component) Render() app.UI {
    user := store.GetUser()
    return app.Div().Textf("Hello, %s", user.Name)
}
```

### Custom Hooks Pattern

```go
// internal/utils/hooks.go
package utils

type UseCounter struct {
    count int
}

func (u *UseCounter) Increment() {
    u.count++
}

func (u *UseCounter) Value() int {
    return u.count
}
```

Use in components:

```go
type MyComponent struct {
    app.Compo
    counter utils.UseCounter
}

func (c *MyComponent) Render() app.UI {
    return app.Button().
        Textf("Count: %d", c.counter.Value()).
        OnClick(func(ctx app.Context, e app.Event) {
            c.counter.Increment()
        })
}
```

### Portals (Modals, Tooltips)

```go
type Modal struct {
    app.Compo
    IsOpen bool
    Title  string
    Body   app.UI
}

func (m *Modal) Render() app.UI {
    if !m.IsOpen {
        return nil
    }
    
    return app.Div().
        Class("fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center").
        Body(
            app.Div().
                Class("bg-white rounded-lg p-6 max-w-md").
                Body(
                    app.H2().Text(m.Title),
                    m.Body,
                    app.Button().
                        Text("Close").
                        OnClick(func(ctx app.Context, e app.Event) {
                            m.IsOpen = false
                        }),
                ),
        )
}
```

### Error Boundaries

```go
type ErrorBoundary struct {
    app.Compo
    hasError bool
    error    error
}

func (e *ErrorBoundary) Render() app.UI {
    if e.hasError {
        return app.Div().
            Class("text-red-500").
            Textf("Error: %v", e.error)
    }
    
    // Render children
    return e.renderChildren()
}

func (e *ErrorBoundary) renderChildren() app.UI {
    defer func() {
        if r := recover(); r != nil {
            e.hasError = true
            e.error = fmt.Errorf("%v", r)
        }
    }()
    
    // Your component rendering
    return app.Div().Text("Content")
}
```

### Memoization Pattern

```go
type ExpensiveList struct {
    app.Compo
    items        []Item
    cachedResult app.UI
    lastHash     string
}

func (e *ExpensiveList) Render() app.UI {
    hash := e.computeHash()
    
    // Return cached result if data hasn't changed
    if hash == e.lastHash && e.cachedResult != nil {
        return e.cachedResult
    }
    
    // Compute expensive rendering
    e.cachedResult = e.renderList()
    e.lastHash = hash
    
    return e.cachedResult
}
```

**Exercise**: Create a shopping cart with global state that persists across pages.

---

## 12. Performance Optimization

### Rendering Lists Efficiently

When rendering lists, go-app handles updates efficiently:

```go
items := make([]app.UI, len(data))
for i, item := range data {
    items[i] = app.Li().Text(item.Name)
}
return app.Ul().Body(items...)
```

**Note**: Unlike React, go-app doesn't require explicit keys for list items. The framework handles DOM updates efficiently without them.

### Lazy Loading

Load components only when needed:

```go
type LazyComponent struct {
    app.Compo
    loaded bool
}

func (l *LazyComponent) Render() app.UI {
    if !l.loaded {
        return app.Div().Text("Loading...")
    }
    
    return app.Div().Text("Content loaded!")
}

func (l *LazyComponent) OnMount(ctx app.Context) {
    go func() {
        time.Sleep(1 * time.Second)
        l.loaded = true
    }()
}
```

### Debouncing Input

```go
type SearchBox struct {
    app.Compo
    query string
    timer *time.Timer
}

func (s *SearchBox) handleInput(ctx app.Context, e app.Event) {
    s.query = ctx.JSSrc().Get("value").String()
    
    // Cancel previous timer
    if s.timer != nil {
        s.timer.Stop()
    }
    
    // Debounce search
    s.timer = time.AfterFunc(500*time.Millisecond, func() {
        s.performSearch()
    })
}

func (s *SearchBox) performSearch() {
    app.Log("Searching for:", s.query)
    // Perform actual search
}
```

### Reducing Re-renders

Only update state when necessary:

```go
func (c *Component) handleChange(ctx app.Context, e app.Event) {
    newValue := ctx.JSSrc().Get("value").String()
    
    // Only update if value actually changed
    if newValue != c.value {
        c.value = newValue
        // Component re-renders
    }
}
```

### Image Optimization

```go
app.Img().
    Src("/images/photo.jpg").
    Loading("lazy").  // Lazy load images
    Alt("Description")
```

### Code Splitting

Organize code into packages to reduce initial load:

```
internal/
  ├── components/     # Reusable components
  ├── pages/         # Page components (lazy loaded)
  └── utils/         # Utilities
```

**Exercise**: Optimize a list of 1000 items with virtual scrolling.

---

## 13. Deployment

### Building for Production

```bash
make prod-build
```

This creates optimized binaries:
- Stripped debug information
- Reduced binary size
- Minified CSS

### Files to Deploy

After building, you need:
1. `go-app` - Server binary
2. `web/app.wasm` - WebAssembly binary
3. `web/output.css` - Compiled CSS
4. `web/manifest.json` - PWA manifest (if you have one)

### Deploy to VPS

```bash
# 1. Build locally
make prod-build

# 2. Upload to server
scp go-app user@server:/app/
scp -r web user@server:/app/

# 3. SSH to server and run
ssh user@server
cd /app
./go-app
```

### Using Docker

Create `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app

# Install dependencies
RUN apk add --no-cache nodejs npm make

# Copy source
COPY . .

# Build
RUN npm install
RUN make prod-build

# Runtime image
FROM alpine:latest
WORKDIR /app

# Copy binaries
COPY --from=builder /app/go-app .
COPY --from=builder /app/web ./web

EXPOSE 8080
CMD ["./go-app"]
```

Build and run:

```bash
docker build -t my-go-app .
docker run -p 8080:8080 my-go-app
```

### Deploy to Heroku

Create `Procfile`:

```
web: ./go-app
```

Deploy:

```bash
heroku create my-go-app
git push heroku main
```

### Environment Variables

```go
port := os.Getenv("PORT")
if port == "" {
    port = "8080"
}

http.ListenAndServe(":"+port, nil)
```

### Nginx Reverse Proxy

```nginx
server {
    listen 80;
    server_name example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### HTTPS with Let's Encrypt

```bash
sudo certbot --nginx -d example.com
```

**Exercise**: Deploy your app to a free hosting service like Railway or Fly.io.

---

## 🎓 Next Steps

Congratulations! You've learned the fundamentals of building web apps with Go and WebAssembly.

### What to Build Next

1. **Todo App** - CRUD operations, local storage
2. **Blog** - Markdown rendering, routing
3. **Dashboard** - Charts, real-time data
4. **Chat App** - WebSockets, real-time communication
5. **E-commerce** - Product catalog, shopping cart

### Advanced Topics

- **WebSockets** - Real-time communication
- **Service Workers** - Offline support, caching
- **IndexedDB** - Client-side database
- **Web Workers** - Background processing
- **Canvas/WebGL** - Graphics and games

### Resources

- [go-app Documentation](https://go-app.dev)
- [Go Documentation](https://golang.org/doc/)
- [WebAssembly Spec](https://webassembly.org)
- [Tailwind CSS Docs](https://tailwindcss.com)

### Community

- GitHub: [go-app repository](https://github.com/maxence-charriere/go-app)
- Discord: Join the go-app community
- Twitter: Follow [@maxence_dev](https://twitter.com/maxence_dev)

---

## 📝 Cheat Sheet

### Component Structure
```go
type MyComponent struct {
    app.Compo
    // state fields
}

func (c *MyComponent) Render() app.UI {
    return app.Div().Body(...)
}
```

### Event Handlers
```go
OnClick(func(ctx app.Context, e app.Event) {})
OnChange(func(ctx app.Context, e app.Event) {
    value := ctx.JSSrc().Get("value").String()
})
```

### Conditional Rendering
```go
app.If(condition, func() app.UI {
    return app.Div().Text("True")
})
```

### Lists
```go
items := make([]app.UI, len(data))
for i, item := range data {
    items[i] = app.Li().Text(item)
}
return app.Ul().Body(items...)
```

### Navigation
```go
// Link
app.A().Href("/path")

// Programmatic
app.Window().Get("location").Set("href", "/path")
```

### Lifecycle
```go
func (c *Component) OnMount(ctx app.Context) {}
func (c *Component) OnNav(ctx app.Context) {}
func (c *Component) OnDismount() {}
```

---

**Happy coding! 🚀**

Build something awesome and share it with the community!
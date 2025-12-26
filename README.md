# Go App Boilerplate

A modern, production-ready boilerplate for building Progressive Web Applications (PWAs) with Go and WebAssembly using the [go-app](https://go-app.dev) framework.

> 📖 **New to go-app?** Check out our comprehensive [Tutorial](TUTORIAL.md) - a step-by-step guide like Next.js tutorials!

## ✨ Features

- 🚀 **Go + WebAssembly** - Write frontend code in Go that compiles to WebAssembly
- 🎨 **Tailwind CSS v4** - Modern utility-first CSS framework with hot reload
- 🧩 **Component-Based Architecture** - Reusable UI components
- 📱 **Responsive Design** - Mobile-first approach with dark theme
- 🔄 **Client-Side Routing** - Fast navigation without page reloads
- 📦 **Clean Project Structure** - Organized and scalable codebase
- 🛠️ **Form Validation** - Built-in validation examples
- 🎯 **Type Safety** - Leverage Go's type system for robust frontend code

## 📁 Project Structure

```
go-app/
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── internal/
│   ├── components/              # Reusable UI components
│   │   ├── button.go           # Button component with variants
│   │   ├── card.go             # Card container component
│   │   └── input.go            # Input field with validation
│   ├── layouts/                # Layout wrappers
│   │   └── base.go             # Base layout with navbar
│   ├── pages/                  # Page components
│   │   ├── home.go             # Home page
│   │   ├── form.go             # Contact form page
│   │   ├── about.go            # About page
│   │   └── notfound.go         # 404 page
│   ├── router/                 # Routing configuration
│   │   └── routes.go           # Route definitions
│   └── utils/                  # Helper functions
├── web/                        # Static assets
│   ├── input.css               # Tailwind CSS input
│   └── output.css              # Generated CSS output
├── go.mod                      # Go module definition
├── package.json                # Node.js dependencies
├── Makefile                    # Build automation
└── README.md                   # This file
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- Make (optional, but recommended)

### Installation

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd go-app
   ```

2. **Install dependencies**
   ```bash
   make install
   # or manually:
   npm install
   go mod download
   ```

3. **Build the project**
   ```bash
   make build
   ```

4. **Run the application**
   ```bash
   make run
   ```

5. **Open your browser**
   ```
   http://localhost:8080
   ```

### Learning Resources

- **[📖 Tutorial](TUTORIAL.md)** - Comprehensive step-by-step guide (RECOMMENDED for beginners)
- **[📝 Examples](examples/)** - Practical examples with working code
- **[📚 README](README.md)** - This file (setup and reference)

## 🛠️ Development

### Development Mode

For development with automatic CSS rebuilding:

```bash
# Terminal 1: Watch CSS changes
npm run watch:css

# Terminal 2: Build and run
make build
make run
```

### Available Commands

```bash
make help          # Show all available commands
make install       # Install dependencies
make build         # Build everything (CSS, WASM, server)
make run           # Run the application
make clean         # Clean build artifacts
make rebuild       # Clean and rebuild everything
make dev           # Development mode
make test          # Run tests
make format        # Format Go code
make prod-build    # Production build with optimizations
```

### Building Components

The CSS is automatically rebuilt from Tailwind. Build commands:

```bash
npm run build:css   # Build CSS once
npm run watch:css   # Watch and rebuild on changes
```

## 📚 Usage Examples

### Creating a New Page

1. Create a new file in `internal/pages/`:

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
        Content: app.Div().
            Class("text-white").
            Text("Hello from my page!"),
    }
}
```

2. Add route in `internal/router/routes.go`:

```go
app.Route("/mypage", func() app.Composer {
    return &pages.MyPage{}
})
```

### Quick Start Tutorial

Want a guided tour? Follow our [Tutorial](TUTORIAL.md) which covers:

1. **Basics** - Your first component
2. **State** - Managing component state
3. **Events** - Handling user interactions
4. **Forms** - Building and validating forms
5. **Routing** - Navigation between pages
6. **Advanced** - API calls, optimization, deployment

Or jump straight into [Examples](examples/) for working code you can copy!

### Understanding the Codebase

```
internal/
├── components/  → Reusable UI components (Button, Input, Card)
├── pages/      → Full page components (Home, Form, About)
├── layouts/    → Page wrappers (Base layout with navbar)
└── router/     → Route definitions

examples/       → Learning examples (Counter, Todo, etc.)
```

**Learn by example**:
- Check `examples/01-counter.go` for state management
- Check `examples/02-todo.go` for CRUD operations
- Check `internal/pages/form.go` for form validation

### Creating Pages vs Components

**Component** (in `internal/components/`):
- Small, reusable UI piece
- Example: Button, Input, Card
```go
type Button struct {
    app.Compo
    Text    string
    OnClick func()
}
```

**Page** (in `internal/pages/`):
- Full page view
- Uses layout wrapper
- Example: Home, About, Form
```go
type Home struct {
    app.Compo
}

func (h *Home) Render() app.UI {
    return &layouts.Base{
        Title:   "Home",
        ShowNav: true,
        Content: ...,
    }
}
```

2. Add route in `internal/router/routes.go`:

```go
app.Route("/mypage", func() app.Composer {
    return &pages.MyPage{}
})
```

### Creating a Reusable Component

Create a new file in `internal/components/`:

```go
package components

import "github.com/maxence-charriere/go-app/v10/pkg/app"

type Alert struct {
    app.Compo
    Message string
    Type    string // success, error, warning, info
}

func (a *Alert) Render() app.UI {
    colorClass := "bg-blue-900 border-blue-700 text-blue-200"
    
    switch a.Type {
    case "success":
        colorClass = "bg-green-900 border-green-700 text-green-200"
    case "error":
        colorClass = "bg-red-900 border-red-700 text-red-200"
    case "warning":
        colorClass = "bg-yellow-900 border-yellow-700 text-yellow-200"
    }
    
    return app.Div().
        Class("p-4 rounded-lg border " + colorClass).
        Text(a.Message)
}
```

### Using Components

```go
import "github.com/andinianst93/go-app/internal/components"

// In your Render() method:
&components.Button{
    Text:    "Click Me",
    Variant: "primary",
    Size:    "lg",
    OnClick: func() {
        app.Log("Button clicked!")
    },
}

&components.Input{
    Label:       "Email",
    Type:        "email",
    Placeholder: "you@example.com",
    Required:    true,
    OnChange: func(value string) {
        // Handle input change
    },
}
```

## 🎨 Customization

### Tailwind CSS

Tailwind v4 uses `@source` directives in `web/input.css`:

```css
@import "tailwindcss";

@source "../cmd";
@source "../internal";
```

This automatically scans all Go files in these directories for Tailwind classes.

### Styling Components

Use Tailwind utility classes directly in your components:

```go
app.Div().
    Class("bg-gray-800 p-6 rounded-lg shadow-xl border border-gray-700").
    Body(...)
```

### Dark Theme Colors

The boilerplate uses a dark theme by default:

- Background: `gray-900`, `gray-800`
- Text: `white`, `gray-300`, `gray-400`
- Borders: `gray-700`, `gray-600`
- Accents: `blue-500`, `green-500`, etc.

## 🔧 Configuration

### Server Port

Change the port in `cmd/app/main.go`:

```go
addr := ":3000"  // Change from :8080
log.Printf("Server starting on http://localhost%s", addr)
```

### App Metadata

Update metadata in `cmd/app/main.go`:

```go
http.Handle("/", &app.Handler{
    Name:        "Your App Name",
    Title:       "Your App Title",
    Description: "Your app description",
    Author:      "Your Name",
    Keywords:    []string{"keyword1", "keyword2"},
    ...
})
```

## 📦 Building for Production

### Optimized Build

```bash
make prod-build
```

This creates optimized binaries with:
- Stripped debug information
- Reduced file size
- Minified CSS

### Deployment

1. Build for production
2. Upload these files to your server:
   - `go-app` (server binary)
   - `web/` directory (with app.wasm and output.css)

3. Run the server:
   ```bash
   ./go-app
   ```

### Docker (Optional)

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN apk add --no-cache make nodejs npm
RUN make prod-build

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/go-app .
COPY --from=builder /app/web ./web
EXPOSE 8080
CMD ["./go-app"]
```

## 🧪 Testing

```bash
make test
```

Example test file (`internal/pages/home_test.go`):

```go
package pages

import "testing"

func TestHome(t *testing.T) {
    h := &Home{}
    if h == nil {
        t.Error("Failed to create Home component")
    }
}
```

## 📖 Resources

### This Boilerplate
- **[📖 Tutorial](TUTORIAL.md)** - Complete learning guide (START HERE!)
- **[📝 Examples](examples/)** - Working code examples
- **[📚 README](README.md)** - Setup and reference guide

### External Resources
- [go-app Documentation](https://go-app.dev)
- [Tailwind CSS Documentation](https://tailwindcss.com)
- [WebAssembly Documentation](https://webassembly.org)
- [Go Documentation](https://golang.org/doc/)

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [go-app framework](https://github.com/maxence-charriere/go-app) by Maxence Charriere
- [Tailwind CSS](https://tailwindcss.com)
- Go and WebAssembly community

## 💡 Tips

### Hot Reload

For the best development experience:

1. Keep `npm run watch:css` running in one terminal
2. After changing Go code, rebuild with `make build && make run`
3. Refresh your browser to see changes

### Component Organization

- **components/** - Small, reusable UI pieces (buttons, inputs, cards)
- **layouts/** - Page wrappers (navbar, footer, containers)
- **pages/** - Full page components
- **utils/** - Helper functions and utilities

### State Management

Use component state for local state:

```go
type MyComponent struct {
    app.Compo
    count int
}

func (c *MyComponent) increment() {
    c.count++
    c.Update()
}

func (c *MyComponent) Update() {
    app.Dispatch(func(ctx app.Context) {})
}
```

### Navigation

```go
// Navigate to a route
app.Navigate("/about")

// Go back
app.Window().Get("history").Call("back")

// External link
app.Window().Get("open").Invoke("https://example.com")
```

---

## 🎓 Learning Path

1. **Read the [Tutorial](TUTORIAL.md)** - Comprehensive guide from basics to advanced
2. **Try the [Examples](examples/)** - Counter, Todo, and more
3. **Build Something** - Start your own project using this boilerplate
4. **Share & Learn** - Join the community and share your creations

**Happy coding! 🚀**
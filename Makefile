.PHONY: help build run clean dev install build-wasm build-server test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies
	@echo "Installing npm dependencies..."
	@npm install
	@echo "Installing Go dependencies..."
	@go mod download
	@echo "Done!"

build-css: ## Build Tailwind CSS
	@echo "Building CSS..."
	@npm run build:css

watch-css: ## Watch and rebuild CSS on changes
	@echo "Watching CSS..."
	@npm run watch:css

build-wasm: ## Build WebAssembly binary
	@echo "Building WebAssembly..."
	@GOARCH=wasm GOOS=js go build -o web/app.wasm ./cmd/app

build-server: ## Build server binary
	@echo "Building server..."
	@go build -o go-app ./cmd/app

build: build-css build-wasm build-server ## Build everything (CSS, WASM, and server)
	@echo "Build complete!"

run: ## Run the application
	@echo "Starting server on http://localhost:8080"
	@./go-app

dev: ## Development mode with hot reload
	@echo "Starting development mode..."
	@make build-css
	@make build-wasm
	@make build-server
	@make run

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -f web/app.wasm
	@rm -f web/output.css
	@rm -f go-app
	@echo "Clean complete!"

rebuild: clean build ## Clean and rebuild everything
	@echo "Rebuild complete!"

test: ## Run tests
	@echo "Running tests..."
	@go test ./... -v

format: ## Format Go code
	@echo "Formatting Go code..."
	@go fmt ./...
	@goimports -w .

lint: ## Run linters
	@echo "Running linters..."
	@golangci-lint run

prod-build: ## Production build with optimizations
	@echo "Building for production..."
	@npm run build:css
	@GOARCH=wasm GOOS=js go build -ldflags="-s -w" -o web/app.wasm ./cmd/app
	@go build -ldflags="-s -w" -o go-app ./cmd/app
	@echo "Production build complete!"

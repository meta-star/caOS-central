WAILS := $(shell command -v wails3 || echo "$(HOME)/go/bin/wails3")

.PHONY: dev build frontend-install frontend-build run clean

dev: ## Run Wails in dev mode (hot reload)
	$(WAILS) dev

build: ## Build the production binary into bin/
	$(WAILS) build

frontend-install: ## Install frontend dependencies
	cd frontend && npm install

frontend-build: ## Build the frontend (frontend/dist)
	cd frontend && npm run build

run: build ## Build and run the binary
	./bin/caos-central

clean: ## Remove build output
	rm -rf bin frontend/dist

WAILS := $(shell command -v wails3 || echo "$(HOME)/go/bin/wails3")

.PHONY: dev build frontend-install frontend-build run clean

dev: ## Run Wails in dev mode (hot reload)
	$(WAILS) dev

build: ## Build the production binary into build/bin
	$(WAILS) build

frontend-install: ## Install frontend dependencies
	cd view && npm install

frontend-build: ## Build the frontend (view/dist)
	cd view && npm run build

run: build ## Build and run the binary
	./build/bin/caos-central

clean: ## Remove build output
	rm -rf build view/dist

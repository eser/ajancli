.PHONY: build clean test lint install help

# Build variables
BINARY_NAME=ajancli
BUILD_DIR=bin
MAIN_PATH=./main.go

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOLINT=golangci-lint

# Build flags
LDFLAGS=-ldflags "-s -w"

help: ## Display this help screen
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the binary
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Built $(BINARY_NAME) to $(BUILD_DIR)/"

build-all: ## Build for all platforms
	@mkdir -p $(BUILD_DIR)
	# Linux
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	GOOS=linux GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 $(MAIN_PATH)
	# macOS
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)
	# Windows
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_PATH)
	@echo "Built all platform binaries to $(BUILD_DIR)/"

install: ## Install the binary to GOPATH/bin
	$(GOCMD) install $(LDFLAGS) $(MAIN_PATH)
	@echo "Installed $(BINARY_NAME) to $(GOPATH)/bin"

clean: ## Clean build files
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)
	@echo "Cleaned build files"

test: ## Run tests
	$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Run linter
	$(GOLINT) run

tidy: ## Tidy go modules
	$(GOMOD) tidy
	@echo "Go modules tidied"

deps: ## Download dependencies
	$(GOMOD) download
	@echo "Dependencies downloaded"

dev: ## Build and run in development mode
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	./$(BUILD_DIR)/$(BINARY_NAME)

init-example: build ## Initialize an example project
	@echo "Creating example project..."
	@mkdir -p example-project
	@cd example-project && ../$(BUILD_DIR)/$(BINARY_NAME) init --force
	@echo "Example project created in ./example-project"

demo: init-example ## Run a demo of the CLI
	@echo "Running demo..."
	@cd example-project && ../$(BUILD_DIR)/$(BINARY_NAME) list
	@echo "Demo completed"

release: clean build-all ## Prepare release builds
	@echo "Release builds ready in $(BUILD_DIR)/" 

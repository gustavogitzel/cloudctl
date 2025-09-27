# CloudCtl Makefile

# Binary name
BINARY_NAME=cloudctl

# Build directory
BUILD_DIR=bin

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build targets
.PHONY: all build clean test deps help

all: deps build

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v

clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

deps:
	@echo "Installing dependencies..."
	$(GOMOD) tidy
	$(GOMOD) download

install: build
	@echo "Installing $(BINARY_NAME)..."
	@mkdir -p /usr/local/bin
	cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

install-user: build
	@echo "Installing $(BINARY_NAME) to user bin directory..."
	@mkdir -p ~/bin
	cp $(BUILD_DIR)/$(BINARY_NAME) ~/bin/
	@echo "Note: Make sure ~/bin is in your PATH"

install-zsh: build
	@echo "Installing $(BINARY_NAME) the zsh way..."
	@mkdir -p ~/.local/bin
	cp $(BUILD_DIR)/$(BINARY_NAME) ~/.local/bin/
	@echo "Adding ~/.local/bin to PATH in ~/.zshrc if not already present..."
	@grep -qxF 'export PATH="$$HOME/.local/bin:$$PATH"' ~/.zshrc || echo 'export PATH="$$HOME/.local/bin:$$PATH"' >> ~/.zshrc
	@echo "Installation complete! Restart your terminal or run: source ~/.zshrc"

install-homebrew-style: build
	@echo "Installing $(BINARY_NAME) in Homebrew-style location..."
	@mkdir -p /opt/homebrew/bin 2>/dev/null || mkdir -p /usr/local/bin
	@if [ -d "/opt/homebrew/bin" ]; then \
		cp $(BUILD_DIR)/$(BINARY_NAME) /opt/homebrew/bin/; \
		echo "Installed to /opt/homebrew/bin/"; \
	else \
		cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/; \
		echo "Installed to /usr/local/bin/"; \
	fi

# Development targets
dev-build:
	$(GOBUILD) -race -o $(BUILD_DIR)/$(BINARY_NAME)-dev

lint:
	golangci-lint run

# Docker targets
docker-build:
	docker build -t cloudctl .

# Release targets
release:
	@echo "Building release binaries..."
	mkdir -p $(BUILD_DIR)/release
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/release/$(BINARY_NAME)-linux-amd64
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/release/$(BINARY_NAME)-darwin-amd64
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/release/$(BINARY_NAME)-windows-amd64.exe

help:
	@echo "Available targets:"
	@echo "  build              - Build the binary"
	@echo "  clean              - Clean build artifacts"
	@echo "  test               - Run tests"
	@echo "  deps               - Install dependencies"
	@echo ""
	@echo "Installation options:"
	@echo "  install            - Install to /usr/local/bin (requires sudo)"
	@echo "  install-user       - Install to ~/bin (no sudo required)"
	@echo "  install-zsh        - Install to ~/.local/bin + auto-update PATH in .zshrc"
	@echo "  install-homebrew-style - Install to Homebrew location (auto-detects M1/Intel)"
	@echo ""
	@echo "Development:"
	@echo "  dev-build          - Build with race detector"
	@echo "  lint               - Run linter"
	@echo "  release            - Build release binaries for all platforms"
	@echo "  help               - Show this help"

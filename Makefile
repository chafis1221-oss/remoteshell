.PHONY: build clean dev test release install help

BINARY=remoteshell
BUILD_DIR=build
WEB_DIR=web

# Versi dari git tag atau fallback
VERSION?=v0.01
GIT_COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME?=$(shell date -u '+%Y-%m-%d_%H:%M:%S')

# LDFLAGS untuk inject version
LDFLAGS=-ldflags "-X remoteshell/remoteshell/internal/cli.Version=${VERSION} -X remoteshell/remoteshell/internal/cli.GitCommit=${GIT_COMMIT} -X remoteshell/remoteshell/internal/cli.BuildTime=${BUILD_TIME}"

help:
	@echo "RemoteShell Makefile"
	@echo ""
	@echo "Targets:"
	@echo "  build    - Build frontend + Go binary"
	@echo "  clean    - Clean build artifacts"
	@echo "  dev      - Run in development mode (frontend proxy)"
	@echo "  test     - Run Go tests"
	@echo "  release  - Build release tarballs for all platforms"
	@echo "  install  - Install locally (copy binary to /usr/bin)"
	@echo "  help     - Show this help"

# Build frontend
web/dist:
	@cd $(WEB_DIR) && npm install && npm run build

# Build binary (depends on frontend)
build: web/dist
	@echo "Building $(BINARY)..."
	@go generate ./...
	@go build $(LDFLAGS) -o $(BINARY) ./cmd/remoteshell
	@echo "Build complete: $(BINARY)"

# Clean everything
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY)
	@rm -rf $(BUILD_DIR)
	@cd $(WEB_DIR) && rm -rf dist node_modules
	@go clean

# Development mode (frontend dev server + go run)
dev:
	@echo "Starting development mode..."
	@cd $(WEB_DIR) && npm run dev &
	@go run ./cmd/remoteshell start --dev

# Run tests
test:
	@go test -v ./...

# Release: build for multiple platforms
release: clean
	@mkdir -p $(BUILD_DIR)
	@echo "Building release binaries..."
	@# AMD64
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/remoteshell-linux-amd64 ./cmd/remoteshell
	@# ARM64
	@GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/remoteshell-linux-arm64 ./cmd/remoteshell
	@# ARMv7
	@GOOS=linux GOARCH=arm GOARM=7 go build $(LDFLAGS) -o $(BUILD_DIR)/remoteshell-linux-armv7 ./cmd/remoteshell
	@# Create tarballs
	@cd $(BUILD_DIR) && tar -czf remoteshell-linux-amd64.tar.gz remoteshell-linux-amd64 && rm remoteshell-linux-amd64
	@cd $(BUILD_DIR) && tar -czf remoteshell-linux-arm64.tar.gz remoteshell-linux-arm64 && rm remoteshell-linux-arm64
	@cd $(BUILD_DIR) && tar -czf remoteshell-linux-armv7.tar.gz remoteshell-linux-armv7 && rm remoteshell-linux-armv7
	@# Checksums
	@cd $(BUILD_DIR) && sha256sum *.tar.gz > checksums.txt
	@echo "Release artifacts created in $(BUILD_DIR)/"

# Local install (copy binary to /usr/bin)
install: build
	@echo "Installing to /usr/bin..."
	@sudo cp $(BINARY) /usr/bin/
	@echo "Installed: /usr/bin/$(BINARY)"

# Default target
all: build
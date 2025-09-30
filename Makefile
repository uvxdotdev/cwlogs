.PHONY: build build-all run clean install deps help windows linux macos
.PHONY: windows-x86 windows-x64 linux-x86 linux-x64 darwin-x64 darwin-arm64

# Variables
APP_NAME = cwlogs
VERSION = $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME = $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS = -s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)

# Build the application for current platform
build:
	go build -o $(APP_NAME) .

# Build optimized version for current platform
build-optimized:
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(APP_NAME) .

# Build for all platforms
build-all: clean-dist
	@echo "Building $(APP_NAME) v$(VERSION) for all platforms..."
	@mkdir -p dist
	@$(MAKE) windows linux macos
	@echo "Build completed! Binaries available in dist/"

# Windows builds
windows: windows-x86 windows-x64

windows-x86:
	@echo "Building for Windows x86..."
	@mkdir -p dist/windows-x86
	CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -ldflags="$(LDFLAGS)" -o dist/windows-x86/$(APP_NAME).exe .

windows-x64:
	@echo "Building for Windows x64..."
	@mkdir -p dist/windows-x64
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/windows-x64/$(APP_NAME).exe .

# Linux builds
linux: linux-x86 linux-x64

linux-x86:
	@echo "Building for Linux x86..."
	@mkdir -p dist/linux-x86
	CGO_ENABLED=0 GOOS=linux GOARCH=386 go build -ldflags="$(LDFLAGS)" -o dist/linux-x86/$(APP_NAME) .

linux-x64:
	@echo "Building for Linux x64..."
	@mkdir -p dist/linux-x64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/linux-x64/$(APP_NAME) .

# macOS builds
macos: darwin-x64 darwin-arm64

darwin-x64:
	@echo "Building for macOS Intel..."
	@mkdir -p dist/darwin-x64
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/darwin-x64/$(APP_NAME) .

darwin-arm64:
	@echo "Building for macOS Apple Silicon..."
	@mkdir -p dist/darwin-arm64
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/darwin-arm64/$(APP_NAME) .

# Run the application
run:
	go run main.go

# Clean build artifacts
clean:
	rm -f $(APP_NAME)
	go clean

# Clean distribution builds
clean-dist:
	rm -rf dist/

# Full clean
clean-all: clean clean-dist

# Install dependencies
deps:
	go mod tidy
	go mod download

# Install the binary to GOPATH/bin
install: build-optimized
	go install .

# Run tests (when we add them)
test:
	go test -v ./...

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Show file sizes of built binaries
sizes:
	@if [ -d "dist" ]; then \
		echo "Binary sizes:"; \
		find dist -name "$(APP_NAME)*" -exec ls -lah {} \; | awk '{print "  " $$9 " (" $$5 ")"}'; \
	else \
		echo "No dist directory found. Run 'make build-all' first."; \
	fi

# Show help
help:
	@echo "Available targets:"
	@echo "  build         - Build the $(APP_NAME) binary for current platform"
	@echo "  build-optimized - Build optimized binary for current platform"
	@echo "  build-all     - Build optimized binaries for all platforms"
	@echo "  windows       - Build for all Windows platforms"
	@echo "  windows-x86   - Build for Windows 32-bit"
	@echo "  windows-x64   - Build for Windows 64-bit"
	@echo "  linux         - Build for all Linux platforms"
	@echo "  linux-x86     - Build for Linux 32-bit"
	@echo "  linux-x64     - Build for Linux 64-bit"
	@echo "  macos         - Build for all macOS platforms"
	@echo "  darwin-x64    - Build for macOS Intel"
	@echo "  darwin-arm64  - Build for macOS Apple Silicon"
	@echo "  run           - Run the application directly"
	@echo "  clean         - Remove build artifacts"
	@echo "  clean-dist    - Remove distribution builds"
	@echo "  clean-all     - Remove all build artifacts"
	@echo "  deps          - Install and tidy dependencies"
	@echo "  install       - Install optimized binary to GOPATH/bin"
	@echo "  test          - Run tests"
	@echo "  fmt           - Format Go code"
	@echo "  lint          - Run linter (requires golangci-lint)"
	@echo "  sizes         - Show sizes of built binaries"
	@echo "  help          - Show this help message"
	@echo ""
	@echo "Version: $(VERSION)"
	@echo "Build time: $(BUILD_TIME)"

# Default target
all: deps build-optimized

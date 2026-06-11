# ForensicUSB Makefile
# Targets: build, test, clean, install, docker, lint, release

APP_NAME    := forensicUSB
VERSION     := 1.0.0-MVP
COMMIT      := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME  := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS     := -ldflags="-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME)"
GOFLAGS     := -mod=mod
OUTPUT_DIR  := build

# Detect OS and architecture
GOOS        := $(shell go env GOOS)
GOARCH      := $(shell go env GOARCH)

.PHONY: all build clean test lint install docker help

all: clean test build

## build: Compile the binary for the current platform
build:
	@echo "Building $(APP_NAME) v$(VERSION) for $(GOOS)/$(GOARCH)..."
	@mkdir -p $(OUTPUT_DIR)
	CGO_ENABLED=0 go build $(GOFLAGS) $(LDFLAGS) -o $(OUTPUT_DIR)/$(APP_NAME) ./cmd/forensicUSB/
	@echo "✓ Build complete: $(OUTPUT_DIR)/$(APP_NAME)"

## build-all: Compile for all supported platforms
build-all: build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-windows-amd64

build-linux-amd64:
	@echo "Building for linux/amd64..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build $(GOFLAGS) $(LDFLAGS) -o $(OUTPUT_DIR)/$(APP_NAME)-linux-amd64 ./cmd/forensicUSB/

build-linux-arm64:
	@echo "Building for linux/arm64..."
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build $(GOFLAGS) $(LDFLAGS) -o $(OUTPUT_DIR)/$(APP_NAME)-linux-arm64 ./cmd/forensicUSB/

build-darwin-amd64:
	@echo "Building for darwin/amd64..."
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build $(GOFLAGS) $(LDFLAGS) -o $(OUTPUT_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/forensicUSB/

build-windows-amd64:
	@echo "Building for windows/amd64..."
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build $(GOFLAGS) $(LDFLAGS) -o $(OUTPUT_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/forensicUSB/

## test: Run all tests
test:
	@echo "Running tests..."
	go test $(GOFLAGS) -v -race -count=1 ./...
	@echo "✓ All tests passed"

## test-short: Run tests without race detection (faster)
test-short:
	@echo "Running tests (short mode)..."
	go test $(GOFLAGS) -count=1 ./...
	@echo "✓ All tests passed"

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	go test $(GOFLAGS) -v -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report: coverage.html"

## lint: Run linting
lint:
	@echo "Running linters..."
	@which golangci-lint > /dev/null 2>&1 || (echo "Installing golangci-lint..."; go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...
	@echo "✓ Linting passed"

## vet: Run go vet
vet:
	go vet ./...

## fmt: Format all Go code
fmt:
	go fmt ./...

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(OUTPUT_DIR)/
	rm -f coverage.out coverage.html
	rm -rf /tmp/forensicUSB/
	@echo "✓ Clean complete"

## install: Install the binary to /usr/local/bin
install: build
	@echo "Installing $(APP_NAME) to /usr/local/bin..."
	install -m 755 $(OUTPUT_DIR)/$(APP_NAME) /usr/local/bin/$(APP_NAME)
	@echo "✓ Installed: /usr/local/bin/$(APP_NAME)"

## uninstall: Remove the binary from /usr/local/bin
uninstall:
	@echo "Removing $(APP_NAME)..."
	rm -f /usr/local/bin/$(APP_NAME)
	@echo "✓ Uninstalled"

## docker: Build Docker image
docker:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):v$(VERSION) -t $(APP_NAME):latest .
	@echo "✓ Docker image built: $(APP_NAME):v$(VERSION)"

## release: Build all binaries for release
release: clean build-all
	@echo "Creating release archives..."
	cd $(OUTPUT_DIR) && \
	for f in $(APP_NAME)-*; do \
		tar czf "$$f.tar.gz" "$$f" && \
		sha256sum "$$f.tar.gz" > "$$f.tar.gz.sha256"; \
	done
	@echo "✓ Release archives created in $(OUTPUT_DIR)/"

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^## .+: ' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ": "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}' | \
		sed 's/## //'

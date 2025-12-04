.PHONY: all build build-server build-client clean test run-server run-client install-deps

# Build variables
BINARY_DIR=bin
SERVER_BINARY=$(BINARY_DIR)/securebridge-server
CLIENT_BINARY=$(BINARY_DIR)/securebridge-client
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)

all: build

# Install dependencies
install-deps:
	go mod download
	go mod tidy

# Build both server and client
build: build-server build-client

# Build server
build-server:
	@echo "Building server..."
	@mkdir -p $(BINARY_DIR)
	go build -o $(SERVER_BINARY)$(if $(filter $(GOOS),windows),.exe,) ./cmd/server

# Build client
build-client:
	@echo "Building client..."
	@mkdir -p $(BINARY_DIR)
	go build -o $(CLIENT_BINARY)$(if $(filter $(GOOS),windows),.exe,) ./cmd/client

# Run server (development)
run-server:
	go run ./cmd/server -config config/server.yaml

# Run client (development)
run-client:
	go run ./cmd/client -config config/client.yaml

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html

# Build for multiple platforms
build-all: build-linux build-windows build-darwin

build-linux:
	@echo "Building for Linux..."
	@mkdir -p $(BINARY_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_DIR)/securebridge-server-linux-amd64 ./cmd/server
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_DIR)/securebridge-client-linux-amd64 ./cmd/client

build-windows:
	@echo "Building for Windows..."
	@mkdir -p $(BINARY_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_DIR)/securebridge-server-windows-amd64.exe ./cmd/server
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_DIR)/securebridge-client-windows-amd64.exe ./cmd/client

build-darwin:
	@echo "Building for macOS..."
	@mkdir -p $(BINARY_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_DIR)/securebridge-server-darwin-amd64 ./cmd/server
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_DIR)/securebridge-client-darwin-amd64 ./cmd/client
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_DIR)/securebridge-server-darwin-arm64 ./cmd/server
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_DIR)/securebridge-client-darwin-arm64 ./cmd/client

.PHONY: build install clean test run help

# Build the binary
build:
	go build -o ssg ./cmd/ssg

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/ssg-linux-amd64 ./cmd/ssg
	GOOS=darwin GOARCH=amd64 go build -o bin/ssg-darwin-amd64 ./cmd/ssg
	GOOS=darwin GOARCH=arm64 go build -o bin/ssg-darwin-arm64 ./cmd/ssg
	GOOS=windows GOARCH=amd64 go build -o bin/ssg-windows-amd64.exe ./cmd/ssg

# Install the binary to GOPATH/bin
install:
	go install ./cmd/ssg

# Clean build artifacts
clean:
	rm -f ssg
	rm -rf bin/
	rm -rf dist/

# Run tests
test:
	go test -v ./...

# Run with race detector
test-race:
	go test -race -v ./...

# Download dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Run the development version
run:
	go run ./cmd/ssg

# Show help
help:
	@echo "Available targets:"
	@echo "  build      - Build the SSG binary"
	@echo "  build-all  - Build for multiple platforms"
	@echo "  install    - Install to GOPATH/bin"
	@echo "  clean      - Remove build artifacts"
	@echo "  test       - Run tests"
	@echo "  test-race  - Run tests with race detector"
	@echo "  deps       - Download dependencies"
	@echo "  fmt        - Format code"
	@echo "  lint       - Run linter"
	@echo "  run        - Run development version"
	@echo "  help       - Show this help message"


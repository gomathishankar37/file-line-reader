# Makefile for File Line Reader

# Variables
BINARY_NAME=filereader
GO=go
MAIN_FILE=main.go
TEST_FILE=main_test.go

# Default target - shows available commands
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make build      - Build the binary"
	@echo "  make run        - Run the program with sample.txt"
	@echo "  make run FILE=<path> - Run with custom file"
	@echo "  make clean      - Remove built binary"
	@echo "  make install    - Install the binary to GOPATH/bin"
	@echo "  make fmt        - Format the code"
	@echo "  make all        - Build and run with sample.txt"
	@echo "  make test       - Run the program with sample.txt (same as run)"
	@echo "  make coverage   - Run tests with coverage report"
	@echo "  make test-debug   - Run tests with debug output"


# Build the binary
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	$(GO) build -o $(BINARY_NAME) .
	@echo "Build complete! Binary: ./$(BINARY_NAME)"

# Run the program with sample.txt or custom file
.PHONY: run
run: build
	@echo "Running $(BINARY_NAME)..."
	@./$(BINARY_NAME) $(if $(FILE),$(FILE),sample.txt)

# Clean up the built binary
.PHONY: clean
clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html filereader_test
	@echo "Cleanup complete!"

# Install the binary to GOPATH/bin
.PHONY: install
install: build
	@echo "Installing $(BINARY_NAME) to $$GOPATH/bin..."
	$(GO) install
	@echo "Installation complete!"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...
	@echo "Format complete!"

# Build and run with sample.txt
.PHONY: all
all: build run

# Run Test File
.PHONY: test
test: run
	@echo "Test run complete!"
	$(GO) test -v -count=1
	@echo "Test file execution complete!"

.PHONY: test-debug
test-debug: run
	@echo "Test run complete!"
	$(GO) test -v -count=1 -debug=true
	@echo "Test file execution complete!"

# Run tests with coverage report
.PHONY: coverage
coverage:
	@echo "Running tests with coverage report..."
	$(GO) test -v -cover -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
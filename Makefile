BINARY_NAME=gcs
BUILD_DIR=build
MAIN_DIR=cmd

.DEFAULT_GOAL := all

# Define Go command and flags
GO = go
GOFLAGS = -ldflags="-s -w"

all: run

tidy:
	@echo "Tidying..."
	@$(GO) mod tidy

build:
	@echo "Building..."
	@$(GO) build $(GOFLAGS) -o ./$(BUILD_DIR)/$(BINARY_NAME) $(MAIN_DIR)/main.go
	@echo "✓ Build successful"

run:
	@echo "Running..."
	@$(GO) run $(MAIN_DIR)/main.go

test:
	@echo "Testing..."
	@$(GO) test ./tests -v
	@echo "✓ Test completed"

clean:
	@echo "Cleaning..."
	@rm -f ./$(BUILD_DIR)/$(BINARY_NAME)
	@echo "✓ Cleaned"

.PHONY: all build run test clean tidy

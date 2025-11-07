.PHONY: build build-release run test clean

VERSION ?= 1.0.0
BUILD_TIME = $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

BINARY_NAME=gateway
BUILD_DIR=bin
MAIN_PATH=./cmd/cs-gateway/main.go
DOCKER_IMAGE=gateway:latest

build:
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

build-release:
	@go build -ldflags="-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -trimpath -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

run:
	@go run $(MAIN_PATH)

test:
	@go test -v -race -coverprofile=coverage.out ./...

clean:
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out
	@go clean
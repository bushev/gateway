.PHONY: build-dev build-prod run clean

VERSION ?= 1.0.0
BUILD_TIME = $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

BINARY_NAME=gateway
BUILD_DIR=bin
MAIN_PATH=./cmd/gateway
DOCKER_IMAGE=gateway:latest

build-dev:
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

build-prod:
	@go build -ldflags="-s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME)" -trimpath -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

run:
	@go run $(MAIN_PATH)

clean:
	@rm -rf $(BUILD_DIR)
	@go clean
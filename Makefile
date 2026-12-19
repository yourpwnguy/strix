BINARY := strix
BUILD_DIR := bin
MODULE := github.com/yourpwnguy/strix
GOPATH := $(shell go env GOPATH)

VERSION := $(shell git describe --tags --dirty --always 2>/dev/null || echo dev)

.PHONY: build run clean test cover bench install uninstall fmt vet check

build:
	@mkdir -p $(BUILD_DIR)
	@go build \
		-ldflags "-s -w -X $(MODULE)/cmd.Version=$(VERSION)" \
		-o $(BUILD_DIR)/$(BINARY) \
		.
	@echo "✓ Built $(BUILD_DIR)/$(BINARY) ($(VERSION))"

run: build
	@./$(BUILD_DIR)/$(BINARY)

install: build
	@mkdir -p $(GOPATH)/bin
	@cp $(BUILD_DIR)/$(BINARY) $(GOPATH)/bin/
	@echo "✓ Installed"

uninstall:
	@rm -f $(GOPATH)/bin/$(BINARY)
	@echo "✓ Uninstalled"

clean:
	@rm -rf $(BUILD_DIR)
	@echo "✓ Cleaned"

test:
	@go test -v ./...

cover:
	@go test -cover ./...

bench:
	@go test -run '^$$' -bench . -benchmem ./...

fmt:
	@go fmt ./...

vet:
	@go vet ./...

check: fmt vet test
	@echo "✓ All good"

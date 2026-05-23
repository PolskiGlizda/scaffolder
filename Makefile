BINARY := scaffold
BUILD_DIR := bin

.PHONY: all build test lint install clean

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY) .

test:
	go test -race -count=1 ./...

lint:
	@which golangci-lint > /dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run

install:
	go install .

clean:
	rm -rf $(BUILD_DIR)
	go clean -testcache

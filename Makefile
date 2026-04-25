# WinStatGo Makefile

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names
BINARY_NAME=winstatgo
BINARY_WINDOWS=$(BINARY_NAME).exe

# Build flags
VERSION=1.0.0
BUILD_DATE=$(shell date +%Y-%m-%d)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Linker flags
LDFLAGS=-ldflags "-H windowsgui -s -w -X main.Version=$(VERSION) -X main.GitCommit=$(GIT_COMMIT) -X main.BuildDate=$(BUILD_DATE)"

.PHONY: all build clean test run deps

all: deps build

deps:
	$(GOMOD) download
	$(GOMOD) tidy

build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_WINDOWS) ./cmd/$(BINARY_NAME)

build-debug:
	$(GOBUILD) -o $(BINARY_WINDOWS) ./cmd/$(BINARY_NAME)

test:
	$(GOTEST) -v ./...

clean:
	$(GOCLEAN)
	rm -f $(BINARY_WINDOWS)

run: build
	./$(BINARY_WINDOWS)

# Release build with optimizations
release: deps
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_WINDOWS) ./cmd/$(BINARY_NAME)
	upx --best $(BINARY_WINDOWS) 2>/dev/null || true

# Generate protobuf files (for plugin system)
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		pkg/api/plugin.proto

# Create distribution package
dist: release
	mkdir -p dist
	cp $(BINARY_WINDOWS) dist/
	cp README.md dist/
	cp LICENSE dist/
	cp -r assets dist/
	Compress-Archive -Path dist/* -DestinationPath winstatgo-$(VERSION)-windows-amd64.zip

# Install development dependencies
install-deps:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

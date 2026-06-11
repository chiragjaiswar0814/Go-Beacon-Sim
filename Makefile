.PHONY: all build clean run-beacon run-server test

all: build

build:
	@echo "Building beacon agent..."
	@go build -o bin/beacon.exe cmd/beacon/main.go
	@echo "Building mock C2 server..."
	@go build -o bin/server.exe cmd/server/main.go
	@echo "Build complete!"

clean:
	@echo "Cleaning build artifacts..."
	@if exist bin rmdir /s /q bin
	@echo "Clean complete!"

run-beacon:
	@go run cmd/beacon/main.go -url http://localhost:8443/beacon -interval 30s -jitter 0.3 -profile browser -skip-tls-verify

run-server:
	@go run cmd/server/main.go -port 8443

test:
	@go test -v ./...

deps:
	@go mod download
	@go mod tidy

.PHONY: build clean test deps build-plugin

# Build the application
build:
	go build -o lego-proxy ./cmd/lego-proxy

# Build the Traefik plugin
build-plugin:
	cd plugin && go build -buildmode=plugin -o acme-proxy-provider.so .

# Clean build artifacts
clean:
	rm -f lego-proxy
	rm -f lego-proxy.exe
	go clean

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run tests
test:
	go test ./...

# Install dependencies and build
all: deps build

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o lego-proxy-linux-amd64 ./cmd/lego-proxy
	GOOS=windows GOARCH=amd64 go build -o lego-proxy-windows-amd64.exe ./cmd/lego-proxy
	GOOS=darwin GOARCH=amd64 go build -o lego-proxy-darwin-amd64 ./cmd/lego-proxy

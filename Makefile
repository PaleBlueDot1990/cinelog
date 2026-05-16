.PHONY: run build test clean

# Run the development server
run:
	go run main.go

# Build the binary
build:
	go build -o bin/cinelog main.go

# Run tests
test:
	go test ./... -v

# Run tests with coverage
test-coverage:
	go test ./... -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/ coverage.out coverage.html cinelog.db

# Install dependencies
deps:
	go mod tidy

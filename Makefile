.PHONY: build run test clean sqlc-generate migrate-up migrate-down

# Build the application
build:
	go build -o bin/api cmd/api/main.go

# Run the application
run:
	go run cmd/api/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Generate SQLC code
sqlc-generate:
	sqlc generate -f db/sqlc.yaml

# Database migrations
migrate-up:
	@echo "Migrations will be run automatically when the application starts"
	@echo "Or you can run them manually using the migration runner in the code"

migrate-down:
	@echo "Migration rollback to be implemented in future tasks"

# Install development dependencies
dev-deps:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Tidy dependencies
tidy:
	go mod tidy
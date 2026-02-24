# angel-challenge

Go project with package-oriented design.

## Project Structure

```
angel-challenge/
├── cmd/                    # Application entry points
│   └── server/            # Main application
│       └── main.go
├── internal/              # Private application code
│   ├── app/              # Application logic/use cases
│   ├── domain/           # Business logic and entities
│   └── infrastructure/   # External dependencies (DB, APIs, etc.)
├── pkg/                   # Public library code (reusable packages)
├── api/                   # API definitions
│   └── openapi/          # OpenAPI/Swagger specs
├── configs/              # Configuration files
├── scripts/              # Build and deployment scripts
├── test/                 # Additional test data and helpers
├── docs/                 # Documentation
├── go.mod                # Go module definition
├── go.sum                # Go module checksums
├── Makefile              # Build automation
└── .gitignore           # Git ignore rules
```

## Package Organization

### cmd/
Contains the application entry points. Each subdirectory is a separate executable.

### internal/
Private application code that cannot be imported by other projects.

- **app/**: Application-specific logic, use cases, and business workflows
- **domain/**: Core business logic, entities, and domain models
- **infrastructure/**: Implementation of external dependencies (databases, APIs, message queues)

### pkg/
Public packages that can be imported by other projects (use sparingly).

### api/
API contracts and specifications (OpenAPI, gRPC proto files, GraphQL schemas).

## Getting Started

```bash
# Install dependencies
go mod download

# Build the application
make build

# Run the application
make run

# Run tests
make test

# Run linter
make lint
```

## Development

```bash
# Format code
make fmt

# Clean build artifacts
make clean
```

## License

MIT

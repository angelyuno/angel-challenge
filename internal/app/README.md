# Application Layer

This package contains application-specific business logic and use cases.

## Purpose
- Orchestrate domain objects to perform use cases
- Handle application workflows
- Coordinate between domain and infrastructure

## Example Structure
```
app/
├── usecases/    # Application use cases
├── dto/         # Data transfer objects
└── services/    # Application services
```

## Guidelines
- Use cases orchestrate domain logic
- DTOs define input/output contracts
- Services coordinate complex operations

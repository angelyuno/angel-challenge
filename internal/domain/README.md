# Domain Layer

This package contains the core business logic and domain models.

## Purpose
- Define business entities and value objects
- Implement domain logic and business rules
- Remain independent of external frameworks and infrastructure

## Example Structure
```
domain/
├── entities/      # Business entities
├── services/      # Domain services
├── repositories/  # Repository interfaces
└── errors/        # Domain-specific errors
```

## Guidelines
- Keep this layer pure Go with minimal dependencies
- No database, HTTP, or external service code here
- Define interfaces that infrastructure will implement

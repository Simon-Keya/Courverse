# ADR-001: Go modular monolith

- Status: Accepted and implemented as the deployment baseline
- Decision: Build one Go/Gin API with explicit domain modules and a separate worker process from the same codebase.
- Context: Small founding team, limited budget, moderate initial complexity; independent microservices would add deployment, observability and data consistency overhead.
- Consequences: Clear module boundaries are mandatory. Split services only when a proven operational or scaling need exists.

# ADR-005 — Explicit PostgreSQL migrations and pgx/sqlc

- Status: Accepted for Stage 2
- Context: The legacy TypeORM application can synchronize schema from entity metadata. That behaviour is unsuitable as the schema authority for the replacement backend.
- Decision: Use ordered golang-migrate SQL migrations, PostgreSQL constraints as the final integrity boundary, pgx/v5 for database access and sqlc for generated typed query methods. No production auto-synchronisation.
- Consequences: Schema changes are reviewed, versioned and deployed before dependent application code. Rollbacks are deliberate and tested; destructive down migrations are not a production rollback mechanism.

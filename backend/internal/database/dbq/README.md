# dbq — Stage 2 identity/outbox query boundary

This package is a hand-written, typed query layer used by the Stage 2 identity and outbox repositories. Its SQL is mirrored by the checked-in SQLC query sources in `db/queries/identity.sql` and `db/queries/outbox.sql` so CI can validate the SQL/schema contract with SQLC v1.29.0.

It is intentionally **not described as SQLC-generated code**. The repository boundary is already in place: HTTP handlers call application services, and identity/outbox repositories own query execution and transaction boundaries. Refresh rotation retains `FOR UPDATE` row locking; outbox claiming retains `FOR UPDATE SKIP LOCKED`.

Run `sqlc generate` and `sqlc vet` from `backend/` as part of the root CI workflow. The generated package is not a runtime dependency of this hand-written adapter. Catalogue, asset, learning and certificate query extraction is owned by their respective feature stages.

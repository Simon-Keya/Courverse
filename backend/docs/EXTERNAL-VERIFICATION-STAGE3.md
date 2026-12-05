# Stage 3 external verification checklist

Run these checks from the Go backend repository using Go 1.24.13 and a disposable PostgreSQL 17 database. Do not point migration smoke tests at production.

## 1. Toolchain and source checks

```powershell
go version
gofmt -w (Get-ChildItem -Recurse -Filter *.go | ForEach-Object FullName)
go mod tidy
go mod verify
sqlc generate
go test ./...
go test -race ./...
go vet ./...
go build -trimpath ./cmd/api
go build -trimpath ./cmd/bootstrap-admin
go build -trimpath ./cmd/worker
```

`sqlc generate` is still part of Stage 2 closure. It must consume both `000001_initial_schema.up.sql` and `000002_catalogue_course_studio.up.sql`; generated repository integration remains to be completed separately.

## 2. PostgreSQL migration

```powershell
$env:DATABASE_URL = "postgres://courverse:courverse-local-only@localhost:5432/courverse?sslmode=disable"
migrate -path db/migrations -database $env:DATABASE_URL up
psql $env:DATABASE_URL -v ON_ERROR_STOP=1 -f db/tests/assert_schema.sql
```

Confirm migrations `000001`, `000002` and `000003` are recorded. The down migration is destructive and must only be tested against a disposable database.

## 3. Database integration tests

```powershell
$env:TEST_DATABASE_URL = $env:DATABASE_URL
go test -race ./internal/catalog ./internal/httpapi/handlers ./internal/identity ./internal/outbox
```

The new catalog integration test creates a temporary transaction and verifies that published course versions, modules and lessons reject mutation with SQLSTATE `55000`. Add a full workflow test with a seeded author, reviewer and administrator before production acceptance.

## 4. API workflow acceptance

Using verified staff test accounts, verify:

1. Anonymous visitor can list active categories, search published courses, filter by category/difficulty and read published course details.
2. Learner cannot call any `/staff` write endpoint.
3. Course author can create a draft and is assigned as its AUTHOR; author can edit only assigned courses.
4. Author can add modules and structured reading lessons; unknown block types and malformed content are rejected.
5. Author can submit a non-empty course for review; invalid state transitions are rejected.
6. Reviewer sees only their assigned review queue, can request changes with a message, or approve.
7. An author can edit a changes-requested draft and resubmit it.
8. Only an administrator can publish an approved course.
9. Published version rows, modules, lessons, lesson versions, resources and category memberships reject mutation.
10. Creating a new draft from a published course leaves the previous published version publicly visible until the new version is approved and published.
11. Archiving removes a course from public discovery without deleting its history.
12. Duplicate slug/category/course assignment conflicts return safe conflict errors.

## 5. Frontend acceptance

From the Next.js frontend repository:

```powershell
npm ci
npm run typecheck
npm run lint
npm test -- --run
npm run build
```

Browser-check visitor catalogue search/filter/detail, author login and course creation, metadata editing, module/reading lesson creation/editing, PDF/image upload and download, admin staff assignment/removal, submission, reviewer queue feedback/approval, admin publication, category management, mobile layouts, keyboard focus and error/loading/empty states.

## 6. S3-compatible storage and malware scanning

The implementation uses S3-compatible storage. MinIO is provided for local development; staging/production may use any compatible private bucket. Configure `STORAGE_ENDPOINT`, `STORAGE_PUBLIC_ENDPOINT`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`, `STORAGE_REGION`, `STORAGE_USE_SSL` and `CLAMAV_ADDRESS`. When storage is enabled, ClamAV is mandatory and scanning fails closed.

For local Docker Compose, start the asset services:

```powershell
docker compose --profile assets up -d minio clamav minio-init
```

Use `STORAGE_ENDPOINT=minio:9000` for the API-to-MinIO connection and `STORAGE_PUBLIC_ENDPOINT=localhost:9000` for browser-facing presigned URLs in Docker Desktop. If the API runs directly on the host, use `STORAGE_ENDPOINT=localhost:9000`, `STORAGE_PUBLIC_ENDPOINT=localhost:9000` and `CLAMAV_ADDRESS=localhost:3310`. The public endpoint is used only to sign URLs; storage reads and writes use the internal endpoint. Update `infrastructure/minio-cors.json` so `AllowedOrigins` contains the exact frontend origin before deployment.

Verify: private bucket access, presigned POST policy expiry, browser CORS, 50 MiB limit, MIME allowlist, file-signature verification, SHA-256 persistence, conditional ETag copy under concurrent/repeated POST attempts, ClamAV clean/infected/unavailable cases, upload ownership, cross-course attachment rejection, signed GET expiry and expired-upload cleanup. Never accept arbitrary client-supplied storage keys as proof of an upload.

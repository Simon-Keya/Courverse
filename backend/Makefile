.PHONY: run test test-race test-integration fmt vet build build-admin migrate-up migrate-down sqlc docker-up docker-down backup restore prune-backups
run:
	go run ./cmd/api
test:
	go test ./...
test-race:
	go test -race ./...
test-integration:
	TEST_DATABASE_URL="$${DATABASE_URL}" go test -race ./...
fmt:
	gofmt -w $$(find . -name '*.go' -type f)
vet:
	go vet ./...
build:
	go build -trimpath -ldflags='-s -w' -o bin/courverse-api ./cmd/api
build-admin:
	go build -trimpath -ldflags='-s -w' -o bin/bootstrap-admin ./cmd/bootstrap-admin
sqlc:
	sqlc generate
migrate-up:
	migrate -path db/migrations -database "$${DATABASE_URL}" up
migrate-down:
	migrate -path db/migrations -database "$${DATABASE_URL}" down 1
docker-up:
	docker compose up --build -d
docker-down:
	docker compose down

backup:
	./ops/backup-postgres.sh
restore:
	@test -n "$(BACKUP_FILE)" || (echo 'Set BACKUP_FILE=/path/to/backup.dump[.age]' >&2; exit 2)
	@test -n "$(CONFIRM_TARGET)" || (echo 'Set CONFIRM_TARGET=database_name' >&2; exit 2)
	./ops/restore-postgres.sh "$(BACKUP_FILE)" --confirm-target="$(CONFIRM_TARGET)"
prune-backups:
	./ops/prune-backups.sh

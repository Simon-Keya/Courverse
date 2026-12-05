$ErrorActionPreference = 'Stop'
$goFiles = Get-ChildItem -Path . -Recurse -Filter '*.go' | ForEach-Object { $_.FullName }
if ($goFiles.Count -gt 0) { gofmt -w $goFiles }
go test ./...
go test -race ./...
go vet ./...
go build -trimpath ./cmd/api
go build -trimpath ./cmd/bootstrap-admin
sqlc generate
Write-Host 'Courverse Stage 2 checks completed.' -ForegroundColor Green

$ErrorActionPreference = 'Stop'
if (-not (Test-Path '.env')) {
  Copy-Item '.env.example' '.env'
  Write-Host 'Created .env from .env.example. Set both secrets before continuing.' -ForegroundColor Yellow
  exit 1
}
docker compose up --build -d
docker compose ps
Write-Host 'API: http://localhost:8080/api/v1' -ForegroundColor Green
Write-Host 'Liveness: http://localhost:8080/health/live'
Write-Host 'Readiness: http://localhost:8080/health/ready'

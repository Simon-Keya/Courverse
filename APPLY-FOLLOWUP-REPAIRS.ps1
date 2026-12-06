$ErrorActionPreference = "Stop"
$frontend = Join-Path $PSScriptRoot "frontend"
$newConfig = Join-Path $frontend "vitest.config.mts"
$oldConfig = Join-Path $frontend "vitest.config.ts"
if ((Test-Path -LiteralPath $newConfig) -and (Test-Path -LiteralPath $oldConfig)) {
    Remove-Item -LiteralPath $oldConfig -Force
    Write-Host "Removed stale frontend/vitest.config.ts; vitest.config.mts is retained." -ForegroundColor Green
} elseif (Test-Path -LiteralPath $newConfig) {
    Write-Host "No stale Vitest config found; vitest.config.mts is present." -ForegroundColor Green
} else {
    throw "Expected frontend/vitest.config.mts was not found. No config was removed."
}

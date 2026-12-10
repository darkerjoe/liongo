# Pre-delivery self check: gofmt + build + vet + test
# Usage: powershell -ExecutionPolicy Bypass -File .\scripts\check.ps1
Set-Location (Split-Path (Split-Path $PSScriptRoot -Parent) -Parent)

Write-Host "[1/4] gofmt -l ." -ForegroundColor Cyan
$unformatted = gofmt -l .
if ($unformatted) {
    Write-Host "unformatted files:" -ForegroundColor Red
    $unformatted | ForEach-Object { Write-Host "  $_" }
    Write-Host "fix: gofmt -w ." -ForegroundColor Yellow
    exit 1
}

Write-Host "[2/4] go build ./..." -ForegroundColor Cyan
go build ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "[3/4] go vet ./..." -ForegroundColor Cyan
go vet ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "[4/4] go test ./..." -ForegroundColor Cyan
go test ./... -count=1
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "all checks passed" -ForegroundColor Green

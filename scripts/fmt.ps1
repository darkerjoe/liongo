# Format the whole repository and verify (FC-34)
# Usage (Windows PowerShell 5.1 or PowerShell 7):
#   powershell -ExecutionPolicy Bypass -File .\scripts\fmt.ps1
# Or just:
#   gofmt -w .
#   gofmt -l .
Write-Host "gofmt -w ."
gofmt -w .

$left = gofmt -l .
if ($left) {
    Write-Host "still unformatted:" -ForegroundColor Red
    $left | ForEach-Object { Write-Host "  $_" }
    exit 1
}

Write-Host "format check passed" -ForegroundColor Green

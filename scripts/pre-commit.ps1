# Liongo pre-commit check (staged Go files only)
# Used by .githooks/pre-commit, or run manually:
#   powershell -ExecutionPolicy Bypass -File .\scripts\pre-commit.ps1
$root = git rev-parse --show-toplevel 2>$null
if ($LASTEXITCODE -ne 0 -or -not $root) {
    Write-Host "not a git repository, skip pre-commit check"
    exit 0
}
Set-Location $root

$files = git diff --cached --name-only --diff-filter=ACM -- '*.go'
if (-not $files) {
    exit 0
}

$unformatted = @()
foreach ($file in $files) {
    if (Test-Path $file) {
        $out = gofmt -l $file
        if ($out) { $unformatted += $out }
    }
}

if ($unformatted.Count -gt 0) {
    Write-Host "gofmt check failed:" -ForegroundColor Red
    $unformatted | ForEach-Object { Write-Host "  $_" }
    Write-Host ""
    Write-Host "fix: gofmt -w .  then git add again" -ForegroundColor Yellow
    exit 1
}

Write-Host "pre-commit: gofmt ok" -ForegroundColor Green
exit 0

# Install git hooks: point core.hooksPath to .githooks
# Usage:
#   cd C:\lg-workspace\liongo
#   git init                      # only if not a repo yet
#   powershell -ExecutionPolicy Bypass -File .\dev\scripts\install-hooks.ps1
$root = git rev-parse --show-toplevel 2>$null
if ($LASTEXITCODE -ne 0 -or -not $root) {
    Write-Host "not a git repository." -ForegroundColor Yellow
    Write-Host "run: git init"
    Write-Host "then run this script again."
    exit 1
}
Set-Location $root

git config core.hooksPath .githooks
Write-Host "core.hooksPath = .githooks" -ForegroundColor Green
Write-Host ""
Write-Host "enabled hooks:"
Get-ChildItem .githooks -File | ForEach-Object { Write-Host "  $($_.Name)" }
Write-Host ""
Write-Host "verify: touch an unformatted .go file -> git add -> git commit (should be blocked)."

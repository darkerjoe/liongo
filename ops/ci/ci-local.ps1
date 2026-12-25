#requires -Version 5.1
[CmdletBinding()]
param(
    [ValidateSet('test', 'race', 'sqlserver', 'integration', 'all')]
    [string]$Job = 'test',
    [switch]$SkipDocker,
    [switch]$SkipCoverage,
    [switch]$KeepServices,
    [string]$ComposeFile = ''
)

$ErrorActionPreference = 'Continue'
$script:RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
if ([string]::IsNullOrWhiteSpace($ComposeFile)) {
    $ComposeFile = Join-Path $script:RepoRoot 'docker-compose.ci.yml'
}
$ComposeFile = (Resolve-Path $ComposeFile).Path
Set-Location $script:RepoRoot
$env:GOWORK = 'off'

function Invoke-Go {
    param([Parameter(Mandatory = $true)][string[]]$GoArgs)
    Write-Host "`n> go $($GoArgs -join ' ')" -ForegroundColor Cyan
    & go @GoArgs
    if ($LASTEXITCODE -ne 0) {
        throw "go $($GoArgs -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Test-ModuleCoordinateGuard {
    Write-Host "`n> module coordinate guard" -ForegroundColor Cyan
    $module = (& go list -m 2>&1 | Out-String).Trim()
    if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($module)) {
        throw 'module coordinate guard: go list -m failed'
    }
    Write-Host "module=$module"

    $tag = (& git tag --points-at HEAD 2>$null | Sort-Object | Select-Object -Last 1)
    if ($tag -match '^v(\d+)\.') {
        $major = [int]$Matches[1]
        if ($major -ge 2) {
            if ($module -notmatch "/v$major$") {
                throw "tag $tag requires module path suffix /v$major"
            }
        } elseif ($module -match '/v[0-9]+$') {
            throw "v0/v1 tag $tag must not use a /vN module path"
        }
    }

    if ($module -match '/v[0-9]+$') {
        $bad = Get-ChildItem -Path $script:RepoRoot -Recurse -Filter '*.go' -File |
            Select-String -Pattern 'github.com/darkerjoe/liongo/' |
            Where-Object { $_.Line -notmatch [regex]::Escape("$module/") }
        if ($bad) {
            $bad | Select-Object -First 10 | ForEach-Object { Write-Host "$($_.Path):$($_.LineNumber): $($_.Line.Trim())" }
            throw 'import path does not match module path'
        }
    } else {
        $bad = Get-ChildItem -Path $script:RepoRoot -Recurse -Filter '*.go' -File |
            Select-String -Pattern 'github.com/darkerjoe/liongo/v'
        if ($bad) {
            $bad | Select-Object -First 10 | ForEach-Object { Write-Host "$($_.Path):$($_.LineNumber): $($_.Line.Trim())" }
            throw 'unexpected /vN import on v0/v1 module path'
        }
    }
}

function Test-GoFormat {
    Write-Host "`n> gofmt check" -ForegroundColor Cyan
    $files = @(& gofmt -l .)
    if ($files.Count -gt 0) {
        $files | ForEach-Object { Write-Host "  $_" }
        throw 'gofmt check failed'
    }
}

function Invoke-ExternalModuleSmoke {
    Write-Host "`n> external module smoke" -ForegroundColor Cyan
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ('liongo-smoke-' + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    $oldWork = $env:GOWORK
    try {
        Push-Location $tmp
        $env:GOWORK = 'off'
        & go mod init smoke 2>$null | Out-Null
        if ($LASTEXITCODE -ne 0) { throw 'smoke: go mod init failed' }
        & go mod edit '-require=github.com/darkerjoe/liongo@v0.22.0'
        if ($LASTEXITCODE -ne 0) { throw 'smoke: go mod edit require failed' }
        & go mod edit "-replace=github.com/darkerjoe/liongo=$script:RepoRoot"
        if ($LASTEXITCODE -ne 0) { throw 'smoke: go mod edit replace failed' }
        $main = @'
package main

import (
    "github.com/darkerjoe/liongo"
    "github.com/darkerjoe/liongo/core"
)

func main() {
    _ = liongo.Options{}
    _ = core.Reply{}
}
'@
        [IO.File]::WriteAllText((Join-Path $tmp 'main.go'), $main, (New-Object System.Text.UTF8Encoding($false)))
        & go mod tidy 2>$null
        if ($LASTEXITCODE -ne 0) { throw 'smoke: go mod tidy failed' }
        & go build ./...
        if ($LASTEXITCODE -ne 0) { throw 'smoke: go build failed' }
    } finally {
        Pop-Location
        $env:GOWORK = $oldWork
        Remove-Item -Path $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}

function Invoke-Coverage {
    if ($SkipCoverage) {
        Write-Host "`n> coverage gate skipped" -ForegroundColor Yellow
        return
    }
    Write-Host "`n> coverage gate" -ForegroundColor Cyan
    $packages = @(& go list ./... | Where-Object {
        $_ -notmatch '/dev/examples/' -and $_ -notmatch '/dev/bench' -and $_ -notmatch '/cmd/'
    })
    if ($LASTEXITCODE -ne 0 -or $packages.Count -eq 0) {
        throw 'coverage: no packages found'
    }
    $coverageFile = Join-Path $script:RepoRoot 'coverage.out'
    try {
        Invoke-Go -GoArgs (@('test') + $packages + @('-coverprofile', $coverageFile, '-count=1', '-timeout', '300s'))
        $totalLine = (& go tool cover "-func=$coverageFile" 2>&1 | Select-Object -Last 1)
        if ($LASTEXITCODE -ne 0 -or $totalLine -notmatch '([0-9.]+)%') {
            throw "coverage: cannot calculate total ($totalLine)"
        }
        $total = [double]$Matches[1]
        Write-Host "total coverage: $total%"
        if ($total -lt 60) {
            throw "coverage ${total}% is below 60%"
        }
    } finally {
        Remove-Item -Path $coverageFile -Force -ErrorAction SilentlyContinue
    }
}

function Invoke-TestJob {
    Invoke-Go -GoArgs @('mod', 'download')
    Test-ModuleCoordinateGuard
    Invoke-Go -GoArgs @('build', './...')
    Invoke-Go -GoArgs @('vet', './...')
    Invoke-Go -GoArgs @('test', './...', '-count=1', '-timeout', '300s')
    Invoke-ExternalModuleSmoke
    Invoke-Coverage
    Test-GoFormat
}

function Invoke-RaceJob {
    $env:CGO_ENABLED = '1'
    Invoke-Go -GoArgs @('test', '-race', '.', './core/...', './ddd/...', './internal/...', './mvc/...', './orm/...', '-count=1', '-timeout', '600s')
}

function Invoke-SQLServerJob {
    Invoke-Go -GoArgs @('test', './internal/db/sqlserver', './internal/authz/mysql', '-count=1', '-timeout', '300s')
}

function Invoke-IntegrationJob {
    Invoke-Go -GoArgs @('test', './internal/filesystem/s3', '-count=1', '-timeout', '300s')
}

function Get-ServiceNames {
    param([string]$SelectedJob)
    switch ($SelectedJob) {
        'test' { return @('mysql', 'postgres') }
        'race' { return @('mysql', 'postgres') }
        'sqlserver' { return @('sqlserver') }
        'integration' { return @('minio') }
        'all' { return @('mysql', 'postgres', 'sqlserver', 'minio') }
    }
}

$services = @(Get-ServiceNames $Job)
$started = $false

if (-not $SkipDocker) {
    if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
        throw 'docker is not available; use -SkipDocker with existing services and DSNs'
    }
    Write-Host "Starting CI services: $($services -join ', ')" -ForegroundColor Cyan
    & docker compose -f $ComposeFile up -d --wait @services
    if ($LASTEXITCODE -ne 0) {
        throw 'docker compose up failed'
    }
    $started = $true

    if ($services -contains 'mysql' -and [string]::IsNullOrWhiteSpace($env:LIONGO_MYSQL_DSN)) {
        $env:LIONGO_MYSQL_DSN = 'root@tcp(127.0.0.1:13306)/godevelop?charset=utf8mb4&parseTime=true&loc=UTC'
    }
    if ($services -contains 'postgres' -and [string]::IsNullOrWhiteSpace($env:LIONGO_POSTGRES_DSN)) {
        $env:LIONGO_POSTGRES_DSN = 'postgres://postgres:postgres@127.0.0.1:15432/postgres?sslmode=disable'
    }
    if ($services -contains 'sqlserver' -and [string]::IsNullOrWhiteSpace($env:LIONGO_SQLSERVER_DSN)) {
        $env:LIONGO_SQLSERVER_DSN = 'sqlserver://sa:Liongo%21Passw0rd2026@127.0.0.1:11433?database=master&encrypt=disable'
    }
    if ($services -contains 'minio') {
        if ([string]::IsNullOrWhiteSpace($env:LIONGO_S3_ENDPOINT)) { $env:LIONGO_S3_ENDPOINT = 'http://127.0.0.1:19000' }
        if ([string]::IsNullOrWhiteSpace($env:LIONGO_S3_BUCKET)) { $env:LIONGO_S3_BUCKET = 'liongo-test' }
        if ([string]::IsNullOrWhiteSpace($env:LIONGO_S3_ACCESS_KEY)) { $env:LIONGO_S3_ACCESS_KEY = 'minio' }
        if ([string]::IsNullOrWhiteSpace($env:LIONGO_S3_SECRET_KEY)) { $env:LIONGO_S3_SECRET_KEY = 'minio123' }
    }
    if ($services -contains 'minio') {
        $ready = $false
        for ($i = 0; $i -lt 60; $i++) {
            try {
                Invoke-WebRequest -Uri 'http://127.0.0.1:19000/minio/health/live' -UseBasicParsing -TimeoutSec 2 | Out-Null
                $ready = $true
                break
            } catch {
                Start-Sleep -Seconds 1
            }
        }
        if (-not $ready) {
            & docker compose -f $ComposeFile logs minio
            throw 'MinIO did not become ready'
        }
    }
} else {
    Write-Host 'Docker startup skipped; using existing service environment/DSNs.' -ForegroundColor Yellow
}

try {
    switch ($Job) {
        'test' { Invoke-TestJob }
        'race' { Invoke-RaceJob }
        'sqlserver' { Invoke-SQLServerJob }
        'integration' { Invoke-IntegrationJob }
        'all' {
            Invoke-TestJob
            Invoke-RaceJob
            Invoke-SQLServerJob
            Invoke-IntegrationJob
        }
    }
    Write-Host "`nLocal CI job '$Job' passed." -ForegroundColor Green
} finally {
    if ($started -and -not $KeepServices) {
        Write-Host "Stopping CI services..." -ForegroundColor Cyan
        & docker compose -f $ComposeFile down
    }
}

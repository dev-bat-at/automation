$ErrorActionPreference = "Stop"
$root = Split-Path $PSScriptRoot -Parent
Set-Location $root

if (Test-Path (Join-Path $root ".git")) {
    Write-Host "Updating automation from Git..." -ForegroundColor Cyan
    git pull
    if ($LASTEXITCODE -ne 0) {
        throw "git pull failed - fix conflicts or check network"
    }
} else {
    Write-Host "Not a git repo - skipping git pull, rebuilding binary only." -ForegroundColor Yellow
    Write-Host 'To enable updates: git clone <repo-url> submit-automation' -ForegroundColor Yellow
}

& (Join-Path $PSScriptRoot "install.ps1")

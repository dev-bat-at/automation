$ErrorActionPreference = "Stop"
$dest = Join-Path $env:USERPROFILE "go\bin\automation.exe"
$root = Split-Path $PSScriptRoot -Parent
Write-Host "Installing automation to $dest"
Set-Location $root
go build -o $dest .
Write-Host ""
Write-Host "Done. From any Flutter project:" -ForegroundColor Green
Write-Host "  automation doctor"
Write-Host "  automation build"
Write-Host ""
Get-Command automation | Format-List Source
& automation --version

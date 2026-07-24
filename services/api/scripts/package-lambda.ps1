# Packages the Go Lambda binary for AWS (linux/arm64 + zip).
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

New-Item -ItemType Directory -Force -Path "bin" | Out-Null

$env:GOOS = "linux"
$env:GOARCH = "arm64"
$env:CGO_ENABLED = "0"

Write-Host "Building bootstrap (linux/arm64)..."
go build -tags lambda.norpc -ldflags="-s -w" -o "bin/bootstrap" ./cmd/lambda
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

$zipPath = Join-Path (Get-Location) "bin\bootstrap.zip"
if (Test-Path $zipPath) { Remove-Item $zipPath -Force }

Write-Host "Zipping bin/bootstrap -> bin/bootstrap.zip"
Compress-Archive -Path "bin\bootstrap" -DestinationPath $zipPath -Force

# AWS Lambda expects the file named "bootstrap" at zip root.
# Compress-Archive on Windows stores "bootstrap" correctly when path is bin\bootstrap.

Write-Host "Done: $zipPath"
Get-Item $zipPath | Format-List FullName, Length

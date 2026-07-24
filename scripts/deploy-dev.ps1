<#
.SYNOPSIS
  Build Lambda zip and terraform apply the GearHound API to AWS (dev).

.EXAMPLE
  .\scripts\deploy-dev.ps1 -DbPassword "YourStrongPassword!"

.EXAMPLE
  $env:TF_VAR_db_password = "YourStrongPassword!"
  .\scripts\deploy-dev.ps1
#>
param(
  [string]$DbPassword = $env:TF_VAR_db_password,
  [string]$AwsRegion = "ap-southeast-1",
  [switch]$SkipApply,
  [switch]$PlanOnly
)

$ErrorActionPreference = "Stop"

function Require-Cmd($name) {
  if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
    throw "Required tool not found: $name. Install it and ensure it is on PATH."
  }
}

# Prefer user-local portable tools if present.
$userGo = Join-Path $env:USERPROFILE "tools\go\bin"
$userTf = Join-Path $env:USERPROFILE "tools\terraform"
$pyAws = Join-Path $env:APPDATA "Python\Python314\Scripts"
if (Test-Path $userGo) { $env:Path = "$userGo;$env:Path" }
if (Test-Path $userTf) { $env:Path = "$userTf;$env:Path" }
if (Test-Path $pyAws) { $env:Path = "$pyAws;$env:Path" }

Require-Cmd go
Require-Cmd terraform

if ([string]::IsNullOrWhiteSpace($DbPassword)) {
  throw "Pass -DbPassword or set TF_VAR_db_password"
}

# RDS MasterUserPassword: printable ASCII except '/', '@', '"', and space.
if ($DbPassword.IndexOfAny([char[]]@('/', '@', '"', ' ')) -ge 0) {
  throw 'DbPassword cannot contain /, @, quotes, or spaces (RDS restriction). Example: NoventraDev123!'
}

$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$ApiRoot = Join-Path $RepoRoot "services\api"
$TfDir = Join-Path $RepoRoot "infra\environments\dev"
$ZipPath = Join-Path $ApiRoot "bin\bootstrap.zip"

if (Get-Command aws -ErrorAction SilentlyContinue) {
  Write-Host "==> Checking AWS identity"
  aws sts get-caller-identity --region $AwsRegion | Out-Host
} else {
  Write-Host "==> AWS CLI not on PATH; Terraform will use env vars / shared credentials file"
  if (-not $env:AWS_ACCESS_KEY_ID -and -not (Test-Path (Join-Path $env:USERPROFILE ".aws\credentials"))) {
    throw "No AWS credentials found. Run 'aws configure' or set AWS_ACCESS_KEY_ID / AWS_SECRET_ACCESS_KEY."
  }
}

Write-Host "==> Packaging Lambda"
& (Join-Path $ApiRoot "scripts\package-lambda.ps1")
if (-not (Test-Path $ZipPath)) {
  throw "Missing zip: $ZipPath"
}

$ZipAbs = (Resolve-Path $ZipPath).Path

Push-Location $TfDir
try {
  Write-Host "==> terraform init"
  terraform init -input=false

  $tfArgs = @(
    "-var=db_password=$DbPassword",
    "-var=aws_region=$AwsRegion",
    "-var=lambda_zip_path=$ZipAbs"
  )

  if ($PlanOnly -or $SkipApply) {
    Write-Host "==> terraform plan"
    terraform plan @tfArgs
    return
  }

  Write-Host "==> terraform apply"
  terraform apply -auto-approve @tfArgs

  Write-Host ""
  Write-Host "Outputs:"
  terraform output

  $endpoint = terraform output -raw api_endpoint
  Write-Host ""
  Write-Host "API endpoint: $endpoint"
  Write-Host "Health check: curl $endpoint/health"
  Write-Host ""
  Write-Host "Next: apply SQL migrations to Postgres, then point Flutter at:"
  Write-Host "  flutter run --dart-define=API_BASE_URL=$endpoint"
  Write-Host ""
  Write-Host "Tip: if this file opens in an editor instead of running, use:"
  Write-Host '  powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\deploy-dev.ps1 -DbPassword "..."'
}
finally {
  Pop-Location
}

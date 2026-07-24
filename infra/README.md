# GearHound Phase 1 Terraform (dev)

Deploys VPC, Aurora PostgreSQL Serverless v2, S3 media/documents buckets, Lambda (Go), and HTTP API Gateway.

**Auth:** Firebase ID tokens are validated inside the Lambda (no Cognito).

## Prerequisites

1. **Go 1.24+** on PATH  
2. **AWS CLI** configured (`aws configure`) with permissions for VPC, Lambda, API Gateway, RDS, S3, IAM, Secrets Manager  
3. **Terraform >= 1.5** on PATH  

## One-shot deploy (Windows)

From `integrator-service`:

```powershell
.\scripts\deploy-dev.ps1 -DbPassword "ReplaceWithStrongPassword123!"
```

Plan only:

```powershell
.\scripts\deploy-dev.ps1 -DbPassword "ReplaceWithStrongPassword123!" -PlanOnly
```

## Manual steps

### 1. Package Lambda

```powershell
cd services\api
.\scripts\package-lambda.ps1
```

Produces `services/api/bin/bootstrap.zip` (linux/arm64 `bootstrap` binary).

### 2. Apply Terraform

```powershell
cd infra\environments\dev
terraform init
terraform apply `
  -var="db_password=ReplaceWithStrongPassword123!" `
  -var="lambda_zip_path=$PWD\..\..\..\services\api\bin\bootstrap.zip"
```

### 3. Apply migrations

Get `DATABASE_URL` from Secrets Manager (`gearhound-dev/database-url`) or terraform (sensitive). Run from a machine that can reach Aurora (bastion / VPN / temporary public access — private subnet by default).

```bash
migrate -path ../../migrations -database "$DATABASE_URL" up
```

Or use any SQL client to apply `001` → `008` in order.

### 4. Smoke test

```powershell
curl https://<api_endpoint>/health
```

### 5. Flutter

```powershell
flutter run --dart-define=API_BASE_URL=https://xxxx.execute-api.ap-southeast-1.amazonaws.com
```

## Cost note

Dev stack includes **NAT Gateway** + **Aurora Serverless v2**. Expect ongoing AWS charges while deployed. Destroy when finished:

```powershell
cd infra\environments\dev
terraform destroy -var="db_password=..." -var="lambda_zip_path=..."
```

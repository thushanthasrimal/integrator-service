# GearHound API

Go [Fiber](https://gofiber.io) backend for the GearHound vehicle marketplace and verification platform.

## Requirements

- Go 1.24+
- PostgreSQL 15+ (optional for local dev without DB)
- Amazon Cognito User Pool (or `AUTH_DISABLED=true` for local testing)

## Quick start

```bash
cd services/api
cp .env.example .env
# Set AUTH_DISABLED=true for local dev without Cognito
make tidy
make run
```

Health check: `GET http://localhost:8080/health`

## API (Phase 0)

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | No | Health + DB status |
| GET | `/v1/users/me` | Yes | Current user (auto-provision on first call) |
| POST | `/v1/auth/sync-profile` | Yes | Upsert name/avatar after login |
| GET | `/v1/users/:id` | Yes | User by ID |
| POST | `/v1/payments/webhook/payhere` | No | PayHere notify (stub) |
| POST | `/v1/payments/create-verification` | Yes | Stub (Phase 3) |
| POST | `/v1/payments/create-listing` | Yes | Stub (Phase 2) |

## Project layout

```text
cmd/api/          HTTP server entrypoint
cmd/lambda/       AWS Lambda entrypoint (API Gateway proxy)
internal/
  app/            Fiber wiring
  config/         Environment configuration
  domain/         Entities
  handler/        HTTP handlers
  middleware/     Auth, logging, request ID
  payment/        PayHere client (Phase 2–3)
  repository/     PostgreSQL repositories
  service/        Business logic
  webhook/        PayHere webhook handler
pkg/              Shared response/errors
```

## Migrations

SQL files live in `../../migrations/`. Apply with your preferred tool (e.g. [golang-migrate](https://github.com/golang-migrate/migrate)):

```bash
migrate -path ../../migrations -database "$DATABASE_URL" up
```

## Cognito JWT

Set `COGNITO_REGION`, `COGNITO_USER_POOL_ID`, and optionally `COGNITO_APP_CLIENT_ID`.  
Send `Authorization: Bearer <access_token>` on protected routes.

## Local dev without Cognito

```env
AUTH_DISABLED=true
```

Uses a fixed dev user identity for all protected endpoints.

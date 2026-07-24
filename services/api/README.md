# GearHound API

Go [Fiber](https://gofiber.io) backend for the GearHound vehicle marketplace and verification platform.

## Requirements

- Go 1.24+
- PostgreSQL 15+ (optional for local dev without DB)
- Firebase project ID for ID token validation (or `AUTH_DISABLED=true` for local testing)

## Quick start

```bash
cd services/api
cp .env.example .env
# Set AUTH_DISABLED=true for local dev without Firebase tokens
make tidy
make run
```

Health check: `GET http://localhost:8080/health`

## Phase 1 APIs

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/health` | No | Health + DB status |
| POST | `/v1/auth/sync-profile` | Yes | Upsert user from Firebase claims |
| GET | `/v1/users/me` | Yes | Current user (auto-provision on first call) |
| PUT | `/v1/users/me` | Yes | Update profile |
| GET | `/v1/users/:id` | Yes | User by ID |
| POST | `/v1/vehicles` | Yes | Create vehicle |
| GET | `/v1/users/me/vehicles` | Yes | List my vehicles |
| GET | `/v1/vehicles/:id` | Yes | Get vehicle |
| PUT | `/v1/vehicles/:id` | Yes | Update vehicle (owner) |
| DELETE | `/v1/vehicles/:id` | Yes | Delete vehicle (owner) |
| POST/PUT/DELETE | `/v1/vehicles/:id/modifications...` | Yes | Modifications CRUD |

Send `Authorization: Bearer <Firebase ID token>` on protected routes.

## Firebase JWT

Set `FIREBASE_PROJECT_ID` (default `gearhound-a73a1`). Tokens are verified against Google’s securetoken JWKS.

## Local dev without Firebase

```env
AUTH_DISABLED=true
```

Uses a fixed `dev-local-user` identity for all protected endpoints.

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

# GearHound integrator-service

Go Fiber API for GearHound (Phases 0–5 backend). See [cursor_implementation_plan.md](../cursor_implementation_plan.md) for the full product plan.

## Structure

```text
integrator-service/
├── services/api/          Go API (Fiber + Lambda entrypoints)
└── migrations/            PostgreSQL migrations (001–007)
```

## Quick start

```bash
cd services/api
cp .env.example .env
go mod tidy
make run
```

Requires **Go 1.24+**. Apply migrations to PostgreSQL before using protected routes with persistence.

### Migrations

Run SQL files in order (`001` → `007`) with [golang-migrate](https://github.com/golang-migrate/migrate), [goose](https://github.com/pressly/goose), or your SQL client.

### Local auth

Set `AUTH_DISABLED=true` in `.env` to skip Firebase JWT validation (development only).

## API surface (`/v1`)

| Area | Endpoints |
|------|-----------|
| Health | `GET /health` |
| Users | `GET/PUT /users/me`, `POST /auth/sync-profile`, `GET /users/{id}`, follow |
| Vehicles | CRUD, media/documents presign+confirm, modifications, verification info |
| Marketplace | listings CRUD, publish, search, save, bids |
| Verification | nearby centers, requests, document uploads |
| Payments | `create-verification`, `create-listing`, public `webhook/payhere` |
| Social | comments, likes, groups, notifications, device tokens |
| Admin | approve/reject verification, certify inspection centers |

Payment confirmation is **webhook-only** (PayHere `md5sig`); listing/verification badges activate after successful webhook processing.

## Configuration

See `services/api/.env.example` for Firebase, PayHere, S3, and fee settings (`VERIFICATION_FEE_LKR`, `LISTING_FEE_LKR`).

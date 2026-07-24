#!/usr/bin/env python3
"""Generate Postman-compatible GearHound collection (no '/' in request names)."""

from __future__ import annotations

import json
from pathlib import Path
from urllib.parse import parse_qsl, urlparse
from uuid import uuid4

BASE = "https://0i1fl491og.execute-api.ap-southeast-1.amazonaws.com"
PLACEHOLDER = "00000000-0000-0000-0000-000000000001"

SAVE_ID = [
    "if (pm.response.code === 200) {",
    "  const j = pm.response.json();",
    "  if (j.idToken) pm.collectionVariables.set('firebaseIdToken', j.idToken);",
    "  if (j.refreshToken) pm.collectionVariables.set('firebaseRefreshToken', j.refreshToken);",
    "  if (j.localId) pm.collectionVariables.set('firebaseUid', j.localId);",
    "}",
]

SAVE_REFRESH = [
    "if (pm.response.code === 200) {",
    "  const j = pm.response.json();",
    "  if (j.id_token) pm.collectionVariables.set('firebaseIdToken', j.id_token);",
    "  if (j.refresh_token) pm.collectionVariables.set('firebaseRefreshToken', j.refresh_token);",
    "}",
]


def uid() -> str:
    return str(uuid4())


def parse_url(raw: str) -> dict:
    """Build a Postman URL object from a raw URL string."""
    # Keep variables like {{baseUrl}} or {{vehicleId}} intact
    if raw.startswith("{{baseUrl}}"):
        rest = raw[len("{{baseUrl}}") :]
        path_and_query = rest
        protocol = None
        host = ["{{baseUrl}}"]
        # Postman prefers variable as host when baseUrl has no scheme in host field;
        # use raw-only style with host split from literal base for reliability.
        literal = BASE + rest
        return parse_url(literal)

    parsed = urlparse(raw)
    path_parts = [p for p in parsed.path.split("/") if p]
    query = [{"key": k, "value": v} for k, v in parse_qsl(parsed.query, keep_blank_values=True)]
    host_parts = parsed.hostname.split(".") if parsed.hostname else []
    out: dict = {
        "raw": raw,
        "protocol": parsed.scheme or "https",
        "host": host_parts,
        "path": path_parts,
    }
    if query:
        out["query"] = query
    return out


def req(
    name: str,
    method: str,
    raw_url: str,
    *,
    body: dict | None = None,
    form: list[tuple[str, str]] | None = None,
    no_auth: bool = False,
    tests: list[str] | None = None,
    description: str = "",
) -> dict:
    # Never put '/' in name — Postman treats it as folder path on import
    safe_name = name.replace("/", " - ")
    request: dict = {
        "method": method.upper(),
        "header": [],
        "url": parse_url(raw_url),
        "description": description,
    }
    if no_auth:
        request["auth"] = {"type": "noauth"}

    if form is not None:
        request["header"] = [
            {"key": "Content-Type", "value": "application/x-www-form-urlencoded"}
        ]
        request["body"] = {
            "mode": "urlencoded",
            "urlencoded": [
                {"key": k, "value": v, "type": "text"} for k, v in form
            ],
        }
    elif body is not None:
        request["header"] = [{"key": "Content-Type", "value": "application/json"}]
        request["body"] = {
            "mode": "raw",
            "raw": json.dumps(body, indent=2),
            "options": {"raw": {"language": "json"}},
        }

    item: dict = {"name": safe_name, "request": request, "response": []}
    if tests:
        item["event"] = [
            {
                "listen": "test",
                "script": {"exec": tests, "type": "text/javascript"},
            }
        ]
    return item


def folder(name: str, items: list[dict]) -> dict:
    return {"name": name.replace("/", " - "), "item": items}


def main() -> None:
    b = BASE
    fk = "{{firebaseApiKey}}"

    collection = {
        "info": {
            "_postman_id": uid(),
            "name": "GearHound API dev",
            "description": (
                "GearHound backend + Firebase token helpers.\n\n"
                "1) Set collection vars firebaseEmail and firebasePassword\n"
                "2) Run folder Firebase Auth → Sign in with email and password\n"
                "3) Call v1 APIs (Bearer token uses firebaseIdToken)"
            ),
            "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
        },
        "auth": {
            "type": "bearer",
            "bearer": [
                {"key": "token", "value": "{{firebaseIdToken}}", "type": "string"}
            ],
        },
        "variable": [
            {"key": "baseUrl", "value": BASE},
            {
                "key": "firebaseApiKey",
                "value": "AIzaSyA37pnBWOGDrK5gztImclwMwoS0x92FjP0",
            },
            {"key": "firebaseEmail", "value": "you@example.com"},
            {"key": "firebasePassword", "value": "YourPassword123!"},
            {"key": "firebaseIdToken", "value": ""},
            {"key": "firebaseRefreshToken", "value": ""},
            {"key": "firebaseUid", "value": ""},
            {"key": "userId", "value": PLACEHOLDER},
            {"key": "vehicleId", "value": PLACEHOLDER},
            {"key": "listingId", "value": PLACEHOLDER},
            {"key": "centerId", "value": PLACEHOLDER},
            {"key": "verificationRequestId", "value": PLACEHOLDER},
            {"key": "commentId", "value": PLACEHOLDER},
            {"key": "modId", "value": PLACEHOLDER},
            {"key": "groupId", "value": PLACEHOLDER},
            {"key": "notificationId", "value": PLACEHOLDER},
        ],
        "item": [
            folder(
                "01 Firebase Auth",
                [
                    req(
                        "Sign up with email and password",
                        "POST",
                        f"https://identitytoolkit.googleapis.com/v1/accounts:signUp?key={fk}",
                        body={
                            "email": "{{firebaseEmail}}",
                            "password": "{{firebasePassword}}",
                            "returnSecureToken": True,
                        },
                        no_auth=True,
                        tests=SAVE_ID,
                    ),
                    req(
                        "Sign in with email and password",
                        "POST",
                        f"https://identitytoolkit.googleapis.com/v1/accounts:signInWithPassword?key={fk}",
                        body={
                            "email": "{{firebaseEmail}}",
                            "password": "{{firebasePassword}}",
                            "returnSecureToken": True,
                        },
                        no_auth=True,
                        tests=SAVE_ID,
                        description="Saves firebaseIdToken automatically.",
                    ),
                    req(
                        "Refresh ID token",
                        "POST",
                        f"https://securetoken.googleapis.com/v1/token?key={fk}",
                        form=[
                            ("grant_type", "refresh_token"),
                            ("refresh_token", "{{firebaseRefreshToken}}"),
                        ],
                        no_auth=True,
                        tests=SAVE_REFRESH,
                    ),
                    req(
                        "Lookup account",
                        "POST",
                        f"https://identitytoolkit.googleapis.com/v1/accounts:lookup?key={fk}",
                        body={"idToken": "{{firebaseIdToken}}"},
                        no_auth=True,
                    ),
                    req(
                        "Send password reset email",
                        "POST",
                        f"https://identitytoolkit.googleapis.com/v1/accounts:sendOobCode?key={fk}",
                        body={
                            "requestType": "PASSWORD_RESET",
                            "email": "{{firebaseEmail}}",
                        },
                        no_auth=True,
                    ),
                    req(
                        "Send email verification",
                        "POST",
                        f"https://identitytoolkit.googleapis.com/v1/accounts:sendOobCode?key={fk}",
                        body={
                            "requestType": "VERIFY_EMAIL",
                            "idToken": "{{firebaseIdToken}}",
                        },
                        no_auth=True,
                    ),
                ],
            ),
            folder(
                "02 Health",
                [req("Health check", "GET", f"{b}/health", no_auth=True)],
            ),
            folder(
                "03 Auth and Users",
                [
                    req(
                        "Sync profile",
                        "POST",
                        f"{b}/v1/auth/sync-profile",
                        body={"name": "Thush"},
                    ),
                    req("Get me", "GET", f"{b}/v1/users/me"),
                    req(
                        "Update me",
                        "PUT",
                        f"{b}/v1/users/me",
                        body={
                            "name": "Thush Updated",
                            "phone": "+94771234567",
                        },
                    ),
                    req("Get user by id", "GET", f"{b}/v1/users/{{{{userId}}}}"),
                    req(
                        "Follow user",
                        "POST",
                        f"{b}/v1/users/{{{{userId}}}}/follow",
                        body={},
                    ),
                    req(
                        "Unfollow user",
                        "DELETE",
                        f"{b}/v1/users/{{{{userId}}}}/follow",
                    ),
                ],
            ),
            folder(
                "04 Vehicles",
                [
                    req(
                        "Create vehicle",
                        "POST",
                        f"{b}/v1/vehicles",
                        body={
                            "brand": "Honda",
                            "model": "Civic",
                            "year": 2018,
                            "chassis_no": "CHS-001",
                            "engine_no": "ENG-001",
                            "mileage": 45000,
                            "description": "Well maintained",
                        },
                    ),
                    req("List my vehicles", "GET", f"{b}/v1/users/me/vehicles"),
                    req("Get vehicle", "GET", f"{b}/v1/vehicles/{{{{vehicleId}}}}"),
                    req(
                        "Update vehicle",
                        "PUT",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}",
                        body={"mileage": 46000, "description": "Updated"},
                    ),
                    req(
                        "Delete vehicle",
                        "DELETE",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}",
                    ),
                    req(
                        "Get vehicle verification",
                        "GET",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/verification",
                    ),
                    req(
                        "Follow vehicle",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/follow",
                        body={},
                    ),
                    req(
                        "Unfollow vehicle",
                        "DELETE",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/follow",
                    ),
                    req(
                        "Presign media",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/media/presign",
                        body={
                            "filename": "photo.jpg",
                            "content_type": "image/jpeg",
                            "media_type": "image",
                        },
                    ),
                    req(
                        "Confirm media",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/media/confirm",
                        body={
                            "s3_key": "media/example.jpg",
                            "media_type": "image",
                            "sort_order": 0,
                        },
                    ),
                    req(
                        "Presign document",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/documents/presign",
                        body={
                            "filename": "rc.pdf",
                            "content_type": "application/pdf",
                            "doc_type": "registration",
                        },
                    ),
                    req(
                        "Confirm document",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/documents/confirm",
                        body={
                            "s3_key": "docs/rc.pdf",
                            "doc_type": "registration",
                        },
                    ),
                    req(
                        "Create modification",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/modifications",
                        body={
                            "title": "Sports exhaust",
                            "description": "Aftermarket",
                            "installed_at": "2024-01-15",
                        },
                    ),
                    req(
                        "Update modification",
                        "PUT",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/modifications/{{{{modId}}}}",
                        body={"title": "Sports exhaust updated"},
                    ),
                    req(
                        "Delete modification",
                        "DELETE",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/modifications/{{{{modId}}}}",
                    ),
                ],
            ),
            folder(
                "05 Marketplace",
                [
                    req(
                        "Create listing",
                        "POST",
                        f"{b}/v1/marketplace/listings",
                        body={
                            "vehicle_id": "{{vehicleId}}",
                            "price": "2500000",
                            "currency": "LKR",
                            "auction_enabled": False,
                        },
                    ),
                    req(
                        "Update listing",
                        "PUT",
                        f"{b}/v1/marketplace/listings/{{{{listingId}}}}",
                        body={"price": "2400000", "currency": "LKR"},
                    ),
                    req(
                        "Publish listing",
                        "POST",
                        f"{b}/v1/marketplace/listings/{{{{listingId}}}}/publish",
                        body={},
                    ),
                    req(
                        "Get listing",
                        "GET",
                        f"{b}/v1/marketplace/listings/{{{{listingId}}}}",
                    ),
                    req(
                        "Search listings",
                        "GET",
                        f"{b}/v1/marketplace/listings?limit=20",
                    ),
                    req(
                        "Save listing",
                        "POST",
                        f"{b}/v1/marketplace/listings/{{{{listingId}}}}/save",
                        body={},
                    ),
                    req(
                        "Place bid",
                        "POST",
                        f"{b}/v1/marketplace/listings/{{{{listingId}}}}/bids",
                        body={"amount": "100000"},
                    ),
                    req(
                        "List bids",
                        "GET",
                        f"{b}/v1/marketplace/listings/{{{{listingId}}}}/bids",
                    ),
                ],
            ),
            folder(
                "06 Payments",
                [
                    req(
                        "Create verification payment",
                        "POST",
                        f"{b}/v1/payments/create-verification",
                        body={
                            "verification_request_id": "{{verificationRequestId}}"
                        },
                    ),
                    req(
                        "Create listing payment",
                        "POST",
                        f"{b}/v1/payments/create-listing",
                        body={"listing_id": "{{listingId}}"},
                    ),
                    req(
                        "PayHere webhook public",
                        "POST",
                        f"{b}/v1/payments/webhook/payhere",
                        body={
                            "merchant_id": "example",
                            "order_id": "order-1",
                            "payment_id": "pay-1",
                            "status_code": "2",
                            "md5sig": "dummy",
                        },
                        no_auth=True,
                    ),
                ],
            ),
            folder(
                "07 Inspection and Verification",
                [
                    req(
                        "Nearby inspection centers",
                        "GET",
                        f"{b}/v1/inspection-centers/nearby?lat=6.9271&lng=79.8612&radius=25&limit=20",
                    ),
                    req(
                        "Get inspection center",
                        "GET",
                        f"{b}/v1/inspection-centers/{{{{centerId}}}}",
                    ),
                    req(
                        "Create verification request",
                        "POST",
                        f"{b}/v1/verification-requests",
                        body={
                            "vehicle_id": "{{vehicleId}}",
                            "inspection_center_id": "{{centerId}}",
                            "inspection_date": "2026-08-01",
                        },
                    ),
                    req(
                        "List verification requests",
                        "GET",
                        f"{b}/v1/verification-requests",
                    ),
                    req(
                        "Get verification request",
                        "GET",
                        f"{b}/v1/verification-requests/{{{{verificationRequestId}}}}",
                    ),
                    req(
                        "Presign verification document",
                        "POST",
                        f"{b}/v1/verification-requests/{{{{verificationRequestId}}}}/documents/presign",
                        body={
                            "filename": "report.pdf",
                            "content_type": "application/pdf",
                            "doc_type": "report",
                        },
                    ),
                    req(
                        "Confirm verification document",
                        "POST",
                        f"{b}/v1/verification-requests/{{{{verificationRequestId}}}}/documents/confirm",
                        body={
                            "s3_key": "verification/report.pdf",
                            "doc_type": "report",
                        },
                    ),
                ],
            ),
            folder(
                "08 Social",
                [
                    req(
                        "Create comment",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/comments",
                        body={"body": "Nice ride!"},
                    ),
                    req(
                        "List comments",
                        "GET",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/comments?limit=20",
                    ),
                    req(
                        "Delete comment",
                        "DELETE",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/comments/{{{{commentId}}}}",
                    ),
                    req(
                        "Like vehicle",
                        "POST",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/likes",
                        body={},
                    ),
                    req(
                        "Unlike vehicle",
                        "DELETE",
                        f"{b}/v1/vehicles/{{{{vehicleId}}}}/likes",
                    ),
                    req(
                        "Create group",
                        "POST",
                        f"{b}/v1/groups",
                        body={"name": "Civic Club", "description": "Owners"},
                    ),
                    req("Get group", "GET", f"{b}/v1/groups/{{{{groupId}}}}"),
                    req(
                        "Update group",
                        "PUT",
                        f"{b}/v1/groups/{{{{groupId}}}}",
                        body={"name": "Civic Club LK"},
                    ),
                    req(
                        "Delete group",
                        "DELETE",
                        f"{b}/v1/groups/{{{{groupId}}}}",
                    ),
                    req(
                        "Join group",
                        "POST",
                        f"{b}/v1/groups/{{{{groupId}}}}/join",
                        body={},
                    ),
                    req(
                        "List notifications",
                        "GET",
                        f"{b}/v1/notifications?limit=20",
                    ),
                    req(
                        "Mark notification read",
                        "PUT",
                        f"{b}/v1/notifications/{{{{notificationId}}}}/read",
                        body={},
                    ),
                    req(
                        "Register device",
                        "POST",
                        f"{b}/v1/devices/register",
                        body={
                            "fcm_token": "sample-fcm-token",
                            "platform": "android",
                        },
                    ),
                ],
            ),
            folder(
                "09 Admin",
                [
                    req(
                        "Approve verification",
                        "POST",
                        f"{b}/v1/admin/verification-requests/{{{{verificationRequestId}}}}/approve",
                        body={},
                    ),
                    req(
                        "Reject verification",
                        "POST",
                        f"{b}/v1/admin/verification-requests/{{{{verificationRequestId}}}}/reject",
                        body={"admin_notes": "Documents incomplete"},
                    ),
                    req(
                        "Create inspection center",
                        "POST",
                        f"{b}/v1/admin/inspection-centers",
                        body={
                            "name": "New Partner Garage",
                            "location": "Kandy, Sri Lanka",
                            "latitude": 7.2906,
                            "longitude": 80.6337,
                            "rating": 4.5,
                            "verified_partner": True,
                        },
                    ),
                ],
            ),
        ],
    }

    out_dir = Path(r"D:\Noventra\GearHound\Workspace\integrator-service\postman")
    out_dir.mkdir(parents=True, exist_ok=True)

    path = out_dir / "GearHound_API.postman_collection.json"
    path.write_text(json.dumps(collection, indent=2), encoding="utf-8")

    # Copy to Desktop for easy import
    desktop = Path.home() / "Desktop" / "GearHound_API.postman_collection.json"
    try:
        desktop.write_text(path.read_text(encoding="utf-8"), encoding="utf-8")
        desktop_msg = str(desktop)
    except OSError:
        desktop_msg = "(Desktop copy skipped)"

    # OpenAPI 3 as alternate import path
    paths: dict = {}
    for f in collection["item"]:
        for it in f["item"]:
            raw = it["request"]["url"]["raw"]
            method = it["request"]["method"].lower()
            # strip query for path key
            path_key = raw.split("?")[0]
            if path_key.startswith(BASE):
                path_key = path_key[len(BASE) :] or "/"
            elif "identitytoolkit" in path_key or "securetoken" in path_key:
                continue
            paths.setdefault(path_key, {})[method] = {
                "summary": it["name"],
                "tags": [f["name"]],
                "security": [] if it["request"].get("auth", {}).get("type") == "noauth" else [{"bearerAuth": []}],
                "responses": {"200": {"description": "OK"}},
            }
            if "body" in it["request"] and it["request"]["body"].get("mode") == "raw":
                try:
                    example = json.loads(it["request"]["body"]["raw"])
                except json.JSONDecodeError:
                    example = {}
                paths[path_key][method]["requestBody"] = {
                    "required": True,
                    "content": {
                        "application/json": {
                            "schema": {"type": "object"},
                            "example": example,
                        }
                    },
                }

    openapi = {
        "openapi": "3.0.3",
        "info": {
            "title": "GearHound API",
            "version": "1.0.0",
            "description": "Import this OpenAPI file into Postman if the collection import stays empty.",
        },
        "servers": [{"url": BASE}],
        "components": {
            "securitySchemes": {
                "bearerAuth": {
                    "type": "http",
                    "scheme": "bearer",
                    "bearerFormat": "JWT",
                }
            }
        },
        "security": [{"bearerAuth": []}],
        "paths": paths,
    }
    oas_path = out_dir / "GearHound_API.openapi.json"
    oas_path.write_text(json.dumps(openapi, indent=2), encoding="utf-8")

    n = sum(len(f["item"]) for f in collection["item"])
    print(f"collection: {path}")
    print(f"desktop: {desktop_msg}")
    print(f"openapi: {oas_path}")
    print(f"folders={len(collection['item'])} requests={n}")
    # sanity: no slash in names
    bad = []
    for f in collection["item"]:
        if "/" in f["name"]:
            bad.append(f["name"])
        for it in f["item"]:
            if "/" in it["name"]:
                bad.append(it["name"])
    print("names_with_slash:", bad or "none")


if __name__ == "__main__":
    main()

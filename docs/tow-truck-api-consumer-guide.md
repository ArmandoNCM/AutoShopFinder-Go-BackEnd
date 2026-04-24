# Tow truck, user, and vehicle HTTP API — consumer guide

This document extends the product and data model described in [`tow-truck-vehicle-product-spec.md`](tow-truck-vehicle-product-spec.md) with **practical HTTP usage** for the Go backend: sign-in, profile, phone verification, vehicles (garage), and consumer tow requests. It also summarizes Hook driver endpoints.

**Related artifacts**

| Document / file | Purpose |
|-----------------|---------|
| [`tow-truck-vehicle-product-spec.md`](tow-truck-vehicle-product-spec.md) | Product flows, merge-by-email rules, schema concepts |
| [`database-definition.sql`](database-definition.sql) | MySQL DDL |
| [`seed-mock-data.sql`](seed-mock-data.sql) | Dev seed data |

---

## Base URL and content type

- Default server port is **`3000`** unless `PORT` is set (see [`internal/config/config.go`](../internal/config/config.go)).
- Base URL example: `http://localhost:3000`
- Request bodies use **`Content-Type: application/json`** unless noted.
- Successful JSON responses use `application/json`. Errors are JSON objects shaped as `{ "error": "..." }` unless otherwise noted.

---

## Server configuration (operators)

These environment variables affect authentication and optional features:

| Variable | Required for | Description |
|----------|----------------|-------------|
| `JWT_SECRET` | User JWT routes | Secret used to sign and verify **app** access tokens after IdP sign-in. |
| `JWT_EXPIRATION_SECONDS` | Optional | Token lifetime in seconds (default: 24 hours). |
| `GOOGLE_OAUTH_CLIENT_IDS` | Google sign-in | Comma-separated **OAuth 2.0 client IDs** whose ID token `aud` the server accepts (often the Web client ID from Google Cloud / Firebase-linked project). |
| `APPLE_CLIENT_ID` | Apple sign-in | Services ID or bundle ID used as identity token `aud` (when iOS is wired up). |
| `HOOK_DRIVER_BEARERS` | Hook HTTP API | Comma-separated pairs `rawToken:driverId` (e.g. `devsecret:1`). If **empty**, **`/hook/tow-requests` routes are not registered**. |
| `LOG_PHONE_OTP` | Dev only | Set to `true` to log generated phone OTP codes at INFO (no SMS in v1). |

MySQL variables (`MYSQL_HOST`, `MYSQL_PORT`, `MYSQL_USER`, `MYSQL_PASSWORD`, `MYSQL_DATABASE`) are unchanged from the rest of the app.

---

## 1. Sign-in (user registry / session)

**`POST /auth/sign-in`**

No `Authorization` header. Exchanges a **Google** or **Apple** identity token for an **application JWT** and the current user profile.

**Request body**

```json
{
  "provider": "google",
  "id_token": "<ID token string from the client SDK>"
}
```

- `provider`: `"google"` or `"apple"`.
- `id_token`: For Android + Firebase/Google, this must be a **Google-issued ID token** whose `aud` matches one of `GOOGLE_OAUTH_CLIENT_IDS` (not a Firebase Auth JWT unless you add separate verification).

**Successful response (`200`)**

Matches `SignInResponse` in code (`access_token`, `token_type`, `expires_in`, `expires_at`, `user`). Store `access_token` and send it on subsequent calls:

```http
Authorization: Bearer <access_token>
```

**User object (`user`)** includes: `id`, `display_name`, `email`, `phone_e164`, `phone_verified_at`, `has_google`, `has_apple`, `created_at`, `updated_at`.

**Typical errors**

- `400` — invalid JSON or invalid `provider` / missing `id_token`.
- `401` — IdP token invalid or cannot be verified.
- `409` — rare race on unique constraints (e.g. OAuth `sub` / email).

**Product alignment:** Sign-in resolution (by `google_sub` / `apple_sub`, then normalized verified email, then insert) and email normalization follow [`tow-truck-vehicle-product-spec.md`](tow-truck-vehicle-product-spec.md).

---

## 2. Authenticated user routes (`Authorization: Bearer …`)

All routes below require the **same** JWT from sign-in unless marked public.

### 2.1 Profile

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/users/me` | Current user profile. |
| `PATCH` | `/users/me` | Partial update. Body fields optional: `display_name`, `phone_e164` (must satisfy E.164 validation used by the API). |

**`PATCH /users/me` example**

```json
{
  "display_name": "Jane D.",
  "phone_e164": "+15551234567"
}
```

Phone values must match the server rule: **E.164** — string must match `^\+[1-9]\d{6,14}$` (leading `+`, country code, 7–15 digits total after `+`). See [`internal/phone/e164.go`](../internal/phone/e164.go).

---

### 2.2 Phone verification (OTP)

There is **no SMS** in v1: the server creates a challenge with a **bcrypt-hashed** OTP. For local development, set `LOG_PHONE_OTP=true` to print the code in server logs.

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/users/me/phone/challenges` | Start verification for a number. |
| `POST` | `/users/me/phone/challenges/verify` | Submit OTP; on success sets `phone_verified_at` and aligns `phone_e164`. |

**Start challenge — `POST /users/me/phone/challenges`**

```json
{
  "phone_e164": "+15551234567"
}
```

**Response (`201`)**

```json
{
  "challenge_id": 123,
  "expires_at": "2026-04-24T12:00:00Z"
}
```

Challenge lifetime is **10 minutes** (implementation detail).

**Verify — `POST /users/me/phone/challenges/verify`**

```json
{
  "challenge_id": 123,
  "code": "123456"
}
```

**Response (`200`)**

```json
{ "status": "ok" }
```

**Tow requests:** Creating a tow request requires this verified phone to match the number sent on the request (see §4).

---

### 2.3 Brands (vehicle picker)

| Method | Path | Auth |
|--------|------|------|
| `GET` | `/brands` | **None** (public list). |

Returns `{ "id", "name" }[]` ordered by name. `id` values are the same as `brand.id` in the database and must be used as `brand_id` when creating a vehicle.

---

### 2.4 Vehicles (garage)

All under **`/users/me/vehicles`** with Bearer token.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/users/me/vehicles` | List non-deleted vehicles for the user. |
| `POST` | `/users/me/vehicles` | Register a vehicle. |
| `GET` | `/users/me/vehicles/{id}` | Get one vehicle (must be owned and not soft-deleted). |
| `PATCH` | `/users/me/vehicles/{id}` | Partial update. |
| `DELETE` | `/users/me/vehicles/{id}` | Soft delete (`deleted_at` set). |

**`POST /users/me/vehicles` body**

```json
{
  "brand_id": "TOYOTA",
  "model_name": "Camry",
  "model_year": 2020,
  "vehicle_type": "SEDAN",
  "license_plate": "ABC123",
  "vin": "optional",
  "engine_serial": "optional"
}
```

**`vehicle_type`** must be one of:

`SEDAN`, `HATCHBACK`, `SUV`, `PICK_UP_TRUCK`, `CARGO_TRUCK`, `SEMI_TRUCK`

**`model_year`** must be between **1900** and **2100** (aligned with DDL checks).

**Responses**

- `GET` list / `GET` one / `PATCH`: **`200`** with a `Vehicle` JSON object (list is an array). Responses include `brand_name` where the implementation joins `brand`.
- `POST`: **`201`** with the created vehicle.
- `DELETE`: **`204`** No Content on success.

**Typical errors:** `400` validation, `404` unknown `brand_id` or vehicle not found / not owned.

---

## 3. Consumer tow truck request

**`POST /tow-truck-requests`**

Requires **`Authorization: Bearer <access_token>`**.

**Request body**

```json
{
  "vehicle_id": 1,
  "pickup_latitude": 40.7128,
  "pickup_longitude": -74.0060,
  "request_phone_e164": "+15551234567"
}
```

**Rules (enforced by the API)**

1. **`vehicle_id`** must belong to the authenticated user and must **not** be soft-deleted.
2. **`request_phone_e164`** must be **E.164**-normalizable the same way as profile phone.
3. **`request_phone_e164`** must **equal** the user’s stored `phone_e164`, and **`phone_verified_at` must be set** (user completed OTP verify). Otherwise the API rejects the request (product: verified contact before a driver accepts).

**Successful response (`201`)**

Returns a **`TowTruckRequest`** JSON object including snapshot fields (`snapshot_*`), `pickup_latitude`, `pickup_longitude`, `request_phone_e164`, `status` (initially `OPEN`), ids, and timestamps. Snapshots match the product spec: values are copied at creation time so later edits to the vehicle or brand name do not change the job row.

**Typical errors:** `400` validation / phone not verified / phone mismatch, `404` vehicle not found.

---

## 4. Hook driver API (optional)

Registered only when **`HOOK_DRIVER_BEARERS`** is non-empty.

Use a **static raw token** (not the user JWT):

```http
Authorization: Bearer <raw token from HOOK_DRIVER_BEARERS>
```

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/hook/tow-requests?status=OPEN` | List requests; default `status` is `OPEN` if omitted. |
| `GET` | `/hook/tow-requests/{id}` | Job detail. |
| `POST` | `/hook/tow-requests/{id}/accept` | Atomically accept if still `OPEN`; sets `ACCEPTED`, `accepted_at`, `accepted_by_driver_id`. |

**`POST /accept` conflicts:** If the job is no longer `OPEN`, the API responds with **`409 Conflict`**.

Driver identity is interim (static bearer → `tow_truck_driver.id`); full driver OAuth can be added later per product spec.

---

## 5. Suggested client flow (AutoShopFinder)

1. **`POST /auth/sign-in`** with Google (`provider`, `id_token`) → store `access_token`.
2. **`GET /users/me`** → show profile; optionally **`PATCH /users/me`** to set display name / phone.
3. **`POST /users/me/phone/challenges`** then **`POST /users/me/phone/challenges/verify`** (read OTP from logs in dev, or SMS in a future version).
4. **`GET /brands`** → populate manufacturer picker.
5. **`POST /users/me/vehicles`** (and list/get/patch/delete as needed).
6. **`POST /tow-truck-requests`** with chosen `vehicle_id`, GPS pickup, and **the same verified** `request_phone_e164`.

---

## 6. Inspection, insurance, and further Hook lifecycle

- **Inspection / insurance** tables and annex rules are described in the [product spec](tow-truck-vehicle-product-spec.md); **there are no HTTP endpoints for them in this backend yet**.
- **`COMPLETED` / `CANCELLED`** tow statuses exist in DDL; **consumer/Hook APIs to transition beyond accept** may be added later.

For schema details and invariants (e.g. `ACCEPTED` requires `accepted_at` and `accepted_by_driver_id`), keep using [`tow-truck-vehicle-product-spec.md`](tow-truck-vehicle-product-spec.md) as the source of truth.

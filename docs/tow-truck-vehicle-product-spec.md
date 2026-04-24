# AutoShopFinder and Hook — product and data model

This document captures the consumer and driver flows, vehicle and tow-truck requirements, and how they map to the MySQL schema in [`database-definition.sql`](database-definition.sql). During active development the database may be dropped and recreated from that DDL plus [`seed-mock-data.sql`](seed-mock-data.sql); no separate migration track is required yet.

## Products

- **AutoShopFinder** — Client app for end users: sign-in, garage (vehicles), inspection and insurance records, and **tow truck requests**.
- **Hook** — Driver app: list **open** tow jobs, open a job for details, **accept** it, then open an external **navigation** app to the pickup coordinates.

## Authentication (AutoShopFinder)

- **Android:** Google Sign-In.
- **iOS:** Apple Sign-In (Sign in with Apple).

### Account linking (same person, two platforms)

A user may sign in on Android with Google and on iOS with Apple. When both identity providers expose the **same email** (after normalization), the backend should resolve to a **single** `app_user` row and attach both `google_sub` and `apple_sub` to that row (merge-by-email).

**Email column (`app_user`.`email`):** The application must **always** persist a **normalized** value (for example: trim whitespace, apply a consistent case rule such as lowercasing the full string for matching — document any additional RFC-aware rules in your API layer). The column is **`UNIQUE`** so two accounts cannot claim the same normalized email. **`NULL`** is allowed when the IdP does not provide an email (MySQL permits multiple `NULL` values in a unique index).

**Resolution order (recommended for sign-in):**

1. Find user by `google_sub` or `apple_sub`.
2. Else, if a verified email is present, find user by normalized `email`.
3. Else, create a new `app_user` and set the provider `sub` (and `email` when available).

**Apple Hide My Email:** Private relay addresses will **not** match a Google mailbox. Automatic merge-by-email will not apply in that case. The product may later add explicit **link account** flows or matching on **verified phone** (`phone_e164` after SMS verification).

## Phone number

Users can supply a phone number during **onboarding**, from **profile settings**, or when starting a **tow request** without a verified number. Numbers should be stored in **E.164** form (`app_user`.`phone_e164`). **SMS one-time codes** validate ownership; `phone_verified_at` records when verification succeeded.

Challenges are modeled in **`phone_verification_challenge`** (hashed OTP, expiry, consumption). Actual SMS sending and rate limits belong in the application layer, not in DDL.

## Vehicles

Users register **vehicles** tied to `app_user`.

| Concept | Storage |
|--------|---------|
| Brand / manufacturer | **`vehicle`.`brand_id`** → **`brand`.`id`**. Same `brand` rows used for auto-shop “services this make” (`auto_shop_brand`) and for the user’s vehicle manufacturer. |
| Model name | `vehicle`.`model_name` |
| Model year | `vehicle`.`model_year` (with a sensible year range check in DDL) |
| Vehicle type | `vehicle`.`vehicle_type` enum: `SEDAN`, `HATCHBACK`, `SUV`, `PICK_UP_TRUCK`, `CARGO_TRUCK`, `SEMI_TRUCK` |
| License plate | `vehicle`.`license_plate` |
| VIN (optional) | `vehicle`.`vin` |
| Engine serial (optional) | `vehicle`.`engine_serial` |

`vehicle`.`deleted_at` supports soft-removal of a vehicle from the garage without deleting historical rows that still reference the vehicle (tow requests use snapshots; see below).

## Inspection and insurance (per vehicle, history, soft delete)

Inspection and insurance are **separate** tables so you can keep **history**: new rows when coverage or inspection changes. Rows are **not** physically deleted for normal product operations; they are marked with **`deleted_at`** (non-`NULL` means logically deleted / superseded).

### Inspection (`vehicle_inspection`)

- **Issued date**, **expiration date** (expiration must be on or after issued).
- Optional **annex** files: **`vehicle_inspection_annex`** with binary `content`, `mime_type`, optional `original_filename`. Annex rows may also use `deleted_at` for consistency when replacing files.

### Insurance (`vehicle_insurance`)

- **Issued date**, **validity start** (coverage may start after the document issue date), **expiration date**.
- Optional **`policy_id`** (policy identifier from the insurer).
- Optional annexes: **`vehicle_insurance_annex`** (same MIME and blob pattern as inspection).

### Allowed annex MIME types

PDF and raster images as agreed for documentation: **`application/pdf`**, **`image/jpeg`**, **`image/png`**, **`image/bmp`**. (If the product referred to “BPM”, treat it as **BMP**.)

Annexes are stored as **`LONGBLOB`** in v1 DDL for simplicity. For production scale, consider moving bytes to **object storage** and storing only URLs or object keys in the database.

## Tow truck requests

When a registered user requests a tow, the client sends **which vehicle** (by id), **pickup GPS coordinates**, and the **phone number** used for that request (must be verified before a driver accepts — enforced in app/API).

### Snapshot columns on `tow_truck_request`

The request row stores **copies** of vehicle facts at creation time (`snapshot_brand_id`, `snapshot_brand_name`, `snapshot_model_name`, `snapshot_model_year`, `snapshot_vehicle_type`, `snapshot_license_plate`, optional `snapshot_vin`). That way, if the user later edits their `vehicle` or a `brand` name changes, **this job** still shows what was true when they requested help. `user_id` and `vehicle_id` identify **who** and **which garage entry** was chosen.

### Lifecycle

- **`status`:** `OPEN` → driver may **accept** → `ACCEPTED` (requires `accepted_at` and `accepted_by_driver_id`) → `COMPLETED` or `CANCELLED` as the product evolves. MySQL does not allow a `CHECK` that references `accepted_by_driver_id` on the same column that has a foreign key (error 3823), so that invariant is **enforced in the application layer**, not in DDL.
- **`pickup_latitude` / `pickup_longitude`:** Pickup site for navigation.
- **`request_phone_e164`:** Contact number for that request.

## Tow truck drivers (Hook)

**`tow_truck_driver`** holds driver identity for assignment (`accepted_by_driver_id` on `tow_truck_request`). Driver authentication for Hook can be extended later (OAuth fields, etc.).

## File reference

| Artifact | Purpose |
|----------|---------|
| [`database-definition.sql`](database-definition.sql) | Full DDL including auto shops and tow/user/vehicle tables. |
| [`seed-mock-data.sql`](seed-mock-data.sql) | Wipe-safe dev seed: sample users (including Google + Apple linked on one email), vehicles, inspection/insurance with annex bytes, drivers, and open/accepted tow requests. |

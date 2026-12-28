# Kala Hive API Documentation

This directory contains the OpenAPI 3.0 specification and documentation for the Kala Hive Backend API.

## Directory Structure

```text
docs/
├── components/
│   ├── responses.yaml    # Reusable HTTP responses (BadRequest, Unauthorized, etc.)
│   └── security.yaml     # Security schemes (Bearer Token config)
├── models/
│   ├── artwork.yaml      # Artwork, ArtworkImage, CreateArtworkResponse models
│   ├── auth.yaml         # Auth request/response schemas & TokenPair models
│   ├── envelope.yaml     # Standard API response envelope & ErrorResponse
│   ├── file.yaml         # UploadedFile model
│   ├── tag.yaml          # Tag model & TagCreateRequest
│   └── user.yaml         # User model & UserRole enum
├── paths/
│   ├── admin.yaml        # Admin endpoints
│   ├── artist.yaml       # Artist endpoints (artworks, upload, tags)
│   ├── auth.yaml         # Authentication endpoints (login, register, OAuth)
│   ├── buyer.yaml        # Buyer endpoints
│   └── health.yaml       # Health check endpoint
├── openapi.yaml          # Main OpenAPI 3.0 entrypoint file
└── README.md             # Documentation guide
```

---

## How Automatic Bearer Token Authorization Works

The API uses JWT Bearer authentication. 

In Swagger UI (`http://localhost:8080/swagger`), when you click the **Authorize** button:
1. Paste **ONLY your raw JWT access token** (e.g. `eyJhbGciOiJIUzI1...`).
2. Do **NOT** type `Bearer ` manually.
3. Swagger UI automatically prepends `Bearer ` to the `Authorization` request header due to the HTTP Bearer configuration in `docs/components/security.yaml`:

```yaml
securitySchemes:
  BearerAuth:
    type: http
    scheme: bearer
    bearerFormat: JWT
```

---

## How to Add New Routes to Swagger

When adding new API endpoints to the codebase, follow these simple steps to update the Swagger documentation:

### Step 1: Define Request / Response Models (if new)
If your new route introduces new request bodies or response structures:
1. Open or create the appropriate YAML file under `docs/models/` (e.g., `docs/models/order.yaml`).
2. Add your schema definition with property types and realistic `example` values.
3. Register the new schema in `docs/openapi.yaml` under `components.schemas`:
   ```yaml
   Order:
     $ref: './models/order.yaml#/Order'
   ```

### Step 2: Define Path Specification
1. Open or create the corresponding path file under `docs/paths/` (e.g., `docs/paths/buyer.yaml`).
2. Add the endpoint definition including method (`get`, `post`, `put`, `delete`), tags, summary, parameters, request body, and HTTP responses:
   ```yaml
   orders:
     get:
       tags:
         - Buyer
       summary: Get Buyer Orders
       security:
         - BearerAuth: []
       responses:
         '200':
           description: List of buyer orders
   ```

### Step 3: Register Path in `docs/openapi.yaml`
Add the new path mapping under `paths` in `docs/openapi.yaml`:
```yaml
paths:
  /buyer/orders:
    $ref: './paths/buyer.yaml#/orders'
```

### Step 4: Verify in Swagger UI
Run your Go backend (`go run ./cmd/api`) and navigate to `http://localhost:8080/swagger` to inspect your updated documentation.

---

## Where to Add Examples

Add examples at the level that matches their purpose:

- **Reusable field values:** Add `example` beneath the property in `docs/models/*.yaml`. This documents the schema in every operation that uses it.
- **The pre-filled Swagger UI request payload:** Add `example` beside `schema` under the operation's `requestBody.content.<media-type>` in `docs/paths/*.yaml`. This is the most reliable way to control the value shown by **Try it out**.
- **Response payloads:** Add `example` beside `schema` under `responses.<status>.content.<media-type>` in `docs/paths/*.yaml`; reusable error-response examples belong in `docs/components/responses.yaml`.

For example, an operation-level JSON request example belongs here:

```yaml
requestBody:
  content:
    application/json:
      schema:
        $ref: '../models/auth.yaml#/PasswordLoginRequest'
      example:
        email: "john.doe@example.com"
        password: "Password123"
```

Because each `docs/paths/*.yaml` file is a separate YAML document, its local `#/...` references resolve inside that file. Reference the source definition directly (for example, `../models/auth.yaml#/PasswordLoginRequest` or `../components/responses.yaml#/BadRequest`) instead of routing back through `openapi.yaml`.

## Swagger UI Bundle

Swagger UI loads `docs/openapi.bundle.yaml`, a single-file bundle with every external reference resolved. After changing any source file under `docs/`, regenerate it before opening Swagger UI:

```powershell
npx.cmd --yes @redocly/cli@latest bundle docs/openapi.yaml --output docs/openapi.bundle.yaml
```

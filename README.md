# Source Asia Backend Assignment

This repository contains two parts:

1. `Api-Rate-Limiter` (Part 1)
2. `Product-Catalog-Api` (Part 2)


## Part 1: Rate-Limited API

### Tech Stack

- Go 1.25
- Gin web framework
- In-memory storage with `map` + `sync.Mutex`

### Current Endpoints (as implemented)

Base path: `/rate`

1. `POST /rate/request`
2. `GET /rate/statistics/:userid`



## Rate Limiting Rules

- Maximum accepted requests per user: `5`
- Window size: `60 seconds`
- Window type: fixed window per user (tracked by per-user `StartTime`)
- On exceed: returns `429 Too Many Requests`

## Data Model (in-memory)

Per `user_id`, the server stores:

- `Count`: accepted requests in current window
- `TotalReqPerUser`: total requests seen for user
- `TotalAcceptedCount`: total accepted requests for user
- `RejectedReqCount`: total rejected requests for user
- `StartTime`: start of current window for user

Data is stored in memory only and is lost when the process restarts.

## API Contract

### 1 POST /rate/request

Accepts a request for rate-limited processing.

Request body (JSON):

```json
{
	"user_id": "string (required, non-empty)",
	"payload": { "any": "json object (required)" }
}
```

Validation behavior:

- Invalid JSON -> `400 Bad Request`
- Missing/empty `user_id` -> `400 Bad Request`
- Missing `payload` -> `400 Bad Request`

Success response:

- Status: `200 OK`
- Body:

```json
{
	"status": "accepted",
	"message": "Request received successfully",
	"user_id": "u1",
	"payload": { "example": 1 }
}
```

Rate-limit exceeded response:

- Status: `429 Too Many Requests`
- Body:

```json
{
	"status": "rejected",
	"error": "rate_limit_exceeded",
	"message": "Request limit reached for this window",
	"user_id": "u1",
	"retry_after_seconds": 42
}
```

### 2) GET /rate/statistics/:userid

Returns stats for a specific user.

Success response:

- Status: `200 OK`
- Body:

```json
{
	"status": "ok",
	"window_duration_seconds": 60,
	"user_id": "u1",
	"total_accepted_requests": 5,
	"total_rejected_requests": 2,
	"accepted_current_window": 5,
	"window_resets_at": "2026-05-23 12:34:56",
	"total_user_requests": 7
}
```

User not found response:

- Status: `404 Not Found`
- Body:

```json
{
	"msg": "User Not Found"
}
```

## How to Run

From repository root:

```bash
cd Api-Rate-Limiter
go mod tidy
go run ./main
```

Expected bind address in current code: `localhost:8000`.

## How to Test (curl examples)

### Send requests

```bash
curl -i -X POST http://localhost:8000/rate/request \
	-H "Content-Type: application/json" \
	-d '{"user_id":"alice","payload":{"event":"demo"}}'
```

Send the same request more than 5 times within 1 minute to observe `429` responses.

### Get user stats

```bash
curl -i http://localhost:8000/rate/statistics/alice
```

## Concurrency / Correctness Notes

- Shared state is protected by a single `sync.Mutex`, so concurrent access is synchronized.
- The lock scope currently includes request processing in the handler path, which is safe but may become a throughput bottleneck under high load.

## Production Limitations

- Single-process memory store only.
- State resets on restart.
- No multi-instance/shared counter support.
- No persistence or distributed rate-limiting backend.

## Assignment Fit and Current Deviations


- Implemented: in-memory limiter, per-user counters, `429` on limit exceed, JSON error body, request validation, stats endpoint.
- Deviation: endpoint paths differ (`/rate/request`, `/rate/statistics/:userid` instead of `/request`, `/stats`).
- Deviation: server currently listens on `8000` (the prompt/tests you mentioned used `8001`).
- Deviation: stats endpoint is per-user path parameter, not an aggregated `/stats` response.

## AI Usage Disclosure

AI assistance was used to help draft documentation and trace assignment to product compatibility

## Part 2: Product Catalog With Media

Part 2 implements a product catalog API where each product has core fields and optional media URL arrays.

### Tech Stack

- Go 1.25
- Gin web framework
- In-memory storage (`map[string]Product`)

### Current Base URL and Routes

Server port: `8001`

Base path: `/api/v1`

- `POST /api/v1/products`
- `GET /api/v1/products`
- `POST /api/v1/products/:id/media`

Note: The assignment also expects `GET /products/{id}`. A handler exists in code, but the route is not currently registered in `main.go`.

### Product Shape (Current)

```json
{
	"sku": "SKU-001",
	"name": "Widget A",
	"image_urls": ["https://cdn.example.com/products/sku-001/img-1.jpg"],
	"video_urls": ["https://cdn.example.com/products/sku-001/demo.mp4"]
}
```

Storage key is `sku`.

## API Contract (Current Implementation)

### 1 POST /api/v1/products

Request body:

```json
{
	"name": "string (required, non-empty)",
	"sku": "string (required, non-empty)",
	"image_urls": ["optional array of URL strings"],
	"video_urls": ["optional array of URL strings"]
}
```

Behavior:

- Duplicate `sku` -> `409 Conflict`
- Invalid/missing body parse -> currently returns `404` (should be `400`)
- Empty `name` or `sku` -> `400 Bad Request`
- URL validation attempts to enforce:
	- starts with `http://` or `https://`
	- max URL length `2048`

Current success response:

- Status: `200 OK`

```json
{
	"status": "saved",
	"message": "product saved to database",
	"productId": "SKU-001"
}
```

### 2 GET /api/v1/products

Purpose: list products with pagination controls.

Supported query params:

- `limit` (default `5`)
- `offset` (default `0`)

Validation:

- Negative or non-integer `limit`/`offset` -> `400 Bad Request`

Current response:

- Status: `200 OK`

```json
{
	"success": "true",
	"products": {
		"SKU-001": {
			"sku": "SKU-001",
			"name": "Widget A",
			"image_urls": ["https://..."],
			"video_urls": ["https://..."]
		}
	}
}
```

Implementation note:

- Current list response includes up to first 2 `image_urls` and first 2 `video_urls` per product.
- Assignment asks list endpoint to stay fast and not return full media arrays.

### 3 POST /api/v1/products/:id/media

Request body:

```json
{
	"image_urls": ["optional"],
	"video_urls": ["optional"]
}
```

Behavior:

- Unknown `id` -> `404 Not Found`
- Empty body (`no URLs`) -> `400 Bad Request`

Current success response:

- Status: `200 OK`

```json
{
	"status": "ok",
	"message": "Product url updated"
}
```

Important current behavior gap:

- URL append logic in this endpoint is inverted:
	- it appends when URL is invalid, not when valid
	- video URLs are currently appended to `image_urls`

## Assignment Requirements Coverage (Part 2)

From the assignment screenshots, required endpoints are:

- `POST /products`
- `GET /products` (fast list, no full media arrays)
- `GET /products/{id}`
- `POST /products/{id}/media`

Validation required:

- reject empty `name`/`sku` on create
- reject invalid URLs (`http://` or `https://` only, max length)
- enforce max URLs per request (example: max 20)
- reject duplicate `sku`

Current implementation status:

- Implemented: create, list, add-media endpoints and in-memory storage.
- Partially implemented: URL validation exists in create flow.
- Missing/incomplete:
	- `GET /products/{id}` route registration in router
	- list response shape currently does not expose `id`, counts, or pagination object
	- create currently returns `200` instead of expected `201`
	- create parse errors currently return `404` instead of `400`
	- add-media validation/append logic should be corrected
	- max URLs per request is not currently enforced as a clear limit

## Data Model (In-Memory Storage)

### Current Implementation

Products are stored in a single Go `map`:


type Storage map[string]Product
var ProductStorage Storage = make(Storage)

type Product struct {
	Sku       string
	Name      string
	ImageUrls []string
	VideoUrls []string
}


- **Key**: product SKU (string)
- **Value**: full `Product` struct including all image and video URLs as slices

### Storage Characteristics

- **In-memory only**: all data is lost when process restarts
- **Single-threaded safety**: no mutex currently; concurrent map access is not safe
- **No indexing**: lookups are by SKU, but range queries or filters require full scan
- **Media storage**: URLs stored inline in product struct (no separate media table)

## List vs Detail Query Behavior

### GET /api/v1/products (List Query)

**Purpose**: fast product discovery and browsing

**Current behavior**:
- Scans entire product map
- Returned fields: `sku`, `name`, plus first 2 `image_urls` and first 2 `video_urls`


**Performance implications**:
- Memory efficient: only first 2 URLs returned per product
- Network efficient: smaller JSON payloads

### GET /api/v1/products/{id} (Detail Query)

**Purpose**: fetch full product details including all media

**Expected behavior** (from assignment):
- Direct SKU lookup by ID 
- Returns all fields including all image and video URLs
- Single product response

**Performance implications**:
- Constant time lookup (ideal)
- Full media array returned; can have large JSON if URLs are numerous
- Best for client already knowing which product to fetch


## Production Architecture: PostgreSQL + CDN

If this API were deployed to production with a real database and CDN, here's what would change:

### 1. Database: PostgreSQL

**Schema changes**:
```sql
CREATE TABLE products (
  id SERIAL PRIMARY KEY,
  sku VARCHAR(255) UNIQUE NOT NULL,
  name VARCHAR(255) NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE product_media (
  id SERIAL PRIMARY KEY,
  product_id INT REFERENCES products(id) ON DELETE CASCADE,
  media_type VARCHAR(10) CHECK (media_type IN ('image', 'video')),
  url VARCHAR(2048) NOT NULL,
  display_order INT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_media_product_id ON product_media(product_id);
```

### 2. Storage for Media URLs: CDN

**Current (in-memory)**:
- URLs are arbitrary strings stored in memory
- No guarantee URLs are valid or reachable
- No version control over media

**Production with CDN**:
- Store URL strings in `product_media.url` column
- URLs point to CDN domain (e.g., `https://cdn.example.com/products/SKU-001/img-1.jpg`)
- Actual files (images, videos) stored in cloud storage (S3, Azure Blob, GCS)
- CDN edge caches serve files globally


### 5. Performance Estimates

**In-memory (current)**:
- List 1000 products: ~10ms (full scan + serialize)
- Detail 1 product: ~1ms (hash lookup)
- Throughput: ~500 requests/sec (single thread, depends on JSON size)



## How to Run Part 2

From repository root:

```bash
cd Product-Catalog-Api
go mod tidy
go run ./main
```

Service runs on:

- `http://localhost:8001`

## Example curl Commands (Part 2)

Create product:

```bash
curl -i -X POST http://localhost:8001/api/v1/products \
	-H "Content-Type: application/json" \
	-d '{
		"name":"Widget A",
		"sku":"SKU-001",
		"image_urls":["https://cdn.example.com/products/sku-001/img-1.jpg"],
		"video_urls":["https://cdn.example.com/products/sku-001/demo.mp4"]
	}'
```

List products:

```bash
curl -i "http://localhost:8001/api/v1/products?limit=10&offset=0"
```

Append media:

```bash
curl -i -X POST http://localhost:8001/api/v1/products/SKU-001/media \
	-H "Content-Type: application/json" \
	-d '{
		"image_urls":["https://cdn.example.com/products/sku-001/img-2.jpg"],
		"video_urls":["https://cdn.example.com/products/sku-001/demo-2.mp4"]
	}'
```



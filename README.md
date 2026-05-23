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


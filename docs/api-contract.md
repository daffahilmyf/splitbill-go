# API Contract

This document defines the shared HTTP API contract for Splitbill.

## Envelope

All successful responses use a consistent envelope.

```json
{
  "data": {},
  "meta": {
    "request_id": "req_123",
    "pagination": {
      "limit": 20,
      "offset": 0,
      "total": 100
    }
  }
}
```

Notes:
- `meta` is optional.
- `request_id` is present when `X-Request-ID` is provided or generated.
- `pagination` is only present for list endpoints.

## Error Envelope

All error responses use the same error envelope.

```json
{
  "error": {
    "code": "invalid_input",
    "message": "invalid input",
    "details": [
      {"field": "limit", "rule": "max", "param": "200"}
    ]
  },
  "meta": {
    "request_id": "req_123"
  }
}
```

Notes:
- `details` is optional and is used for validation errors.
- `meta.request_id` is included when available.

## Error Codes

- `invalid_input`: payload validation errors.
- `invalid_json`: malformed JSON body.
- `unauthorized`: missing or invalid authentication.
- `not_found`: resource does not exist.
- `conflict`: resource conflict.
- `rate_limited`: too many requests.
- `idempotency_conflict`: same idempotency key with a different payload.
- `idempotency_in_progress`: request is already in progress.
- `internal`: unexpected server error.

## Pagination

List endpoints accept `limit` and `offset` query parameters.

Examples:
- `GET /v1/groups?limit=20&offset=0`
- `GET /v1/scans/{id}/items?limit=50&offset=100`

The response includes `meta.pagination` with `limit`, `offset`, and `total`.

## Request ID

- Send `X-Request-ID` to correlate requests across services.
- The server returns the same value in `X-Request-ID` and `meta.request_id`.

## Idempotency

- For write endpoints, you can send `Idempotency-Key` to avoid duplicate processing.
- A reused key with a different payload returns `idempotency_conflict`.

## Timestamps

All timestamps are RFC3339 in UTC, for example `2026-03-12T04:00:00Z`.

## Money Format

All money values are represented as:

```json
{
  "amount_cents": 12345,
  "currency": "USD"
}
```

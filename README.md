# Splitbill Backend

## Requirements
- Go (per `go.mod`)
- Docker (for integration tests and local services)
- Optional: Tesseract + Leptonica (for OCR with `-tags=tesseract`)

## Quick Start
1. Create dev JWT keys:
   - `mkdir -p dev/keys`
   - `openssl genrsa -out dev/keys/jwt_private.pem 2048`
   - `openssl rsa -in dev/keys/jwt_private.pem -pubout -out dev/keys/jwt_public.pem`
2. Start local stack (runs migrations automatically):
   - `docker compose up -d --build`
3. API will be on `http://localhost:8080` and gRPC on `:19090`.
4. Swagger UI is on `http://localhost:8080/docs/index.html`.
5. Jaeger UI is on `http://localhost:16686`.

## Environment Variables (prefix: `SPLITBILL_`)
- `ENV` (default: `development`)
- `LOGLEVEL` (default: `info`)
- `DATABASE_DSN`
- `JWT_PRIVATE_KEY_PATH`
- `JWT_PUBLIC_KEY_PATH`
- `JWT_ISSUER` (default: `splitbill`)
- `JWT_AUDIENCE` (default: `splitbill`)
- `JWT_ACCESSTTLMIN` (default: `15`)
- `NATS_URL` (default: `nats://localhost:4222`)
- `NATS_STREAM` (default: `splitbill`)
- `NATS_CONSUMER` (default: `splitbill-worker`)
- `NATS_DLQ` (default: `scan.ocr.dlq`)
- `NATS_MAXDELIVER` (default: `5`)
- `S3_ENDPOINT`
- `S3_BUCKET`
- `S3_ACCESSKEY`
- `S3_SECRETKEY`
- `S3_REGION` (default: `us-east-1`)
- `S3_USESSL` (default: `false`)
- `SMTP_ENABLED` (default: `false`)\r\n- `SMTP_NOOP_LOGLEVEL` (default: `info`)\r\n- `SMTP_HOST`
- `SMTP_PORT` (default: `587`)
- `SMTP_USERNAME`
- `SMTP_PASSWORD`
- `SMTP_FROM`
- `OCR_LANGUAGE` (default: `eng`)
- `WEBHOOK_SECRET` (default: empty)
- `TELEMETRY_OTLPENDPOINT`
- `TELEMETRY_OTLP_INSECURE` (default: `false`)
- `TELEMETRY_METRICSENDPOINT` (default: `/metrics`)
- `TELEMETRY_SAMPLING_RATIO` (default: `1.0`)
- `RATE_LIMIT_ENABLED` (default: `true`)
- `RATE_LIMIT_AUTH_RPS` (default: `5`)
- `RATE_LIMIT_AUTH_BURST` (default: `10`)
- `RATE_LIMIT_SCAN_RPS` (default: `2`)
- `RATE_LIMIT_SCAN_BURST` (default: `5`)

## Tests
- `go test ./...`
- With OCR (requires Tesseract): `go test -tags=tesseract ./...`

## Swagger
- Generate/update: `swag init -g cmd/splitbill/main.go -o docs`
- UI: `http://localhost:8080/docs/index.html`

## API Contract
- See `docs/api-contract.md`

## Tracing (Jaeger)
- UI: `http://localhost:16686`
- OTLP gRPC endpoint: `jaeger:4317`

## DLQ Redrive
- `go run ./cmd/splitbill dlq redrive --limit 100`
- `go run ./cmd/splitbill dlq redrive --subject scan.ocr.dlq --target scan.ocr`
- `go run ./cmd/splitbill dlq redrive --dry-run`





# Splitbill Backend

## Requirements
- Go (per `go.mod`)
- Docker (for integration tests and local services)
- Optional: Tesseract + Leptonica (for OCR with `-tags=tesseract`)

## Quick Start
1. Start local dependencies:
   - `docker compose up -d`
2. Run migrations:
   - `go run ./cmd/splitbill migrate`
3. Start API:
   - `go run ./cmd/splitbill api`
4. Start worker:
   - `go run ./cmd/splitbill worker`

## Environment Variables (prefix: `SPLITBILL_`)
- `ENV` (default: `development`)
- `LOGLEVEL` (default: `info`)
- `DATABASE_DSN`
- `JWT_PRIVATEKEYPATH`
- `JWT_PUBLICKEYPATH`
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
- `SMTP_HOST`
- `SMTP_PORT` (default: `587`)
- `SMTP_USERNAME`
- `SMTP_PASSWORD`
- `SMTP_FROM`
- `OCR_LANGUAGE` (default: `eng`)
- `WEBHOOK_SECRET` (default: empty)
- `TELEMETRY_OTLPENDPOINT`
- `TELEMETRY_OTLPINSECURE` (default: `false`)
- `TELEMETRY_METRICSENDPOINT` (default: `/metrics`)

## Tests
- `go test ./...`
- With OCR (requires Tesseract): `go test -tags=tesseract ./...`

## DLQ Redrive
- `go run ./cmd/splitbill dlq redrive --limit 100`
- `go run ./cmd/splitbill dlq redrive --subject scan.ocr.dlq --target scan.ocr`
- `go run ./cmd/splitbill dlq redrive --dry-run`

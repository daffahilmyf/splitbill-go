# Splitbill Backend V1 (Performance-First, Secure, Reliable) with Clean Architecture, DDD, Zap, OCR, Cobra/Viper

## Summary
Build a production-grade Go backend focused on groups/expenses/balances with REST as public API and internal gRPC. Use Hexagonal (ports/adapters) architecture with pragmatic DDD, Postgres+sqlc+Goose, Zap JSON logging, Viper config, Cobra CLI, and async receipt scanning with S3 + NATS worker. Reliability, security, and performance are first-class requirements in all layers.

## Key Changes
1. **Architecture (Hexagonal + Pragmatic DDD)**
   1. Domain layer: entities, value objects, domain services, errors.
   2. Application layer (use cases): orchestrate domain logic, enforce invariants.
   3. Ports (interfaces) defined in application layer; adapters implement.
   4. Dependency direction always inward.

2. **Reliability First**
   1. Idempotent APIs where needed (e.g., scan finalize).
   2. Transactional outbox for event publication to NATS.
   3. Retries with bounded backoff for webhook/email.
   4. Graceful shutdown and readiness checks.

3. **Security First**
   1. Argon2id hashing; JWT RS256 with refresh rotation.
   2. Strict input validation and PII redaction in logs.
   3. Parameterized queries only; secrets from env.

4. **Performance First**
   1. sqlc for zero-reflection DB access, tuned indexes.
   2. Request timeouts, context propagation, and bounded concurrency.
   3. Preallocate slices; avoid unnecessary allocations; use pools where justified.

5. **Indexing Good Practices**
   1. Create indexes for all foreign keys and frequent filters (`user_id`, `group_id`, `scan_id`).
   2. Add composite indexes for common query patterns (e.g., `(group_id, created_at DESC)`).
   3. Avoid over-indexing: each index must have a query justification.
   4. Regularly review query plans and add missing indexes during profiling.

6. **CLI & Config**
   1. Cobra single binary: `splitbill api`, `splitbill worker`, `splitbill migrate`.
   2. Viper env-first with optional config file.

7. **Logging (Zap)**
   1. Zap production JSON with sampling; `INFO` default.
   2. Required fields: `service`, `env`, `request_id`, `trace_id`, `span_id`.
   3. PII redaction and boundary-layer error logging.

8. **Observability**
   1. Prometheus metrics for HTTP requests and latencies.
   2. OpenTelemetry tracing for HTTP, outbox, and DB operations.

9. **REST API (Gin)**
   1. `/v1` endpoints for auth, groups, expenses, balances, scans.
   2. Middleware: request ID, logging, auth, validation, recovery.

10. **Internal gRPC**
    1. Protos in `proto/splitbill/v1/*`, generated to `internal/adapter/grpc/gen`.
    2. Health service enabled; status updated on shutdown.
    3. JWT metadata auth enforced for non-health calls.

11. **Data Layer**
    1. Postgres schema: users, groups, members, expenses, splits, invites, scans, scan_results, scan_items, refresh_tokens, outbox.
    2. Goose migrations; sqlc repositories; money in `BIGINT` cents.

12. **OCR Scan Feature**
    1. Presigned S3 uploads, async NATS jobs, Tesseract OCR.
    2. Results via polling + webhook; 30-day retention.

13. **Queue Durability + DLQ**
    1. NATS JetStream stream `splitbill` with durable consumer.
    2. Worker uses pull subscription and ACK/NAK for retries.
    3. Messages exceeding `max_deliver` are routed to DLQ subject.

14. **CI & Tooling**
    1. GitHub Actions runs `make verify-sqlc` and `go test ./...`.
    2. Docker compose provided for local Postgres, NATS, MinIO.

## Public Interfaces
1. REST endpoints under `/v1` including scan endpoints.
2. Internal gRPC services in `proto/splitbill/v1/*`.

## Commit Strategy (Atomic, Conventional Commits)
1. `chore(cli): add cobra + viper bootstrap and config schema`
2. `chore(logging): add zap logger, middleware, redaction`
3. `feat(domain): add core domain models + use case ports`
4. `feat(api): add REST handlers for auth/groups/expenses/balances`
5. `feat(db): add migrations + sqlc repositories`
6. `feat(scan): add scan endpoints + S3 presigned upload`
7. `feat(worker): add NATS worker + OCR pipeline`
8. `feat(scan): add parsing + results + webhook delivery`
9. `test: add unit/integration tests for scan + core flows`

## Test Plan
1. Unit tests for domain/use cases.
2. REST handler tests.
3. gRPC tests with `bufconn`.
4. Worker tests with OCR fixtures.
5. Integration tests with Postgres + NATS + MinIO.

## Assumptions
1. Pragmatic DDD with hexagonal layering.
2. Tesseract OCR acceptable for V1 accuracy.
3. Single currency in V1.
4. Email-only notifications in V1.

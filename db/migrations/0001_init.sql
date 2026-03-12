-- +goose Up
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE groups (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    owner_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE group_members (
    id UUID PRIMARY KEY,
    group_id UUID NOT NULL REFERENCES groups(id),
    user_id UUID NOT NULL REFERENCES users(id),
    role TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (group_id, user_id)
);

CREATE TABLE expenses (
    id UUID PRIMARY KEY,
    group_id UUID NOT NULL REFERENCES groups(id),
    paid_by_user UUID NOT NULL REFERENCES users(id),
    amount_cents BIGINT NOT NULL,
    description TEXT NOT NULL,
    incurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE expense_splits (
    id UUID PRIMARY KEY,
    expense_id UUID NOT NULL REFERENCES expenses(id),
    user_id UUID NOT NULL REFERENCES users(id),
    amount_cents BIGINT NOT NULL
);

CREATE TABLE invites (
    id UUID PRIMARY KEY,
    group_id UUID NOT NULL REFERENCES groups(id),
    email TEXT NOT NULL,
    token_hash TEXT NOT NULL,
    status TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    accepted_at TIMESTAMPTZ
);

CREATE TABLE refresh_tokens (
    token_hash TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at TIMESTAMPTZ
);

CREATE TABLE scans (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    file_key TEXT NOT NULL,
    status TEXT NOT NULL,
    webhook_url TEXT,
    error_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE scan_results (
    scan_id UUID PRIMARY KEY REFERENCES scans(id),
    merchant TEXT,
    purchase_date TIMESTAMPTZ,
    subtotal_cents BIGINT,
    tax_cents BIGINT,
    tip_cents BIGINT,
    total_cents BIGINT,
    confidence DOUBLE PRECISION,
    parsed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE scan_items (
    id UUID PRIMARY KEY,
    scan_id UUID NOT NULL REFERENCES scans(id),
    name TEXT NOT NULL,
    quantity INT NOT NULL,
    amount_cents BIGINT NOT NULL,
    line_no INT NOT NULL,
    confidence DOUBLE PRECISION
);

CREATE TABLE outbox (
    id UUID PRIMARY KEY,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS scan_items;
DROP TABLE IF EXISTS scan_results;
DROP TABLE IF EXISTS scans;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS invites;
DROP TABLE IF EXISTS expense_splits;
DROP TABLE IF EXISTS expenses;
DROP TABLE IF EXISTS group_members;
DROP TABLE IF EXISTS groups;
DROP TABLE IF EXISTS users;

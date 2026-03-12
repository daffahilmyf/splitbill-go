-- +goose Up
CREATE TABLE payments (
    id UUID PRIMARY KEY,
    group_id UUID NOT NULL REFERENCES groups(id),
    payer_id UUID NOT NULL REFERENCES users(id),
    payee_id UUID NOT NULL REFERENCES users(id),
    amount_cents BIGINT NOT NULL,
    paid_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_payments_group_paid_at ON payments (group_id, paid_at DESC);
CREATE INDEX IF NOT EXISTS idx_payments_group_payer ON payments (group_id, payer_id);
CREATE INDEX IF NOT EXISTS idx_payments_group_payee ON payments (group_id, payee_id);

-- +goose Down
DROP INDEX IF EXISTS idx_payments_group_payee;
DROP INDEX IF EXISTS idx_payments_group_payer;
DROP INDEX IF EXISTS idx_payments_group_paid_at;
DROP TABLE IF EXISTS payments;

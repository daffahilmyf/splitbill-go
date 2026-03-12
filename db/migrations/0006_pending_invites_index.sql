-- +goose Up
CREATE INDEX IF NOT EXISTS idx_invites_pending_email_status_expires_created
ON invites (lower(email), status, expires_at, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_invites_pending_email_status_expires_created;

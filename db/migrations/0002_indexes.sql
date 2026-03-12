-- +goose Up
CREATE INDEX IF NOT EXISTS idx_groups_owner_id ON groups (owner_id);
CREATE INDEX IF NOT EXISTS idx_group_members_group_id ON group_members (group_id);
CREATE INDEX IF NOT EXISTS idx_group_members_user_id ON group_members (user_id);
CREATE INDEX IF NOT EXISTS idx_expenses_group_id ON expenses (group_id);
CREATE INDEX IF NOT EXISTS idx_expenses_paid_by ON expenses (paid_by_user);
CREATE INDEX IF NOT EXISTS idx_expenses_group_incurred ON expenses (group_id, incurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_expense_splits_expense_id ON expense_splits (expense_id);
CREATE INDEX IF NOT EXISTS idx_expense_splits_user_id ON expense_splits (user_id);
CREATE INDEX IF NOT EXISTS idx_invites_group_id ON invites (group_id);
CREATE INDEX IF NOT EXISTS idx_invites_email ON invites (email);
CREATE INDEX IF NOT EXISTS idx_scans_user_id ON scans (user_id);
CREATE INDEX IF NOT EXISTS idx_scans_status ON scans (status);
CREATE INDEX IF NOT EXISTS idx_scan_items_scan_id ON scan_items (scan_id);
CREATE INDEX IF NOT EXISTS idx_outbox_status_created ON outbox (status, created_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens (user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_refresh_tokens_user_id;
DROP INDEX IF EXISTS idx_outbox_status_created;
DROP INDEX IF EXISTS idx_scan_items_scan_id;
DROP INDEX IF EXISTS idx_scans_status;
DROP INDEX IF EXISTS idx_scans_user_id;
DROP INDEX IF EXISTS idx_invites_email;
DROP INDEX IF EXISTS idx_invites_group_id;
DROP INDEX IF EXISTS idx_expense_splits_user_id;
DROP INDEX IF EXISTS idx_expense_splits_expense_id;
DROP INDEX IF EXISTS idx_expenses_group_incurred;
DROP INDEX IF EXISTS idx_expenses_paid_by;
DROP INDEX IF EXISTS idx_expenses_group_id;
DROP INDEX IF EXISTS idx_group_members_user_id;
DROP INDEX IF EXISTS idx_group_members_group_id;
DROP INDEX IF EXISTS idx_groups_owner_id;

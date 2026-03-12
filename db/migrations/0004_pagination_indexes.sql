-- +goose Up
CREATE INDEX IF NOT EXISTS idx_group_members_group_created ON group_members (group_id, created_at);
CREATE INDEX IF NOT EXISTS idx_scan_items_scan_line ON scan_items (scan_id, line_no);
CREATE INDEX IF NOT EXISTS idx_scans_user_created ON scans (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_invites_group_created ON invites (group_id, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_invites_group_created;
DROP INDEX IF EXISTS idx_scans_user_created;
DROP INDEX IF EXISTS idx_scan_items_scan_line;
DROP INDEX IF EXISTS idx_group_members_group_created;

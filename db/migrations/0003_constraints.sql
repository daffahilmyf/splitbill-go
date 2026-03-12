-- +goose Up
ALTER TABLE expenses
    ADD CONSTRAINT expenses_amount_nonnegative CHECK (amount_cents >= 0);

ALTER TABLE expense_splits
    ADD CONSTRAINT expense_splits_amount_nonnegative CHECK (amount_cents >= 0);

ALTER TABLE scan_items
    ADD CONSTRAINT scan_items_amount_nonnegative CHECK (amount_cents >= 0),
    ADD CONSTRAINT scan_items_quantity_positive CHECK (quantity > 0);

ALTER TABLE scans
    ADD CONSTRAINT scans_status_valid CHECK (status IN ('pending','processing','completed','failed'));

ALTER TABLE invites
    ADD CONSTRAINT invites_status_valid CHECK (status IN ('pending','accepted','expired'));

-- +goose Down
ALTER TABLE invites DROP CONSTRAINT IF EXISTS invites_status_valid;
ALTER TABLE scans DROP CONSTRAINT IF EXISTS scans_status_valid;
ALTER TABLE scan_items DROP CONSTRAINT IF EXISTS scan_items_quantity_positive;
ALTER TABLE scan_items DROP CONSTRAINT IF EXISTS scan_items_amount_nonnegative;
ALTER TABLE expense_splits DROP CONSTRAINT IF EXISTS expense_splits_amount_nonnegative;
ALTER TABLE expenses DROP CONSTRAINT IF EXISTS expenses_amount_nonnegative;

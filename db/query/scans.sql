-- name: CreateScan :exec
INSERT INTO scans (id, user_id, file_key, status, webhook_url, error_reason)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateScanStatus :exec
UPDATE scans SET status = $2, error_reason = $3, updated_at = now()
WHERE id = $1;

-- name: GetScanByID :one
SELECT id, user_id, file_key, status, webhook_url, error_reason, created_at, updated_at
FROM scans
WHERE id = $1;

-- name: SaveScanResult :exec
INSERT INTO scan_results (scan_id, merchant, purchase_date, subtotal_cents, tax_cents, tip_cents, total_cents, confidence)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (scan_id) DO UPDATE SET
    merchant = EXCLUDED.merchant,
    purchase_date = EXCLUDED.purchase_date,
    subtotal_cents = EXCLUDED.subtotal_cents,
    tax_cents = EXCLUDED.tax_cents,
    tip_cents = EXCLUDED.tip_cents,
    total_cents = EXCLUDED.total_cents,
    confidence = EXCLUDED.confidence,
    parsed_at = now();

-- name: GetScanResult :one
SELECT scan_id, merchant, purchase_date, subtotal_cents, tax_cents, tip_cents, total_cents, confidence, parsed_at
FROM scan_results
WHERE scan_id = $1;

-- name: DeleteScanItems :exec
DELETE FROM scan_items WHERE scan_id = $1;

-- name: InsertScanItem :exec
INSERT INTO scan_items (id, scan_id, name, quantity, amount_cents, line_no, confidence)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CountScanItems :one
SELECT COUNT(*)
FROM scan_items
WHERE scan_id = $1;

-- name: ListScanItems :many
SELECT name, quantity, amount_cents, line_no, confidence
FROM scan_items
WHERE scan_id = $1
ORDER BY line_no ASC;

-- name: ListScanItemsPaginated :many
SELECT name, quantity, amount_cents, line_no, confidence
FROM scan_items
WHERE scan_id = $1
ORDER BY line_no ASC
LIMIT $2 OFFSET $3;

package postgres

import (
    "context"
    "database/sql"
    "encoding/json"
    "errors"

    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/google/uuid"
)

type ScanRepo struct {
    db *sql.DB
}

func NewScanRepo(db *sql.DB) *ScanRepo {
    return &ScanRepo{db: db}
}

func (r *ScanRepo) Create(ctx context.Context, scan *domain.Scan) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO scans (id, user_id, file_key, status, webhook_url, error_reason) VALUES ($1, $2, $3, $4, $5, $6)`,
        scan.ID, scan.UserID, scan.FileKey, string(scan.Status), scan.WebhookURL, scan.ErrorReason,
    )
    return err
}

func (r *ScanRepo) UpdateStatus(ctx context.Context, scanID string, status domain.ScanStatus, reason string) error {
    _, err := r.db.ExecContext(ctx,
        `UPDATE scans SET status = $2, error_reason = $3, updated_at = now() WHERE id = $1`,
        scanID, string(status), reason,
    )
    return err
}

func (r *ScanRepo) EnqueueProcessing(ctx context.Context, scanID string) error {
    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback()
    }()

    if _, err := tx.ExecContext(ctx,
        `UPDATE scans SET status = $2, error_reason = $3, updated_at = now() WHERE id = $1`,
        scanID, string(domain.ScanProcessing), "",
    ); err != nil {
        return err
    }

    payload, err := json.Marshal(map[string]string{"scan_id": scanID})
    if err != nil {
        return err
    }

    if _, err := tx.ExecContext(ctx,
        `INSERT INTO outbox (id, event_type, payload, status) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), "scan.ocr", payload, "pending",
    ); err != nil {
        return err
    }

    return tx.Commit()
}

func (r *ScanRepo) GetByID(ctx context.Context, scanID string) (*domain.Scan, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT id, user_id, file_key, status, webhook_url, error_reason, created_at, updated_at FROM scans WHERE id = $1`,
        scanID,
    )

    var s domain.Scan
    var status string
    if err := row.Scan(&s.ID, &s.UserID, &s.FileKey, &status, &s.WebhookURL, &s.ErrorReason, &s.CreatedAt, &s.UpdatedAt); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }
    s.Status = domain.ScanStatus(status)
    return &s, nil
}

func (r *ScanRepo) SaveResult(ctx context.Context, result *domain.ScanResult, items []domain.ScanItem) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO scan_results (scan_id, merchant, purchase_date, subtotal_cents, tax_cents, tip_cents, total_cents, confidence)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
         ON CONFLICT (scan_id) DO UPDATE SET
            merchant = EXCLUDED.merchant,
            purchase_date = EXCLUDED.purchase_date,
            subtotal_cents = EXCLUDED.subtotal_cents,
            tax_cents = EXCLUDED.tax_cents,
            tip_cents = EXCLUDED.tip_cents,
            total_cents = EXCLUDED.total_cents,
            confidence = EXCLUDED.confidence,
            parsed_at = now()`,
        result.ScanID, result.Merchant, result.Date, result.Subtotal.Amount, result.Tax.Amount, result.Tip.Amount, result.Total.Amount, result.Confidence,
    )
    if err != nil {
        return err
    }

    if _, err := r.db.ExecContext(ctx, `DELETE FROM scan_items WHERE scan_id = $1`, result.ScanID); err != nil {
        return err
    }

    for _, item := range items {
        if _, err := r.db.ExecContext(ctx,
            `INSERT INTO scan_items (id, scan_id, name, quantity, amount_cents, line_no, confidence)
             VALUES ($1, $2, $3, $4, $5, $6, $7)`,
            uuid.NewString(), result.ScanID, item.Name, item.Quantity, item.Amount.Amount, item.LineNo, item.Confidence,
        ); err != nil {
            return err
        }
    }

    return nil
}

func (r *ScanRepo) GetResult(ctx context.Context, scanID string) (*domain.ScanResult, []domain.ScanItem, error) {
    row := r.db.QueryRowContext(ctx,
        `SELECT scan_id, merchant, purchase_date, subtotal_cents, tax_cents, tip_cents, total_cents, confidence, parsed_at
         FROM scan_results WHERE scan_id = $1`,
        scanID,
    )

    var res domain.ScanResult
    var subtotal, tax, tip, total int64
    if err := row.Scan(&res.ScanID, &res.Merchant, &res.Date, &subtotal, &tax, &tip, &total, &res.Confidence, &res.ParsedAt); err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, nil, nil
        }
        return nil, nil, err
    }
    res.Subtotal = domain.Money{Amount: subtotal}
    res.Tax = domain.Money{Amount: tax}
    res.Tip = domain.Money{Amount: tip}
    res.Total = domain.Money{Amount: total}

    rows, err := r.db.QueryContext(ctx,
        `SELECT name, quantity, amount_cents, line_no, confidence FROM scan_items WHERE scan_id = $1 ORDER BY line_no ASC`,
        scanID,
    )
    if err != nil {
        return &res, nil, err
    }
    defer rows.Close()

    var items []domain.ScanItem
    for rows.Next() {
        var item domain.ScanItem
        var amount int64
        if err := rows.Scan(&item.Name, &item.Quantity, &amount, &item.LineNo, &item.Confidence); err != nil {
            return &res, nil, err
        }
        item.ScanID = scanID
        item.Amount = domain.Money{Amount: amount}
        items = append(items, item)
    }

    return &res, items, rows.Err()
}

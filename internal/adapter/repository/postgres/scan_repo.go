package postgres

import (
    "context"
    "database/sql"
    "encoding/json"
    "errors"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
    "github.com/google/uuid"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
)

type ScanRepo struct {
    db *sql.DB
    q  *sqlc.Queries
}

func NewScanRepo(db *sql.DB) *ScanRepo {
    return &ScanRepo{db: db, q: sqlc.New(db)}
}

func (r *ScanRepo) Create(ctx context.Context, scan *domain.Scan) error {
    id, err := parseUUID(scan.ID)
    if err != nil {
        return err
    }
    uid, err := parseUUID(scan.UserID)
    if err != nil {
        return err
    }

    return r.q.CreateScan(ctx, sqlc.CreateScanParams{
        ID:          id,
        UserID:      uid,
        FileKey:     scan.FileKey,
        Status:      string(scan.Status),
        WebhookUrl:  nullString(scan.WebhookURL),
        ErrorReason: nullString(scan.ErrorReason),
    })
}

func (r *ScanRepo) UpdateStatus(ctx context.Context, scanID string, status domain.ScanStatus, reason string) error {
    id, err := parseUUID(scanID)
    if err != nil {
        return err
    }

    return r.q.UpdateScanStatus(ctx, sqlc.UpdateScanStatusParams{
        ID:          id,
        Status:      string(status),
        ErrorReason: nullString(reason),
    })
}

func (r *ScanRepo) EnqueueProcessing(ctx context.Context, scanID string) error {
    tracer := otel.Tracer("splitbill/db")
    ctx, span := tracer.Start(ctx, "scan.enqueue")
    span.SetAttributes(attribute.String("scan.id", scanID))
    defer span.End()

    id, err := parseUUID(scanID)
    if err != nil {
        span.RecordError(err)
        return err
    }

    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        span.RecordError(err)
        return err
    }
    defer func() {
        _ = tx.Rollback()
    }()

    qtx := r.q.WithTx(tx)

    if err := qtx.UpdateScanStatus(ctx, sqlc.UpdateScanStatusParams{
        ID:          id,
        Status:      string(domain.ScanProcessing),
        ErrorReason: nullString(""),
    }); err != nil {
        span.RecordError(err)
        return err
    }

    payload, err := json.Marshal(map[string]string{"scan_id": scanID})
    if err != nil {
        span.RecordError(err)
        return err
    }

    if err := qtx.CreateOutboxEvent(ctx, sqlc.CreateOutboxEventParams{
        ID:        uuid.New(),
        EventType: "scan.ocr",
        Payload:   payload,
        Status:    "pending",
    }); err != nil {
        span.RecordError(err)
        return err
    }

    return tx.Commit()
}

func (r *ScanRepo) GetByID(ctx context.Context, scanID string) (*domain.Scan, error) {
    id, err := parseUUID(scanID)
    if err != nil {
        return nil, err
    }

    row, err := r.q.GetScanByID(ctx, id)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, err
    }

    return &domain.Scan{
        ID:          row.ID.String(),
        UserID:      row.UserID.String(),
        FileKey:     row.FileKey,
        Status:      domain.ScanStatus(row.Status),
        WebhookURL:  row.WebhookUrl.String,
        ErrorReason: row.ErrorReason.String,
        CreatedAt:   row.CreatedAt,
        UpdatedAt:   row.UpdatedAt,
    }, nil
}

func (r *ScanRepo) SaveResult(ctx context.Context, result *domain.ScanResult, items []domain.ScanItem) error {
    scanID, err := parseUUID(result.ScanID)
    if err != nil {
        return err
    }

    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return err
    }
    defer func() {
        _ = tx.Rollback()
    }()

    qtx := r.q.WithTx(tx)

    if err := qtx.SaveScanResult(ctx, sqlc.SaveScanResultParams{
        ScanID:        scanID,
        Merchant:      nullString(result.Merchant),
        PurchaseDate:  nullTime(result.Date),
        SubtotalCents: nullInt64(result.Subtotal.Amount),
        TaxCents:      nullInt64(result.Tax.Amount),
        TipCents:      nullInt64(result.Tip.Amount),
        TotalCents:    nullInt64(result.Total.Amount),
        Confidence:    nullFloat(result.Confidence),
    }); err != nil {
        return err
    }

    if err := qtx.DeleteScanItems(ctx, scanID); err != nil {
        return err
    }

    for _, item := range items {
        if err := qtx.InsertScanItem(ctx, sqlc.InsertScanItemParams{
            ID:          uuid.New(),
            ScanID:      scanID,
            Name:        item.Name,
            Quantity:    int32(item.Quantity),
            AmountCents: item.Amount.Amount,
            LineNo:      int32(item.LineNo),
            Confidence:  nullFloat(item.Confidence),
        }); err != nil {
            return err
        }
    }

    return tx.Commit()
}

func (r *ScanRepo) GetResult(ctx context.Context, scanID string) (*domain.ScanResult, []domain.ScanItem, error) {
    id, err := parseUUID(scanID)
    if err != nil {
        return nil, nil, err
    }

    row, err := r.q.GetScanResult(ctx, id)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, nil, nil
        }
        return nil, nil, err
    }

    result := &domain.ScanResult{
        ScanID:     row.ScanID.String(),
        Merchant:   row.Merchant.String,
        Date:       toTimePtr(row.PurchaseDate),
        Subtotal:   domain.Money{Amount: row.SubtotalCents.Int64},
        Tax:        domain.Money{Amount: row.TaxCents.Int64},
        Tip:        domain.Money{Amount: row.TipCents.Int64},
        Total:      domain.Money{Amount: row.TotalCents.Int64},
        Confidence: row.Confidence.Float64,
        ParsedAt:   row.ParsedAt,
    }

    rows, err := r.q.ListScanItems(ctx, id)
    if err != nil {
        return result, nil, err
    }

    items := make([]domain.ScanItem, 0, len(rows))
    for _, row := range rows {
        items = append(items, domain.ScanItem{
            ScanID:     scanID,
            Name:       row.Name,
            Quantity:   int(row.Quantity),
            Amount:     domain.Money{Amount: row.AmountCents},
            LineNo:     int(row.LineNo),
            Confidence: row.Confidence.Float64,
        })
    }

    return result, items, nil
}

func nullString(s string) sql.NullString {
    if s == "" {
        return sql.NullString{}
    }
    return sql.NullString{String: s, Valid: true}
}

func nullTime(t *time.Time) sql.NullTime {
    if t == nil {
        return sql.NullTime{}
    }
    return sql.NullTime{Time: *t, Valid: true}
}

func nullInt64(v int64) sql.NullInt64 {
    if v == 0 {
        return sql.NullInt64{}
    }
    return sql.NullInt64{Int64: v, Valid: true}
}

func nullFloat(v float64) sql.NullFloat64 {
    if v == 0 {
        return sql.NullFloat64{}
    }
    return sql.NullFloat64{Float64: v, Valid: true}
}

func toTimePtr(t sql.NullTime) *time.Time {
    if !t.Valid {
        return nil
    }
    return &t.Time
}


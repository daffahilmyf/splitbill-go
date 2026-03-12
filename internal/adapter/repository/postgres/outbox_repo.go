package postgres

import (
    "context"
    "database/sql"
    "encoding/json"

    "github.com/daffahilmyf/split-bill-go/internal/app"
)

type OutboxRepo struct {
    db *sql.DB
}

func NewOutboxRepo(db *sql.DB) *OutboxRepo {
    return &OutboxRepo{db: db}
}

func (r *OutboxRepo) ListPending(ctx context.Context, limit int) ([]app.OutboxEvent, error) {
    rows, err := r.db.QueryContext(ctx,
        `SELECT id, event_type, payload, created_at
         FROM outbox
         WHERE status = 'pending'
         ORDER BY created_at ASC
         LIMIT $1`,
        limit,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    events := make([]app.OutboxEvent, 0, limit)
    for rows.Next() {
        var e app.OutboxEvent
        var payload []byte
        if err := rows.Scan(&e.ID, &e.EventType, &payload, &e.CreatedAt); err != nil {
            return nil, err
        }
        e.Payload = json.RawMessage(payload)
        events = append(events, e)
    }

    return events, rows.Err()
}

func (r *OutboxRepo) MarkSent(ctx context.Context, id string) error {
    _, err := r.db.ExecContext(ctx,
        `UPDATE outbox SET status = 'sent', sent_at = now() WHERE id = $1`,
        id,
    )
    return err
}

var _ app.OutboxRepository = (*OutboxRepo)(nil)

package postgres

import (
    "context"
    "database/sql"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
    "github.com/daffahilmyf/split-bill-go/internal/app"
)

type OutboxRepo struct {
    db *sql.DB
    q  *sqlc.Queries
}

func NewOutboxRepo(db *sql.DB) *OutboxRepo {
    return &OutboxRepo{db: db, q: sqlc.New(db)}
}

func (r *OutboxRepo) ListPending(ctx context.Context, limit int) ([]app.OutboxEvent, error) {
    rows, err := r.q.ListPendingOutbox(ctx, int32(limit))
    if err != nil {
        return nil, err
    }

    events := make([]app.OutboxEvent, 0, len(rows))
    for _, row := range rows {
        events = append(events, app.OutboxEvent{
            ID:        row.ID.String(),
            EventType: row.EventType,
            Payload:   row.Payload,
            CreatedAt: time.Now(),
        })
    }

    return events, nil
}

func (r *OutboxRepo) MarkSent(ctx context.Context, id string) error {
    oid, err := parseUUID(id)
    if err != nil {
        return err
    }
    return r.q.MarkOutboxSent(ctx, oid)
}

var _ app.OutboxRepository = (*OutboxRepo)(nil)

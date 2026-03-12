package service

import (
    "context"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/app"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
)

type OutboxRelay struct {
    Repo       app.OutboxRepository
    Queue      app.Queue
    PollEvery  time.Duration
    BatchSize  int
}

func NewOutboxRelay(repo app.OutboxRepository, queue app.Queue) *OutboxRelay {
    return &OutboxRelay{
        Repo:      repo,
        Queue:     queue,
        PollEvery: 2 * time.Second,
        BatchSize: 100,
    }
}

func (r *OutboxRelay) Run(ctx context.Context) {
    ticker := time.NewTicker(r.PollEvery)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            r.processBatch(ctx)
        }
    }
}

func (r *OutboxRelay) processBatch(ctx context.Context) {
    tracer := otel.Tracer("splitbill/outbox")
    ctx, span := tracer.Start(ctx, "outbox.process_batch")
    defer span.End()

    events, err := r.Repo.ListPending(ctx, r.BatchSize)
    if err != nil {
        span.RecordError(err)
        return
    }

    for _, evt := range events {
        _, evtSpan := tracer.Start(ctx, "outbox.publish")
        evtSpan.SetAttributes(
            attribute.String("event.type", evt.EventType),
            attribute.String("outbox.id", evt.ID),
        )
        if err := r.Queue.Publish(ctx, evt.EventType, evt.Payload); err != nil {
            evtSpan.RecordError(err)
            evtSpan.End()
            continue
        }
        _ = r.Repo.MarkSent(ctx, evt.ID)
        evtSpan.End()
    }
}

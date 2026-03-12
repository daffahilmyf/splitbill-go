package nats

import (
    "context"
    "fmt"

    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/nats-io/nats.go"
)

type Publisher struct {
    conn *nats.Conn
}

func NewPublisher(conn *nats.Conn) *Publisher {
    return &Publisher{conn: conn}
}

func (p *Publisher) Publish(_ context.Context, subject string, payload []byte) error {
    if err := p.conn.Publish(subject, payload); err != nil {
        return fmt.Errorf("publish: %w", err)
    }
    return nil
}

var _ app.Queue = (*Publisher)(nil)

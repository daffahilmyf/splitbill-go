package nats

import (
	"context"
	"fmt"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/nats-io/nats.go"
)

type JetStreamPublisher struct {
	js      nats.JetStreamContext
	subject string
}

func NewJetStreamPublisher(js nats.JetStreamContext, subject string) *JetStreamPublisher {
	return &JetStreamPublisher{js: js, subject: subject}
}

func (p *JetStreamPublisher) Publish(ctx context.Context, _ string, payload []byte) error {
	msg := nats.NewMsg(p.subject)
	msg.Data = payload
	msg.Header = buildHeaders(ctx)

	if _, err := p.js.PublishMsg(msg, nats.Context(ctx)); err != nil {
		return fmt.Errorf("publish: %w", err)
	}
	return nil
}

var _ app.Queue = (*JetStreamPublisher)(nil)

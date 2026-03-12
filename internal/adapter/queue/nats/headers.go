package nats

import (
	"context"

	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type HeaderCarrier nats.Header

func (c HeaderCarrier) Get(key string) string {
	return nats.Header(c).Get(key)
}

func (c HeaderCarrier) Set(key, value string) {
	nats.Header(c).Set(key, value)
}

func (c HeaderCarrier) Keys() []string {
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	return keys
}

func buildHeaders(ctx context.Context) nats.Header {
	if ctx == nil {
		return nil
	}

	hdr := nats.Header{}
	otel.GetTextMapPropagator().Inject(ctx, propagation.TextMapCarrier(HeaderCarrier(hdr)))

	if rid := logging.RequestIDFromContext(ctx); rid != "" {
		hdr.Set("x-request-id", rid)
	}

	if len(hdr) == 0 {
		return nil
	}
	return hdr
}

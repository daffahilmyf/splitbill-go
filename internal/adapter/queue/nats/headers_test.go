package nats

import (
	"context"
	"testing"

	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestBuildHeadersInjectsTraceAndRequestID(t *testing.T) {
	otel.SetTextMapPropagator(propagation.TraceContext{})

	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})

	ctx := trace.ContextWithSpanContext(context.Background(), sc)
	ctx = logging.WithRequestID(ctx, "req-123")

	hdr := buildHeaders(ctx)
	if hdr == nil {
		t.Fatal("expected headers")
	}

	if got := hdr.Get("x-request-id"); got != "req-123" {
		t.Fatalf("unexpected request id: %q", got)
	}

	if got := hdr.Get("traceparent"); got == "" {
		t.Fatal("expected traceparent header")
	}
}

package grpc

import (
	"context"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type metadataCarrier struct {
	md metadata.MD
}

func (c metadataCarrier) Get(key string) string {
	if vals := c.md.Get(key); len(vals) > 0 {
		return vals[0]
	}
	return ""
}

func (c metadataCarrier) Set(key, value string) {
	c.md.Set(key, value)
}

func (c metadataCarrier) Keys() []string {
	keys := make([]string, 0, len(c.md))
	for k := range c.md {
		keys = append(keys, k)
	}
	return keys
}

func loggingInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()

		requestID := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if vals := md.Get("x-request-id"); len(vals) > 0 {
				requestID = vals[0]
			}
		}

		spanCtx := trace.SpanContextFromContext(ctx)
		traceID := ""
		spanID := ""
		if spanCtx.IsValid() {
			traceID = spanCtx.TraceID().String()
			spanID = spanCtx.SpanID().String()
		}

		reqLogger := logger.With(
			zap.String("request_id", requestID),
			zap.String("trace_id", traceID),
			zap.String("span_id", spanID),
			zap.String("grpc.method", info.FullMethod),
		)

		ctx = logging.WithLogger(ctx, reqLogger)
		ctx = logging.WithRequestID(ctx, requestID)

		resp, err := handler(ctx, req)
		code := status.Code(err)

		fields := []zap.Field{
			zap.String("grpc.code", code.String()),
			zap.Duration("latency", time.Since(start)),
		}
		if err != nil {
			fields = append(fields, zap.String("error", logging.RedactPII(err.Error())))
		}

		switch code {
		case codes.OK:
			reqLogger.Info("grpc request", fields...)
		case codes.InvalidArgument, codes.NotFound, codes.Unauthenticated, codes.PermissionDenied, codes.FailedPrecondition, codes.Aborted, codes.AlreadyExists:
			reqLogger.Warn("grpc request", fields...)
		default:
			reqLogger.Error("grpc request", fields...)
		}

		return resp, err
	}
}

func ClientLoggingInterceptor(logger *zap.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		md := metadata.New(nil)
		if rid := logging.RequestIDFromContext(ctx); rid != "" {
			md.Set("x-request-id", rid)
		}
		otel.GetTextMapPropagator().Inject(ctx, propagation.TextMapCarrier(metadataCarrier{md: md}))
		for k, vals := range md {
			for _, v := range vals {
				ctx = metadata.AppendToOutgoingContext(ctx, k, v)
			}
		}

		respErr := invoker(ctx, method, req, reply, cc, opts...)
		code := status.Code(respErr)

		spanCtx := trace.SpanContextFromContext(ctx)
		traceID := ""
		spanID := ""
		if spanCtx.IsValid() {
			traceID = spanCtx.TraceID().String()
			spanID = spanCtx.SpanID().String()
		}

		fields := []zap.Field{
			zap.String("grpc.method", method),
			zap.String("grpc.code", code.String()),
			zap.Duration("latency", time.Since(start)),
			zap.String("trace_id", traceID),
			zap.String("span_id", spanID),
		}
		if respErr != nil {
			fields = append(fields, zap.String("error", logging.RedactPII(respErr.Error())))
		}

		switch code {
		case codes.OK:
			logger.Info("grpc client request", fields...)
		case codes.InvalidArgument, codes.NotFound, codes.Unauthenticated, codes.PermissionDenied, codes.FailedPrecondition, codes.Aborted, codes.AlreadyExists:
			logger.Warn("grpc client request", fields...)
		default:
			logger.Error("grpc client request", fields...)
		}

		return respErr
	}
}

package ops

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "google.golang.org/grpc"
)

func SignalContext() (context.Context, context.CancelFunc) {
    return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

func ShutdownHTTP(ctx context.Context, server *http.Server, timeout time.Duration) error {
    shutdownCtx, cancel := context.WithTimeout(ctx, timeout)
    defer cancel()

    return server.Shutdown(shutdownCtx)
}

func ShutdownGRPC(ctx context.Context, server *grpc.Server, timeout time.Duration) {
    done := make(chan struct{})
    go func() {
        server.GracefulStop()
        close(done)
    }()

    select {
    case <-done:
    case <-time.After(timeout):
        server.Stop()
    case <-ctx.Done():
        server.Stop()
    }
}

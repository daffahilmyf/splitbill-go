package ops

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "sync"
    "syscall"
    "time"

    "google.golang.org/grpc"
)

type Manager struct {
    timeout time.Duration
    mu      sync.Mutex
    hooks   []func(context.Context)
}

func NewManager(timeout time.Duration) *Manager {
    return &Manager{timeout: timeout}
}

func (m *Manager) Register(fn func(context.Context)) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.hooks = append(m.hooks, fn)
}

func (m *Manager) Run(ctx context.Context) {
    shutdownCtx, cancel := context.WithTimeout(ctx, m.timeout)
    defer cancel()

    m.mu.Lock()
    hooks := make([]func(context.Context), len(m.hooks))
    copy(hooks, m.hooks)
    m.mu.Unlock()

    for i := len(hooks) - 1; i >= 0; i-- {
        hooks[i](shutdownCtx)
    }
}

func SignalContext() (context.Context, context.CancelFunc) {
    return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

func ShutdownHTTP(server *http.Server) func(context.Context) {
    return func(ctx context.Context) {
        _ = server.Shutdown(ctx)
    }
}

func ShutdownGRPC(server *grpc.Server, timeout time.Duration) func(context.Context) {
    return func(ctx context.Context) {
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
}

func CloseFunc(fn func() error) func(context.Context) {
    return func(_ context.Context) {
        _ = fn()
    }
}

func CancelFunc(fn func()) func(context.Context) {
    return func(_ context.Context) {
        fn()
    }
}

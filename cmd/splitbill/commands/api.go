package commands

import (
    "context"
    "net"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    authadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/auth"
    grpcadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc"
    httpadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/http"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/notify/smtp"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    s3store "github.com/daffahilmyf/split-bill-go/internal/adapter/storage/s3"
    "github.com/daffahilmyf/split-bill-go/internal/app/service"
    "github.com/daffahilmyf/split-bill-go/internal/logging"
    "github.com/daffahilmyf/split-bill-go/internal/observability"
    "github.com/daffahilmyf/split-bill-go/internal/security"
    "github.com/gin-gonic/gin"
    "github.com/nats-io/nats.go"
    "github.com/spf13/cobra"
    "google.golang.org/grpc/health/grpc_health_v1"
)

var apiCmd = &cobra.Command{
    Use:   "api",
    Short: "Run the API server",
    RunE: func(cmd *cobra.Command, _ []string) error {
        cfg := Config()
        if err := cfg.ValidateAPI(); err != nil {
            return err
        }
        if cfg.Env != "development" {
            gin.SetMode(gin.ReleaseMode)
        }

        logger, err := logging.New(cfg, "splitbill-api")
        if err != nil {
            return err
        }
        defer logger.Sync()

        telemetryCfg := cfg.Telemetry
        telemetryCfg.ServiceName = "splitbill-api"
        shutdownTracing, err := observability.InitTracing(context.Background(), telemetryCfg)
        if err != nil {
            return err
        }
        defer shutdownTracing(context.Background())

        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        db, err := postgres.Open(ctx, cfg.Database.DSN)
        if err != nil {
            return err
        }
        defer db.Close()

        natsConn, err := nats.Connect(cfg.NATS.URL)
        if err != nil {
            return err
        }
        defer natsConn.Close()

        store, err := s3store.New(cfg.S3)
        if err != nil {
            return err
        }

        tokenManager, err := security.NewTokenManager(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath, cfg.JWT.Issuer, cfg.JWT.Audience, time.Duration(cfg.JWT.AccessTTLMin)*time.Minute)
        if err != nil {
            return err
        }

        users := postgres.NewUserRepo(db)
        tokens := postgres.NewTokenRepo(db)
        groups := postgres.NewGroupRepo(db)
        members := postgres.NewMembershipRepo(db)
        invites := postgres.NewInviteRepo(db)
        expenses := postgres.NewExpenseRepo(db)
        scans := postgres.NewScanRepo(db)

        notifier := smtp.New(cfg.SMTP)

        authSvc := service.NewAuthService(users, tokens, tokenManager)
        groupSvc := service.NewGroupService(groups, members, invites, notifier)
        expenseSvc := service.NewExpenseService(expenses)
        scanSvc := service.NewScanService(scans, store, nil, 5*1024*1024)

        readyCheck := func(ctx context.Context) error {
            pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
            defer cancel()
            if err := db.PingContext(pingCtx); err != nil {
                return err
            }
            if !natsConn.IsConnected() {
                return context.DeadlineExceeded
            }
            return nil
        }

        router := httpadapter.NewRouter(&httpadapter.Server{
            Auth:       authSvc,
            Groups:     groupSvc,
            Expense:    expenseSvc,
            Scans:      scanSvc,
            Logger:     logger,
            Verifier:   &authadapter.Verifier{Manager: tokenManager},
            ReadyCheck: readyCheck,
        })

        server := &http.Server{
            Addr:         cfg.Server.HTTPAddr,
            Handler:      router,
            ReadTimeout:  10 * time.Second,
            WriteTimeout: 10 * time.Second,
            IdleTimeout:  60 * time.Second,
        }

        grpcServer, healthServer := grpcadapter.NewServer(scanSvc, &authadapter.Verifier{Manager: tokenManager})
        grpcListener, err := net.Listen("tcp", cfg.Server.GRPCAddr)
        if err != nil {
            return err
        }

        go func() {
            _ = server.ListenAndServe()
        }()
        go func() {
            _ = grpcServer.Serve(grpcListener)
        }()

        stop := make(chan os.Signal, 1)
        signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
        <-stop

        shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer shutdownCancel()

        healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
        grpcServer.GracefulStop()
        _ = grpcListener.Close()

        return server.Shutdown(shutdownCtx)
    },
}

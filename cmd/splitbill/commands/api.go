package commands

import (
	"context"
	"net"
	"net/http"
	"time"

	authadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/auth"
	grpcadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/grpc"
	httpadapter "github.com/daffahilmyf/split-bill-go/internal/adapter/http"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/http/middleware"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/notify/noop"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/notify/smtp"
	"github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
	s3store "github.com/daffahilmyf/split-bill-go/internal/adapter/storage/s3"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/app/service"
	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"github.com/daffahilmyf/split-bill-go/internal/observability"
	"github.com/daffahilmyf/split-bill-go/internal/ops"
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

		natsConn, err := nats.Connect(cfg.NATS.URL)
		if err != nil {
			return err
		}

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

		var notifier app.Notifier
		if cfg.SMTP.Enabled {
			notifier = smtp.New(cfg.SMTP)
		} else {
			notifier = noop.New(logger, cfg.Env, cfg.SMTP.NoopLogLevel)
		}
		authSvc := service.NewAuthService(users, tokens, tokenManager)
		groupSvc := service.NewGroupService(groups, members, invites, users, notifier)
		expenseSvc := service.NewExpenseService(expenses, members)
		scanSvc := service.NewScanService(scans, store, nil, 5*1024*1024)

		idempotency := postgres.NewIdempotencyRepo(db)

		var authRateLimit gin.HandlerFunc
		var scanRateLimit gin.HandlerFunc
		if cfg.RateLimit.Enabled {
			authLimiter := middleware.NewRateLimiter(cfg.RateLimit.AuthRPS, cfg.RateLimit.AuthBurst)
			scanLimiter := middleware.NewRateLimiter(cfg.RateLimit.ScanRPS, cfg.RateLimit.ScanBurst)
			authRateLimit = authLimiter.Middleware(nil)
			scanRateLimit = scanLimiter.Middleware(middleware.RateLimitKeyUserOrIP)
		}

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
			Auth:          authSvc,
			Groups:        groupSvc,
			Expense:       expenseSvc,
			Scans:         scanSvc,
			Logger:        logger,
			Verifier:      &authadapter.Verifier{Manager: tokenManager},
			Idempotency:   idempotency,
			AuthRateLimit: authRateLimit,
			ScanRateLimit: scanRateLimit,
			ReadyCheck:    readyCheck,
		})

		server := &http.Server{
			Addr:         cfg.Server.HTTPAddr,
			Handler:      router,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		grpcServer, healthServer := grpcadapter.NewServer(scanSvc, &authadapter.Verifier{Manager: tokenManager}, logger)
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

		manager := ops.NewManager(30 * time.Second)
		manager.Register(ops.CloseFunc(db.Close))
		manager.Register(ops.CloseFunc(natsConn.Drain))
		manager.Register(ops.CancelFunc(func() { healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING) }))
		manager.Register(ops.ShutdownGRPC(grpcServer, 10*time.Second))
		manager.Register(ops.CancelFunc(func() { _ = grpcListener.Close() }))
		manager.Register(ops.ShutdownHTTP(server))

		signalCtx, stop := ops.SignalContext()
		defer stop()
		<-signalCtx.Done()

		manager.Run(context.Background())

		return nil
	},
}

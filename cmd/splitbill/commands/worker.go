package commands

import (
    "context"
    "encoding/json"
    "os"
    "os/signal"
    "syscall"
    "time"

    queue "github.com/daffahilmyf/split-bill-go/internal/adapter/queue/nats"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    s3store "github.com/daffahilmyf/split-bill-go/internal/adapter/storage/s3"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/webhook"
    "github.com/daffahilmyf/split-bill-go/internal/app/service"
    "github.com/daffahilmyf/split-bill-go/internal/logging"
    "github.com/daffahilmyf/split-bill-go/internal/observability"
    "github.com/daffahilmyf/split-bill-go/internal/ocr"
    "github.com/daffahilmyf/split-bill-go/internal/worker"
    "github.com/nats-io/nats.go"
    "github.com/spf13/cobra"
)

type scanEvent struct {
    ScanID string `json:"scan_id"`
}

var workerCmd = &cobra.Command{
    Use:   "worker",
    Short: "Run the background worker",
    RunE: func(cmd *cobra.Command, _ []string) error {
        cfg := Config()
        if err := cfg.ValidateWorker(); err != nil {
            return err
        }

        logger, err := logging.New(cfg, "splitbill-worker")
        if err != nil {
            return err
        }
        defer logger.Sync()

        telemetryCfg := cfg.Telemetry
        telemetryCfg.ServiceName = "splitbill-worker"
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

        scanRepo := postgres.NewScanRepo(db)
        outboxRepo := postgres.NewOutboxRepo(db)
        engine := &ocr.Engine{Language: cfg.OCR.Language}
        sender := webhook.NewSender(cfg.Webhook.Secret)

        scanWorker := &worker.ScanWorker{
            Repo:     scanRepo,
            Store:    store,
            Engine:   engine,
            Currency: "USD",
            Webhook:  sender,
        }

        relay := service.NewOutboxRelay(outboxRepo, queue.NewPublisher(natsConn))

        relayCtx, relayCancel := context.WithCancel(context.Background())
        go relay.Run(relayCtx)

        sub, err := natsConn.Subscribe("scan.ocr", func(msg *nats.Msg) {
            var evt scanEvent
            if err := json.Unmarshal(msg.Data, &evt); err != nil {
                return
            }
            _ = scanWorker.Process(context.Background(), evt.ScanID)
        })
        if err != nil {
            relayCancel()
            return err
        }
        defer sub.Unsubscribe()

        stop := make(chan os.Signal, 1)
        signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
        <-stop

        relayCancel()

        return nil
    },
}

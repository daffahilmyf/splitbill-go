package commands

import (
    "context"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    s3store "github.com/daffahilmyf/split-bill-go/internal/adapter/storage/s3"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/webhook"
    "github.com/daffahilmyf/split-bill-go/internal/logging"
    "github.com/daffahilmyf/split-bill-go/internal/ocr"
    "github.com/daffahilmyf/split-bill-go/internal/worker"
    "github.com/nats-io/nats.go"
    "github.com/spf13/cobra"
)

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
        engine := &ocr.Engine{Language: cfg.OCR.Language}
        sender := webhook.NewSender(cfg.Webhook.Secret)

        scanWorker := &worker.ScanWorker{
            Repo:     scanRepo,
            Store:    store,
            Engine:   engine,
            Currency: "USD",
            Webhook:  sender,
        }

        sub, err := natsConn.Subscribe("scan.ocr", func(msg *nats.Msg) {
            _ = scanWorker.Process(context.Background(), string(msg.Data))
        })
        if err != nil {
            return err
        }
        defer sub.Unsubscribe()

        stop := make(chan os.Signal, 1)
        signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
        <-stop

        return nil
    },
}

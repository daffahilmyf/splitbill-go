package commands

import (
    "context"
    "encoding/json"
    "time"

    queue "github.com/daffahilmyf/split-bill-go/internal/adapter/queue/nats"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    s3store "github.com/daffahilmyf/split-bill-go/internal/adapter/storage/s3"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/webhook"
    "github.com/daffahilmyf/split-bill-go/internal/app/service"
    "github.com/daffahilmyf/split-bill-go/internal/logging"
    "github.com/daffahilmyf/split-bill-go/internal/observability"
    "github.com/daffahilmyf/split-bill-go/internal/ocr"
    "github.com/daffahilmyf/split-bill-go/internal/ops"
    "github.com/daffahilmyf/split-bill-go/internal/worker"
    "github.com/nats-io/nats.go"
    "github.com/spf13/cobra"
    "go.uber.org/zap"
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

        natsConn, err := nats.Connect(cfg.NATS.URL)
        if err != nil {
            return err
        }

        js, err := natsConn.JetStream()
        if err != nil {
            return err
        }

        if _, err := js.AddStream(&nats.StreamConfig{
            Name:     cfg.NATS.Stream,
            Subjects: []string{"scan.ocr", cfg.NATS.DLQ},
            Storage:  nats.FileStorage,
        }); err != nil && err != nats.ErrStreamNameAlreadyInUse {
            return err
        }

        if _, err := js.AddConsumer(cfg.NATS.Stream, &nats.ConsumerConfig{
            Durable:       cfg.NATS.Consumer,
            AckPolicy:     nats.AckExplicitPolicy,
            MaxDeliver:    cfg.NATS.MaxDeliver,
            AckWait:       30 * time.Second,
            FilterSubject: "scan.ocr",
        }); err != nil && err != nats.ErrConsumerNameAlreadyInUse {
            return err
        }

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

        relay := service.NewOutboxRelay(outboxRepo, queue.NewJetStreamPublisher(js, "scan.ocr"))

        relayCtx, relayCancel := context.WithCancel(context.Background())
        go relay.Run(relayCtx)

        sub, err := js.PullSubscribe("scan.ocr", cfg.NATS.Consumer, nats.BindStream(cfg.NATS.Stream))
        if err != nil {
            relayCancel()
            return err
        }

        go func() {
            for {
                msgs, err := sub.Fetch(1, nats.MaxWait(2*time.Second))
                if err != nil {
                    if err == nats.ErrTimeout {
                        continue
                    }
                    logger.Warn("jetstream fetch failed", zap.Error(err))
                    continue
                }

                for _, msg := range msgs {
                    var evt scanEvent
                    if err := json.Unmarshal(msg.Data, &evt); err != nil {
                        _ = msg.Ack()
                        continue
                    }
                    if evt.ScanID == "" {
                        _ = msg.Ack()
                        continue
                    }

                    if err := scanWorker.Process(context.Background(), evt.ScanID); err != nil {
                        meta, _ := msg.Metadata()
                        if meta != nil && int(meta.NumDelivered) >= cfg.NATS.MaxDeliver {
                            _, _ = js.Publish(cfg.NATS.DLQ, msg.Data)
                            _ = msg.Ack()
                            logger.Warn("sent to dlq", zap.String("scan_id", evt.ScanID))
                            continue
                        }

                        _ = msg.NakWithDelay(5 * time.Second)
                        logger.Warn("scan processing failed", zap.String("scan_id", evt.ScanID), zap.Error(err))
                        continue
                    }
                    _ = msg.Ack()
                }
            }
        }()

        manager := ops.NewManager(30 * time.Second)
        manager.Register(ops.CancelFunc(relayCancel))
        manager.Register(ops.CloseFunc(db.Close))
        manager.Register(ops.CloseFunc(natsConn.Drain))

        signalCtx, stop := ops.SignalContext()
        defer stop()
        <-signalCtx.Done()

        manager.Run(context.Background())

        return nil
    },
}

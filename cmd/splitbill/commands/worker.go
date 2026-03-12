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
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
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

		logger.Info("worker starting")

		telemetryCfg := cfg.Telemetry
		telemetryCfg.ServiceName = "splitbill-worker"
		shutdownTracing, err := observability.InitTracing(context.Background(), telemetryCfg)
		if err != nil {
			return err
		}
		defer shutdownTracing(context.Background())

		tracer := otel.Tracer("splitbill/worker")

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

		logger.Info("nats connected", zap.String("url", cfg.NATS.URL))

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
		logger.Info("subscribed to scan.ocr", zap.String("stream", cfg.NATS.Stream), zap.String("consumer", cfg.NATS.Consumer))

		go func() {
			for {
				msgs, err := sub.Fetch(1, nats.MaxWait(2*time.Second))
				if err != nil {
					if err == nats.ErrTimeout {
						continue
					}
					logger.Warn("jetstream fetch failed", zap.String("error", logging.RedactPII(err.Error())))
					continue
				}

				for _, msg := range msgs {
					func() {
						var evt scanEvent
						if err := json.Unmarshal(msg.Data, &evt); err != nil {
							_ = msg.Ack()
							logger.Warn("scan event unmarshal failed", zap.String("error", logging.RedactPII(err.Error())))
							return
						}
						if evt.ScanID == "" {
							_ = msg.Ack()
							logger.Warn("scan event missing scan_id")
							return
						}

						baseCtx := context.Background()
						msgHeader := msg.Header
						if msgHeader == nil {
							msgHeader = nats.Header{}
						}
						if len(msgHeader) > 0 {
							baseCtx = otel.GetTextMapPropagator().Extract(baseCtx, propagation.TextMapCarrier(queue.HeaderCarrier(msgHeader)))
						}
						if rid := msgHeader.Get("x-request-id"); rid != "" {
							baseCtx = logging.WithRequestID(baseCtx, rid)
						}

						ctx, span := tracer.Start(baseCtx, "scan.process")
						span.SetAttributes(attribute.String("scan.id", evt.ScanID))
						defer span.End()

						spanCtx := trace.SpanContextFromContext(ctx)
						traceID := ""
						spanID := ""
						if spanCtx.IsValid() {
							traceID = spanCtx.TraceID().String()
							spanID = spanCtx.SpanID().String()
						}

						reqLogger := logger.With(
							zap.String("scan_id", evt.ScanID),
							zap.String("trace_id", traceID),
							zap.String("span_id", spanID),
						)
						if rid := logging.RequestIDFromContext(ctx); rid != "" {
							reqLogger = reqLogger.With(zap.String("request_id", rid))
						}

						if meta, err := msg.Metadata(); err == nil && meta != nil {
							reqLogger = reqLogger.With(
								zap.Uint64("nats.stream_seq", meta.Sequence.Stream),
								zap.Uint64("nats.consumer_seq", meta.Sequence.Consumer),
								zap.Uint64("nats.num_delivered", meta.NumDelivered),
							)
						}

						ctx = logging.WithLogger(ctx, reqLogger)

						if err := scanWorker.Process(ctx, evt.ScanID); err != nil {
							meta, _ := msg.Metadata()
							if meta != nil && int(meta.NumDelivered) >= cfg.NATS.MaxDeliver {
								_, _ = js.Publish(cfg.NATS.DLQ, msg.Data)
								_ = msg.Ack()
								reqLogger.Error("sent to dlq", zap.String("error", logging.RedactPII(err.Error())))
								return
							}

							_ = msg.NakWithDelay(5 * time.Second)
							reqLogger.Warn("scan processing failed", zap.String("error", logging.RedactPII(err.Error())))
							return
						}
						_ = msg.Ack()
						reqLogger.Info("scan processed")
					}()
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

		logger.Info("worker shutting down")

		manager.Run(context.Background())

		return nil
	},
}

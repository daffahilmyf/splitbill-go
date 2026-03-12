package integration

import (
    "context"
    "database/sql"
    "encoding/json"
    "testing"
    "time"

    queue "github.com/daffahilmyf/split-bill-go/internal/adapter/queue/nats"
    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    "github.com/daffahilmyf/split-bill-go/internal/app/service"
    "github.com/google/uuid"
    "github.com/nats-io/nats.go"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func startNATS(t *testing.T) (*nats.Conn, testcontainers.Container) {
    t.Helper()

    ctx := context.Background()
    req := testcontainers.ContainerRequest{
        Image:        "nats:2.10",
        ExposedPorts: []string{"4222/tcp"},
        WaitingFor:   wait.ForListeningPort("4222/tcp").WithStartupTimeout(60 * time.Second),
    }

    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        t.Fatalf("start nats: %v", err)
    }

    host, err := container.Host(ctx)
    if err != nil {
        t.Fatalf("nats host: %v", err)
    }
    port, err := container.MappedPort(ctx, "4222/tcp")
    if err != nil {
        t.Fatalf("nats port: %v", err)
    }

    nc, err := nats.Connect("nats://" + host + ":" + port.Port())
    if err != nil {
        t.Fatalf("connect nats: %v", err)
    }

    return nc, container
}

func insertOutboxEvent(t *testing.T, db *sql.DB, eventType string, payload []byte) {
    t.Helper()

    _, err := db.Exec(
        `INSERT INTO outbox (id, event_type, payload, status) VALUES ($1, $2, $3, $4)`,
        uuid.NewString(), eventType, payload, "pending",
    )
    if err != nil {
        t.Fatalf("insert outbox: %v", err)
    }
}

func TestOutboxRelayPublishes(t *testing.T) {
    db, pg := startPostgres(t)
    t.Cleanup(func() {
        _ = db.Close()
        _ = pg.Terminate(context.Background())
    })

    nc, natsContainer := startNATS(t)
    t.Cleanup(func() {
        nc.Close()
        _ = natsContainer.Terminate(context.Background())
    })

    payload, _ := json.Marshal(map[string]string{"scan_id": "abc"})
    insertOutboxEvent(t, db, "scan.ocr", payload)

    outboxRepo := postgres.NewOutboxRepo(db)
    relay := service.NewOutboxRelay(outboxRepo, queue.NewPublisher(nc))
    relay.PollEvery = 100 * time.Millisecond
    relay.BatchSize = 10

    msgCh := make(chan *nats.Msg, 1)
    sub, err := nc.SubscribeSync("scan.ocr")
    if err != nil {
        t.Fatalf("subscribe: %v", err)
    }
    _ = sub

    ctx, cancel := context.WithCancel(context.Background())
    go relay.Run(ctx)

    msg, err := sub.NextMsg(5 * time.Second)
    cancel()

    if err != nil {
        t.Fatalf("did not receive message: %v", err)
    }
    msgCh <- msg

    if len(msgCh) == 0 {
        t.Fatalf("expected message")
    }
}

package integration

import (
    "context"
    "database/sql"
    "fmt"
    "path/filepath"
    "testing"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
    "github.com/pressly/goose/v3"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func startPostgres(t *testing.T) (*sql.DB, testcontainers.Container) {
    t.Helper()

    ctx := context.Background()
    req := testcontainers.ContainerRequest{
        Image:        "postgres:15-alpine",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_PASSWORD": "password",
            "POSTGRES_USER":     "splitbill",
            "POSTGRES_DB":       "splitbill",
        },
        WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(60 * time.Second),
    }

    container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    if err != nil {
        t.Fatalf("start postgres: %v", err)
    }

    host, err := container.Host(ctx)
    if err != nil {
        t.Fatalf("postgres host: %v", err)
    }
    port, err := container.MappedPort(ctx, "5432/tcp")
    if err != nil {
        t.Fatalf("postgres port: %v", err)
    }

    dsn := fmt.Sprintf("postgres://splitbill:password@%s:%s/splitbill?sslmode=disable", host, port.Port())
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        t.Fatalf("open db: %v", err)
    }

    if err := db.Ping(); err != nil {
        t.Fatalf("ping db: %v", err)
    }

    if err := goose.SetDialect("postgres"); err != nil {
        t.Fatalf("set dialect: %v", err)
    }

    migrationsPath := filepath.Join("..", "..", "db", "migrations")
    if err := goose.Up(db, migrationsPath); err != nil {
        t.Fatalf("migrate: %v", err)
    }

    return db, container
}

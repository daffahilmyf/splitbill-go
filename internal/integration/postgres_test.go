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
        t.Skipf("start postgres: %v", err)
    }

    host, err := container.Host(ctx)
    if err != nil {
        t.Skipf("postgres host: %v", err)
    }
    port, err := container.MappedPort(ctx, "5432/tcp")
    if err != nil {
        t.Skipf("postgres port: %v", err)
    }

    dsn := fmt.Sprintf("postgres://splitbill:password@%s:%s/splitbill?sslmode=disable", host, port.Port())
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        t.Skipf("open db: %v", err)
    }

    if err := db.Ping(); err != nil {
        t.Skipf("ping db: %v", err)
    }

    if err := goose.SetDialect("postgres"); err != nil {
        t.Skipf("set dialect: %v", err)
    }

    migrationsPath := filepath.Join("..", "..", "db", "migrations")
    if err := goose.Up(db, migrationsPath); err != nil {
        t.Skipf("migrate: %v", err)
    }

    return db, container
}

package commands

import (
    "context"
    "time"

    "github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres"
    "github.com/pressly/goose/v3"
    "github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
    Use:   "migrate",
    Short: "Run database migrations",
    RunE: func(cmd *cobra.Command, _ []string) error {
        cfg := Config()
        if err := cfg.ValidateMigrate(); err != nil {
            return err
        }

        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        db, err := postgres.Open(ctx, cfg.Database.DSN)
        if err != nil {
            return err
        }
        defer db.Close()

        if err := goose.SetDialect("postgres"); err != nil {
            return err
        }

        return goose.Up(db, "db/migrations")
    },
}

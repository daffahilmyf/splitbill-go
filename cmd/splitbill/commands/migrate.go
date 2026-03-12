package commands

import "github.com/spf13/cobra"

var migrateCmd = &cobra.Command{
    Use:   "migrate",
    Short: "Run database migrations",
    RunE: func(cmd *cobra.Command, _ []string) error {
        _ = Config()
        return nil
    },
}

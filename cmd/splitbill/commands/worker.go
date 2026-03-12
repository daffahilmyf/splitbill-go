package commands

import "github.com/spf13/cobra"

var workerCmd = &cobra.Command{
    Use:   "worker",
    Short: "Run the background worker",
    RunE: func(cmd *cobra.Command, _ []string) error {
        _ = Config()
        return nil
    },
}

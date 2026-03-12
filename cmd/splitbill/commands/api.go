package commands

import "github.com/spf13/cobra"

var apiCmd = &cobra.Command{
    Use:   "api",
    Short: "Run the API server",
    RunE: func(cmd *cobra.Command, _ []string) error {
        _ = Config()
        return nil
    },
}

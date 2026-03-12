package commands

import (
    "fmt"
    "os"

    "github.com/daffahilmyf/split-bill-go/internal/config"
    "github.com/spf13/cobra"
)

var (
    cfgFile string
    cfg     *config.Config
)

var rootCmd = &cobra.Command{
    Use:   "splitbill",
    Short: "Splitbill backend CLI",
    PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
        loaded, err := config.Load(cfgFile)
        if err != nil {
            return err
        }
        cfg = loaded
        return nil
    },
}

func Execute() {
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func init() {
    rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (yaml)")
    rootCmd.AddCommand(apiCmd)
    rootCmd.AddCommand(workerCmd)
    rootCmd.AddCommand(migrateCmd)
    rootCmd.AddCommand(dlqCmd)
}

func Config() *config.Config {
    return cfg
}

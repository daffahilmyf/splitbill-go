package commands

import (
    "context"
    "fmt"
    "time"

    "github.com/nats-io/nats.go"
    "github.com/spf13/cobra"
)

var dlqCmd = &cobra.Command{
    Use:   "dlq",
    Short: "Dead-letter queue operations",
}

var dlqRedriveCmd = &cobra.Command{
    Use:   "redrive",
    Short: "Redrive messages from DLQ to target subject",
    RunE: func(cmd *cobra.Command, _ []string) error {
        cfg := Config()

        target, _ := cmd.Flags().GetString("target")
        subject, _ := cmd.Flags().GetString("subject")
        limit, _ := cmd.Flags().GetInt("limit")
        dryRun, _ := cmd.Flags().GetBool("dry-run")

        if subject == "" {
            subject = cfg.NATS.DLQ
        }
        if target == "" {
            target = "scan.ocr"
        }

        natsConn, err := nats.Connect(cfg.NATS.URL)
        if err != nil {
            return err
        }
        defer natsConn.Close()

        js, err := natsConn.JetStream()
        if err != nil {
            return err
        }

        if _, err := js.AddStream(&nats.StreamConfig{
            Name:     cfg.NATS.Stream,
            Subjects: []string{subject, target},
            Storage:  nats.FileStorage,
        }); err != nil && err != nats.ErrStreamNameAlreadyInUse {
            return err
        }

        sub, err := js.PullSubscribe(subject, "dlq-redrive", nats.BindStream(cfg.NATS.Stream))
        if err != nil {
            return err
        }

        ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
        defer cancel()

        redriven := 0
        for redriven < limit {
            msgs, err := sub.Fetch(1, nats.MaxWait(1*time.Second), nats.Context(ctx))
            if err != nil {
                if err == nats.ErrTimeout {
                    break
                }
                return err
            }
            for _, msg := range msgs {
                if !dryRun {
                    if _, err := js.Publish(target, msg.Data); err != nil {
                        return err
                    }
                }
                _ = msg.Ack()
                redriven++
            }
        }

        fmt.Printf("redriven %d messages from %s to %s\n", redriven, subject, target)
        return nil
    },
}

func init() {
    dlqRedriveCmd.Flags().String("subject", "", "DLQ subject (defaults to config nats.dlq)")
    dlqRedriveCmd.Flags().String("target", "scan.ocr", "target subject")
    dlqRedriveCmd.Flags().Int("limit", 100, "max messages to redrive")
    dlqRedriveCmd.Flags().Bool("dry-run", false, "ack without republishing")

    dlqCmd.AddCommand(dlqRedriveCmd)
}

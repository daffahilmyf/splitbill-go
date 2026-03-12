package smtp

import (
    "context"
    "fmt"
    "net/smtp"

    "github.com/daffahilmyf/split-bill-go/internal/app"
    "github.com/daffahilmyf/split-bill-go/internal/config"
    "github.com/daffahilmyf/split-bill-go/internal/domain"
)

type Notifier struct {
    host string
    port int
    user string
    pass string
    from string
}

func New(cfg config.SMTPConfig) *Notifier {
    return &Notifier{
        host: cfg.Host,
        port: cfg.Port,
        user: cfg.Username,
        pass: cfg.Password,
        from: cfg.From,
    }
}

func (n *Notifier) SendInvite(_ context.Context, invite *domain.Invite) error {
    if invite.Token == "" {
        return nil
    }

    subject := "You're invited to Splitbill"
    body := fmt.Sprintf("Use this invite token: %s", invite.Token)

    msg := []byte("To: " + invite.Email + "\r\n" +
        "Subject: " + subject + "\r\n" +
        "\r\n" +
        body + "\r\n")

    addr := fmt.Sprintf("%s:%d", n.host, n.port)
    auth := smtp.PlainAuth("", n.user, n.pass, n.host)

    return smtp.SendMail(addr, auth, n.from, []string{invite.Email}, msg)
}

func (n *Notifier) SendScanReady(_ context.Context, _ string) error {
    return nil
}

var _ app.Notifier = (*Notifier)(nil)

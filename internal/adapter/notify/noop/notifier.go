package noop

import (
	"context"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"go.uber.org/zap"
)

type Notifier struct {
	logger *zap.Logger
}

func New(logger *zap.Logger) *Notifier {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Notifier{logger: logger}
}

func (n *Notifier) SendInvite(ctx context.Context, invite *domain.Invite) error {
	if ctx == nil {
		ctx = context.TODO()
	}

	requestID := logging.RequestIDFromContext(ctx)
	n.logger.Info(
		"noop invite email",
		zap.String("invite_id", invite.ID),
		zap.String("email", invite.Email),
		zap.String("request_id", requestID),
	)
	return nil
}

func (n *Notifier) SendScanReady(ctx context.Context, scanID string) error {
	if ctx == nil {
		ctx = context.TODO()
	}

	requestID := logging.RequestIDFromContext(ctx)
	n.logger.Info(
		"noop scan ready email",
		zap.String("scan_id", scanID),
		zap.String("request_id", requestID),
	)
	return nil
}

var _ app.Notifier = (*Notifier)(nil)

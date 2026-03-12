package noop

import (
	"context"
	"strings"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/daffahilmyf/split-bill-go/internal/logging"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Notifier struct {
	logger *zap.Logger
	level  zapcore.Level
	env    string
}

func New(logger *zap.Logger, env, level string) *Notifier {
	if logger == nil {
		logger = zap.NewNop()
	}
	lvl := zapcore.InfoLevel
	if level != "" {
		if parsed, err := zapcore.ParseLevel(strings.ToLower(level)); err == nil {
			lvl = parsed
		}
	}
	return &Notifier{logger: logger, level: lvl, env: env}
}

func (n *Notifier) SendInvite(ctx context.Context, invite *domain.Invite) error {
	if invite == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.TODO()
	}

	requestID := logging.RequestIDFromContext(ctx)
	fields := []zap.Field{
		zap.String("invite_id", invite.ID),
		zap.String("email", invite.Email),
		zap.String("request_id", requestID),
	}
	if strings.EqualFold(n.env, "development") && invite.Token != "" {
		fields = append(fields, zap.String("invite_token", invite.Token))
	}

	if entry := n.logger.Check(n.level, "noop invite email"); entry != nil {
		entry.Write(fields...)
	}
	return nil
}

func (n *Notifier) SendScanReady(ctx context.Context, scanID string) error {
	if ctx == nil {
		ctx = context.TODO()
	}

	requestID := logging.RequestIDFromContext(ctx)
	if entry := n.logger.Check(n.level, "noop scan ready email"); entry != nil {
		entry.Write(
			zap.String("scan_id", scanID),
			zap.String("request_id", requestID),
		)
	}
	return nil
}

var _ app.Notifier = (*Notifier)(nil)

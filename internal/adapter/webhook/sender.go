package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type Sender struct {
	Secret string
	Client *http.Client
}

func NewSender(secret string) *Sender {
	transport := otelhttp.NewTransport(http.DefaultTransport)
	return &Sender{
		Secret: secret,
		Client: &http.Client{Timeout: 10 * time.Second, Transport: transport},
	}
}

func (s *Sender) Send(ctx context.Context, url string, payload []byte) error {
	if url == "" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if s.Secret != "" {
		sig := signPayload(s.Secret, payload)
		req.Header.Set("X-Signature", sig)
	}

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status: %d", resp.StatusCode)
	}

	return nil
}

func signPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

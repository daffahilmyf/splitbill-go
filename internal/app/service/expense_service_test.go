package service

import (
	"testing"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
)

func TestBuildSplitsEqualRemainder(t *testing.T) {
	splits, err := buildSplits("equal", 10, []string{"u1", "u2", "u3"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(splits) != 3 {
		t.Fatalf("expected 3 splits, got %d", len(splits))
	}
	amounts := []int64{splits[0].Amount.Amount, splits[1].Amount.Amount, splits[2].Amount.Amount}
	if amounts[0] != 4 || amounts[1] != 3 || amounts[2] != 3 {
		t.Fatalf("unexpected amounts: %v", amounts)
	}
}

func TestBuildSplitsCustomMismatch(t *testing.T) {
	splits, err := buildSplits("custom", 10, nil, []app.SplitInput{
		{UserID: "u1", AmountCents: 5},
		{UserID: "u2", AmountCents: 4},
	})
	if err != domain.ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput, got %v, splits=%v", err, splits)
	}
}

func TestValidateIncurredAtWindow(t *testing.T) {
	now := time.Now().UTC()

	if _, err := validateIncurredAt(now, 0); err != nil {
		t.Fatalf("expected nil error for zero input, got %v", err)
	}

	future := now.Add(10 * time.Minute).Unix()
	if _, err := validateIncurredAt(now, future); err != domain.ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput for future, got %v", err)
	}

	past := now.Add(-6 * 365 * 24 * time.Hour).Unix()
	if _, err := validateIncurredAt(now, past); err != domain.ErrInvalidInput {
		t.Fatalf("expected ErrInvalidInput for past, got %v", err)
	}
}

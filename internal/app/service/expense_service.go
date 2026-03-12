package service

import (
	"context"
	"strings"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

const (
	maxIncurredAtSkew = 5 * time.Minute
	maxIncurredAtAge  = 5 * 365 * 24 * time.Hour
)

type ExpenseService struct {
	Repo app.ExpenseRepository
}

func validateIncurredAt(now time.Time, input int64) (time.Time, error) {
	if input == 0 {
		return now.UTC(), nil
	}
	incurredAt := time.Unix(input, 0).UTC()
	if incurredAt.After(now.Add(maxIncurredAtSkew)) {
		return time.Time{}, domain.ErrInvalidInput
	}
	if incurredAt.Before(now.Add(-maxIncurredAtAge)) {
		return time.Time{}, domain.ErrInvalidInput
	}
	return incurredAt, nil
}

func NewExpenseService(repo app.ExpenseRepository) *ExpenseService {
	return &ExpenseService{Repo: repo}
}

func (s *ExpenseService) CreateExpense(ctx context.Context, userID string, input app.CreateExpenseInput) (*domain.Expense, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.create")
	defer span.End()

	now := time.Now().UTC()
	incurredAt, err := validateIncurredAt(now, input.IncurredAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	splitMode := strings.ToLower(strings.TrimSpace(input.SplitMode))
	if splitMode == "" {
		splitMode = "custom"
	}

	var splits []domain.Split
	switch splitMode {
	case "custom":
		if len(input.Splits) == 0 {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}

		totalSplits := int64(0)
		splits = make([]domain.Split, 0, len(input.Splits))
		for _, split := range input.Splits {
			totalSplits += split.AmountCents
			splits = append(splits, domain.Split{
				ID:        uuid.NewString(),
				ExpenseID: "",
				UserID:    split.UserID,
				Amount:    domain.Money{Amount: split.AmountCents},
			})
		}

		if totalSplits != input.AmountCents {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}
	case "equal":
		if len(input.Participants) == 0 {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}
		if input.AmountCents < int64(len(input.Participants)) {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}

		seen := make(map[string]struct{}, len(input.Participants))
		for _, id := range input.Participants {
			if _, ok := seen[id]; ok {
				recordSpanError(span, domain.ErrInvalidInput)
				return nil, domain.ErrInvalidInput
			}
			seen[id] = struct{}{}
		}

		base := input.AmountCents / int64(len(input.Participants))
		remainder := input.AmountCents % int64(len(input.Participants))

		splits = make([]domain.Split, 0, len(input.Participants))
		for i, userID := range input.Participants {
			amount := base
			if int64(i) < remainder {
				amount++
			}
			splits = append(splits, domain.Split{
				ID:        uuid.NewString(),
				ExpenseID: "",
				UserID:    userID,
				Amount:    domain.Money{Amount: amount},
			})
		}
	default:
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}

	expense := &domain.Expense{
		ID:          uuid.NewString(),
		GroupID:     input.GroupID,
		PaidByUser:  input.PaidByUser,
		Amount:      domain.Money{Amount: input.AmountCents},
		Description: input.Description,
		IncurredAt:  incurredAt,
		CreatedAt:   time.Now(),
		Splits:      splits,
	}

	for i := range expense.Splits {
		expense.Splits[i].ExpenseID = expense.ID
	}

	if err := s.Repo.Create(ctx, expense); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return expense, nil
}

func (s *ExpenseService) CreateItemizedExpense(ctx context.Context, userID string, input app.CreateItemizedExpenseInput) (*domain.Expense, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.create_itemized")
	defer span.End()

	incurredAt, err := validateIncurredAt(time.Now().UTC(), input.IncurredAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	if len(input.Items) == 0 {
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}

	splitTotals := make(map[string]int64)
	var total int64

	for _, item := range input.Items {
		if strings.TrimSpace(item.Name) == "" {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}
		if item.AmountCents <= 0 {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}
		if len(item.Participants) == 0 {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}

		seen := make(map[string]struct{}, len(item.Participants))
		for _, id := range item.Participants {
			if _, ok := seen[id]; ok {
				recordSpanError(span, domain.ErrInvalidInput)
				return nil, domain.ErrInvalidInput
			}
			seen[id] = struct{}{}
		}

		if item.AmountCents < int64(len(item.Participants)) {
			recordSpanError(span, domain.ErrInvalidInput)
			return nil, domain.ErrInvalidInput
		}

		base := item.AmountCents / int64(len(item.Participants))
		remainder := item.AmountCents % int64(len(item.Participants))
		for i, id := range item.Participants {
			amount := base
			if int64(i) < remainder {
				amount++
			}
			splitTotals[id] += amount
		}

		total += item.AmountCents
	}

	splits := make([]domain.Split, 0, len(splitTotals))
	for userID, amount := range splitTotals {
		splits = append(splits, domain.Split{
			ID:        uuid.NewString(),
			ExpenseID: "",
			UserID:    userID,
			Amount:    domain.Money{Amount: amount},
		})
	}

	expense := &domain.Expense{
		ID:          uuid.NewString(),
		GroupID:     input.GroupID,
		PaidByUser:  input.PaidByUser,
		Amount:      domain.Money{Amount: total},
		Description: input.Description,
		IncurredAt:  incurredAt,
		CreatedAt:   time.Now(),
		Splits:      splits,
	}

	for i := range expense.Splits {
		expense.Splits[i].ExpenseID = expense.ID
	}

	if err := s.Repo.Create(ctx, expense); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return expense, nil
}

func (s *ExpenseService) ListExpenses(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]domain.Expense, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.list")
	defer span.End()

	expenses, total, err := s.Repo.ListByGroup(ctx, groupID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return expenses, total, nil
}

func (s *ExpenseService) GetBalances(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]app.Balance, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.balances")
	defer span.End()

	balances, total, err := s.Repo.ListBalancesByGroup(ctx, groupID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return balances, total, nil
}

package service

import (
	"context"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

type ExpenseService struct {
	Repo app.ExpenseRepository
}

func NewExpenseService(repo app.ExpenseRepository) *ExpenseService {
	return &ExpenseService{Repo: repo}
}

func (s *ExpenseService) CreateExpense(ctx context.Context, userID string, input app.CreateExpenseInput) (*domain.Expense, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.create")
	defer span.End()

	totalSplits := int64(0)
	splits := make([]domain.Split, 0, len(input.Splits))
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

	expense := &domain.Expense{
		ID:          uuid.NewString(),
		GroupID:     input.GroupID,
		PaidByUser:  input.PaidByUser,
		Amount:      domain.Money{Amount: input.AmountCents},
		Description: input.Description,
		IncurredAt:  time.Unix(input.IncurredAt, 0).UTC(),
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

func (s *ExpenseService) ListExpenses(ctx context.Context, userID, groupID string) ([]domain.Expense, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.list")
	defer span.End()

	expenses, err := s.Repo.ListByGroup(ctx, groupID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return expenses, nil
}

func (s *ExpenseService) GetBalances(ctx context.Context, userID, groupID string) ([]app.Balance, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.balances")
	defer span.End()

	expenses, err := s.Repo.ListByGroup(ctx, groupID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	balances := map[string]int64{}

	for _, exp := range expenses {
		balances[exp.PaidByUser] += exp.Amount.Amount

		splits, err := s.Repo.ListSplitsByExpense(ctx, exp.ID)
		if err != nil {
			recordSpanError(span, err)
			return nil, err
		}
		for _, split := range splits {
			balances[split.UserID] -= split.Amount.Amount
		}
	}

	result := make([]app.Balance, 0, len(balances))
	for userID, amount := range balances {
		result = append(result, app.Balance{
			UserID: userID,
			Amount: domain.Money{Amount: amount},
		})
	}

	return result, nil
}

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

func buildSplits(splitMode string, amount int64, participants []string, inputSplits []app.SplitInput) ([]domain.Split, error) {
	switch splitMode {
	case "custom":
		if len(inputSplits) == 0 {
			return nil, domain.ErrInvalidInput
		}

		totalSplits := int64(0)
		splits := make([]domain.Split, 0, len(inputSplits))
		for _, split := range inputSplits {
			totalSplits += split.AmountCents
			splits = append(splits, domain.Split{
				ID:        uuid.NewString(),
				ExpenseID: "",
				UserID:    split.UserID,
				Amount:    domain.Money{Amount: split.AmountCents},
			})
		}

		if totalSplits != amount {
			return nil, domain.ErrInvalidInput
		}
		return splits, nil
	case "equal":
		if len(participants) == 0 {
			return nil, domain.ErrInvalidInput
		}
		if amount < int64(len(participants)) {
			return nil, domain.ErrInvalidInput
		}

		seen := make(map[string]struct{}, len(participants))
		for _, id := range participants {
			if _, ok := seen[id]; ok {
				return nil, domain.ErrInvalidInput
			}
			seen[id] = struct{}{}
		}

		base := amount / int64(len(participants))
		remainder := amount % int64(len(participants))

		splits := make([]domain.Split, 0, len(participants))
		for i, userID := range participants {
			partAmount := base
			if int64(i) < remainder {
				partAmount++
			}
			splits = append(splits, domain.Split{
				ID:        uuid.NewString(),
				ExpenseID: "",
				UserID:    userID,
				Amount:    domain.Money{Amount: partAmount},
			})
		}
		return splits, nil
	default:
		return nil, domain.ErrInvalidInput
	}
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

	splits, err := buildSplits(splitMode, input.AmountCents, input.Participants, input.Splits)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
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

func (s *ExpenseService) UpdateExpense(ctx context.Context, userID string, expenseID string, input app.CreateExpenseInput) (*domain.Expense, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.update")
	defer span.End()

	if _, err := uuid.Parse(expenseID); err != nil {
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}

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

	splits, err := buildSplits(splitMode, input.AmountCents, input.Participants, input.Splits)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	expense := &domain.Expense{
		ID:          expenseID,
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

	if err := s.Repo.Update(ctx, expense); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return expense, nil
}

func (s *ExpenseService) DeleteExpense(ctx context.Context, userID string, expenseID string) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.delete")
	defer span.End()

	if _, err := uuid.Parse(expenseID); err != nil {
		recordSpanError(span, domain.ErrInvalidInput)
		return domain.ErrInvalidInput
	}

	if err := s.Repo.Delete(ctx, expenseID); err != nil {
		recordSpanError(span, err)
		return err
	}

	return nil
}

func (s *ExpenseService) CreatePayment(ctx context.Context, userID string, input app.CreatePaymentInput) (*domain.Payment, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.create_payment")
	defer span.End()

	if input.AmountCents <= 0 {
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}
	if input.PayerID == input.PayeeID {
		recordSpanError(span, domain.ErrInvalidInput)
		return nil, domain.ErrInvalidInput
	}

	paidAt, err := validateIncurredAt(time.Now().UTC(), input.PaidAt)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	payment := &domain.Payment{
		ID:        uuid.NewString(),
		GroupID:   input.GroupID,
		PayerID:   input.PayerID,
		PayeeID:   input.PayeeID,
		Amount:    domain.Money{Amount: input.AmountCents},
		PaidAt:    paidAt,
		CreatedAt: time.Now(),
	}

	if err := s.Repo.CreatePayment(ctx, payment); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	return payment, nil
}

func (s *ExpenseService) ListPayments(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]domain.Payment, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.list_payments")
	defer span.End()

	payments, total, err := s.Repo.ListPaymentsByGroup(ctx, groupID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return payments, total, nil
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

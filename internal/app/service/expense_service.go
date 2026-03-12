package service

import (
	"context"
	"strings"
	"time"

	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

const (
	maxIncurredAtSkew = 5 * time.Minute
	maxIncurredAtAge  = 5 * 365 * 24 * time.Hour
)

type ExpenseService struct {
	Repo    app.ExpenseRepository
	Members app.MembershipRepository
}

func splitUserIDs(splits []domain.Split) []string {
	ids := make([]string, 0, len(splits))
	for _, s := range splits {
		ids = append(ids, s.UserID)
	}
	return ids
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

func (s *ExpenseService) validateGroupMembers(ctx context.Context, groupID string, userIDs ...string) error {
	members, err := s.Members.ListByGroupAll(ctx, groupID)
	if err != nil {
		return err
	}

	set := make(map[string]struct{}, len(members))
	for _, m := range members {
		set[m.UserID] = struct{}{}
	}

	for _, id := range userIDs {
		if _, ok := set[id]; !ok {
			return domain.ErrForbidden
		}
	}

	return nil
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

func NewExpenseService(repo app.ExpenseRepository, members app.MembershipRepository) *ExpenseService {
	return &ExpenseService{Repo: repo, Members: members}
}

func (s *ExpenseService) CreateExpense(ctx context.Context, userID string, input app.CreateExpenseInput) (*domain.Expense, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.create")
	span.SetAttributes(attribute.String("group.id", input.GroupID))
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

	if err := s.validateGroupMembers(ctx, input.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	if err := s.validateGroupMembers(ctx, input.GroupID, append([]string{input.PaidByUser}, splitUserIDs(splits)...)...); err != nil {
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
	span.SetAttributes(attribute.String("group.id", input.GroupID))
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

	if err := s.validateGroupMembers(ctx, input.GroupID, userID, input.PaidByUser); err != nil {
		recordSpanError(span, err)
		return nil, err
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

		if err := s.validateGroupMembers(ctx, input.GroupID, item.Participants...); err != nil {
			recordSpanError(span, err)
			return nil, err
		}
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
	span.SetAttributes(attribute.String("expense.id", expenseID), attribute.String("group.id", input.GroupID))
	defer span.End()

	existing, err := s.Repo.GetExpenseByID(ctx, expenseID)
	if err != nil {
		recordSpanError(span, err)
		return nil, err
	}
	if existing.GroupID != input.GroupID {
		return nil, domain.ErrForbidden
	}

	if err := s.validateGroupMembers(ctx, input.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, err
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

	if err := s.validateGroupMembers(ctx, input.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, err
	}

	if err := s.validateGroupMembers(ctx, input.GroupID, append([]string{input.PaidByUser}, splitUserIDs(splits)...)...); err != nil {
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
		CreatedAt:   existing.CreatedAt,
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
	span.SetAttributes(attribute.String("expense.id", expenseID))
	defer span.End()

	existing, err := s.Repo.GetExpenseByID(ctx, expenseID)
	if err != nil {
		recordSpanError(span, err)
		return err
	}

	if err := s.validateGroupMembers(ctx, existing.GroupID, userID); err != nil {
		recordSpanError(span, err)
		return err
	}

	if err := s.Repo.Delete(ctx, expenseID); err != nil {
		recordSpanError(span, err)
		return err
	}

	return nil
}

func (s *ExpenseService) CreatePayment(ctx context.Context, userID string, input app.CreatePaymentInput) (*domain.Payment, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.create_payment")
	span.SetAttributes(attribute.String("group.id", input.GroupID), attribute.String("payer.id", input.PayerID), attribute.String("payee.id", input.PayeeID))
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

	if err := s.validateGroupMembers(ctx, input.GroupID, userID, input.PayerID, input.PayeeID); err != nil {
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

func (s *ExpenseService) DeletePayment(ctx context.Context, userID, groupID, paymentID string) error {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.delete_payment")
	span.SetAttributes(attribute.String("payment.id", paymentID), attribute.String("group.id", groupID))
	defer span.End()

	payment, err := s.Repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		recordSpanError(span, err)
		return err
	}
	if payment.GroupID != groupID {
		return domain.ErrForbidden
	}

	if err := s.validateGroupMembers(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return err
	}

	if err := s.Repo.DeletePayment(ctx, paymentID); err != nil {
		recordSpanError(span, err)
		return err
	}

	return nil
}

func (s *ExpenseService) ListPayments(ctx context.Context, userID, groupID string, pagination app.Pagination) ([]domain.Payment, int, error) {
	ctx, span := otel.Tracer("splitbill/service").Start(ctx, "expense.list_payments")
	defer span.End()
	if err := s.validateGroupMembers(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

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
	if err := s.validateGroupMembers(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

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
	if err := s.validateGroupMembers(ctx, groupID, userID); err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	balances, total, err := s.Repo.ListBalancesByGroup(ctx, groupID, pagination)
	if err != nil {
		recordSpanError(span, err)
		return nil, 0, err
	}

	return balances, total, nil
}

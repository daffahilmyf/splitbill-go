package postgres

import (
	"context"
	"database/sql"

	"github.com/daffahilmyf/split-bill-go/internal/adapter/repository/postgres/sqlc"
	"github.com/daffahilmyf/split-bill-go/internal/app"
	"github.com/daffahilmyf/split-bill-go/internal/domain"
	"github.com/google/uuid"
)

type ExpenseRepo struct {
	db *sql.DB
	q  *sqlc.Queries
}

func NewExpenseRepo(db *sql.DB) *ExpenseRepo {
	return &ExpenseRepo{db: db, q: sqlc.New(db)}
}

func (r *ExpenseRepo) Create(ctx context.Context, expense *domain.Expense) error {
	id, err := uuid.Parse(expense.ID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	gid, err := uuid.Parse(expense.GroupID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	paidBy, err := uuid.Parse(expense.PaidByUser)
	if err != nil {
		return domain.ErrInvalidInput
	}

	if err := r.q.CreateExpense(ctx, sqlc.CreateExpenseParams{
		ID:          id,
		GroupID:     gid,
		PaidByUser:  paidBy,
		AmountCents: expense.Amount.Amount,
		Description: expense.Description,
		IncurredAt:  expense.IncurredAt,
	}); err != nil {
		return err
	}

	for _, split := range expense.Splits {
		splitID, err := uuid.Parse(split.ID)
		if err != nil {
			return domain.ErrInvalidInput
		}
		expID, err := uuid.Parse(split.ExpenseID)
		if err != nil {
			return domain.ErrInvalidInput
		}
		userID, err := uuid.Parse(split.UserID)
		if err != nil {
			return domain.ErrInvalidInput
		}

		if err := r.q.CreateExpenseSplit(ctx, sqlc.CreateExpenseSplitParams{
			ID:          splitID,
			ExpenseID:   expID,
			UserID:      userID,
			AmountCents: split.Amount.Amount,
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *ExpenseRepo) Update(ctx context.Context, expense *domain.Expense) error {
	id, err := uuid.Parse(expense.ID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	paidBy, err := uuid.Parse(expense.PaidByUser)
	if err != nil {
		return domain.ErrInvalidInput
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	qtx := r.q.WithTx(tx)

	if err := qtx.UpdateExpense(ctx, sqlc.UpdateExpenseParams{
		ID:          id,
		PaidByUser:  paidBy,
		AmountCents: expense.Amount.Amount,
		Description: expense.Description,
		IncurredAt:  expense.IncurredAt,
	}); err != nil {
		return err
	}

	if err := qtx.DeleteExpenseSplitsByExpense(ctx, id); err != nil {
		return err
	}

	for _, split := range expense.Splits {
		splitID, err := uuid.Parse(split.ID)
		if err != nil {
			return domain.ErrInvalidInput
		}
		userID, err := uuid.Parse(split.UserID)
		if err != nil {
			return domain.ErrInvalidInput
		}

		if err := qtx.CreateExpenseSplit(ctx, sqlc.CreateExpenseSplitParams{
			ID:          splitID,
			ExpenseID:   id,
			UserID:      userID,
			AmountCents: split.Amount.Amount,
		}); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *ExpenseRepo) Delete(ctx context.Context, expenseID string) error {
	id, err := uuid.Parse(expenseID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	qtx := r.q.WithTx(tx)

	if err := qtx.DeleteExpenseSplitsByExpense(ctx, id); err != nil {
		return err
	}

	if err := qtx.DeleteExpense(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
func (r *ExpenseRepo) ListByGroup(ctx context.Context, groupID string, pagination app.Pagination) ([]domain.Expense, int, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountExpensesByGroup(ctx, gid)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListExpensesByGroupPaginated(ctx, sqlc.ListExpensesByGroupPaginatedParams{
		GroupID: gid,
		Limit:   int32(pagination.Limit),
		Offset:  int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	expenses := make([]domain.Expense, 0, len(rows))
	for _, row := range rows {
		expenses = append(expenses, domain.Expense{
			ID:          row.ID.String(),
			GroupID:     row.GroupID.String(),
			PaidByUser:  row.PaidByUser.String(),
			Amount:      domain.Money{Amount: row.AmountCents},
			Description: row.Description,
			IncurredAt:  row.IncurredAt,
			CreatedAt:   row.CreatedAt,
		})
	}

	return expenses, int(total), nil
}

func (r *ExpenseRepo) ListByGroupAll(ctx context.Context, groupID string) ([]domain.Expense, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	rows, err := r.q.ListExpensesByGroup(ctx, gid)
	if err != nil {
		return nil, err
	}

	expenses := make([]domain.Expense, 0, len(rows))
	for _, row := range rows {
		expenses = append(expenses, domain.Expense{
			ID:          row.ID.String(),
			GroupID:     row.GroupID.String(),
			PaidByUser:  row.PaidByUser.String(),
			Amount:      domain.Money{Amount: row.AmountCents},
			Description: row.Description,
			IncurredAt:  row.IncurredAt,
			CreatedAt:   row.CreatedAt,
		})
	}

	return expenses, nil
}

func (r *ExpenseRepo) ListBalancesByGroup(ctx context.Context, groupID string, pagination app.Pagination) ([]app.Balance, int, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountBalancesByGroup(ctx, gid)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListBalancesByGroupPaginated(ctx, sqlc.ListBalancesByGroupPaginatedParams{
		GroupID: gid,
		Limit:   int32(pagination.Limit),
		Offset:  int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	balances := make([]app.Balance, 0, len(rows))
	for _, row := range rows {
		balances = append(balances, app.Balance{
			UserID: row.UserID.String(),
			Amount: domain.Money{Amount: int64(row.BalanceCents)},
		})
	}

	return balances, int(total), nil
}

func (r *ExpenseRepo) GetPaymentByID(ctx context.Context, paymentID string) (*domain.Payment, error) {
	id, err := uuid.Parse(paymentID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.GetPaymentByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &domain.Payment{
		ID:        row.ID.String(),
		GroupID:   row.GroupID.String(),
		PayerID:   row.PayerID.String(),
		PayeeID:   row.PayeeID.String(),
		Amount:    domain.Money{Amount: row.AmountCents},
		PaidAt:    row.PaidAt,
		CreatedAt: row.CreatedAt,
	}, nil
}

func (r *ExpenseRepo) DeletePayment(ctx context.Context, paymentID string) error {
	id, err := uuid.Parse(paymentID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.DeletePayment(ctx, id)
}

func (r *ExpenseRepo) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	id, err := uuid.Parse(payment.ID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	gid, err := uuid.Parse(payment.GroupID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	payerID, err := uuid.Parse(payment.PayerID)
	if err != nil {
		return domain.ErrInvalidInput
	}
	payeeID, err := uuid.Parse(payment.PayeeID)
	if err != nil {
		return domain.ErrInvalidInput
	}

	return r.q.CreatePayment(ctx, sqlc.CreatePaymentParams{
		ID:          id,
		GroupID:     gid,
		PayerID:     payerID,
		PayeeID:     payeeID,
		AmountCents: payment.Amount.Amount,
		PaidAt:      payment.PaidAt,
	})
}

func (r *ExpenseRepo) ListPaymentsByGroup(ctx context.Context, groupID string, pagination app.Pagination) ([]domain.Payment, int, error) {
	gid, err := uuid.Parse(groupID)
	if err != nil {
		return nil, 0, domain.ErrInvalidInput
	}

	total, err := r.q.CountPaymentsByGroup(ctx, gid)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.q.ListPaymentsByGroupPaginated(ctx, sqlc.ListPaymentsByGroupPaginatedParams{
		GroupID: gid,
		Limit:   int32(pagination.Limit),
		Offset:  int32(pagination.Offset),
	})
	if err != nil {
		return nil, 0, err
	}

	payments := make([]domain.Payment, 0, len(rows))
	for _, row := range rows {
		payments = append(payments, domain.Payment{
			ID:        row.ID.String(),
			GroupID:   row.GroupID.String(),
			PayerID:   row.PayerID.String(),
			PayeeID:   row.PayeeID.String(),
			Amount:    domain.Money{Amount: row.AmountCents},
			PaidAt:    row.PaidAt,
			CreatedAt: row.CreatedAt,
		})
	}

	return payments, int(total), nil
}

func (r *ExpenseRepo) GetExpenseByID(ctx context.Context, expenseID string) (*domain.Expense, error) {
	id, err := uuid.Parse(expenseID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	row, err := r.q.GetExpenseByID(ctx, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	return &domain.Expense{
		ID:          row.ID.String(),
		GroupID:     row.GroupID.String(),
		PaidByUser:  row.PaidByUser.String(),
		Amount:      domain.Money{Amount: row.AmountCents},
		Description: row.Description,
		IncurredAt:  row.IncurredAt,
		CreatedAt:   row.CreatedAt,
	}, nil
}

func (r *ExpenseRepo) ListSplitsByExpense(ctx context.Context, expenseID string) ([]domain.Split, error) {
	eid, err := uuid.Parse(expenseID)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}

	rows, err := r.q.ListExpenseSplits(ctx, eid)
	if err != nil {
		return nil, err
	}

	splits := make([]domain.Split, 0, len(rows))
	for _, row := range rows {
		splits = append(splits, domain.Split{
			ID:        row.ID.String(),
			ExpenseID: row.ExpenseID.String(),
			UserID:    row.UserID.String(),
			Amount:    domain.Money{Amount: row.AmountCents},
		})
	}

	return splits, nil
}

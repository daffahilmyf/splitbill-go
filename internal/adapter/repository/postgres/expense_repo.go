package postgres

import (
    "context"
    "database/sql"

    "github.com/daffahilmyf/split-bill-go/internal/domain"
)

type ExpenseRepo struct {
    db *sql.DB
}

func NewExpenseRepo(db *sql.DB) *ExpenseRepo {
    return &ExpenseRepo{db: db}
}

func (r *ExpenseRepo) Create(ctx context.Context, expense *domain.Expense) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO expenses (id, group_id, paid_by_user, amount_cents, description, incurred_at) VALUES ($1, $2, $3, $4, $5, $6)`,
        expense.ID, expense.GroupID, expense.PaidByUser, expense.Amount.Amount, expense.Description, expense.IncurredAt,
    )
    if err != nil {
        return err
    }

    for _, split := range expense.Splits {
        if _, err := r.db.ExecContext(ctx,
            `INSERT INTO expense_splits (id, expense_id, user_id, amount_cents) VALUES ($1, $2, $3, $4)`,
            split.ID, split.ExpenseID, split.UserID, split.Amount.Amount,
        ); err != nil {
            return err
        }
    }

    return nil
}

func (r *ExpenseRepo) ListByGroup(ctx context.Context, groupID string) ([]domain.Expense, error) {
    rows, err := r.db.QueryContext(ctx,
        `SELECT id, group_id, paid_by_user, amount_cents, description, incurred_at, created_at FROM expenses WHERE group_id = $1 ORDER BY incurred_at DESC`,
        groupID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var expenses []domain.Expense
    for rows.Next() {
        var e domain.Expense
        var amount int64
        if err := rows.Scan(&e.ID, &e.GroupID, &e.PaidByUser, &amount, &e.Description, &e.IncurredAt, &e.CreatedAt); err != nil {
            return nil, err
        }
        e.Amount = domain.Money{Amount: amount}
        expenses = append(expenses, e)
    }
    return expenses, rows.Err()
}

func (r *ExpenseRepo) ListSplitsByExpense(ctx context.Context, expenseID string) ([]domain.Split, error) {
    rows, err := r.db.QueryContext(ctx,
        `SELECT id, expense_id, user_id, amount_cents FROM expense_splits WHERE expense_id = $1`,
        expenseID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var splits []domain.Split
    for rows.Next() {
        var s domain.Split
        var amount int64
        if err := rows.Scan(&s.ID, &s.ExpenseID, &s.UserID, &amount); err != nil {
            return nil, err
        }
        s.Amount = domain.Money{Amount: amount}
        splits = append(splits, s)
    }
    return splits, rows.Err()
}

-- name: CreateExpense :exec
INSERT INTO expenses (id, group_id, paid_by_user, amount_cents, description, incurred_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CountExpensesByGroup :one
SELECT COUNT(*)
FROM expenses
WHERE group_id = $1;

-- name: ListExpensesByGroup :many
SELECT id, group_id, paid_by_user, amount_cents, description, incurred_at, created_at
FROM expenses
WHERE group_id = $1
ORDER BY incurred_at DESC;

-- name: ListExpensesByGroupPaginated :many
SELECT id, group_id, paid_by_user, amount_cents, description, incurred_at, created_at
FROM expenses
WHERE group_id = $1
ORDER BY incurred_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateExpenseSplit :exec
INSERT INTO expense_splits (id, expense_id, user_id, amount_cents)
VALUES ($1, $2, $3, $4);

-- name: ListExpenseSplits :many
SELECT id, expense_id, user_id, amount_cents
FROM expense_splits
WHERE expense_id = $1;

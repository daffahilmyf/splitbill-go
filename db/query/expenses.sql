-- name: CreateExpense :exec
INSERT INTO expenses (id, group_id, paid_by_user, amount_cents, description, incurred_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CountExpensesByGroup :one
SELECT COUNT(*)
FROM expenses
WHERE expenses.group_id = $1;

-- name: ListExpensesByGroup :many
SELECT id, group_id, paid_by_user, amount_cents, description, incurred_at, created_at
FROM expenses
WHERE expenses.group_id = $1
ORDER BY incurred_at DESC;

-- name: ListExpensesByGroupPaginated :many
SELECT id, group_id, paid_by_user, amount_cents, description, incurred_at, created_at
FROM expenses
WHERE expenses.group_id = $1
ORDER BY incurred_at DESC
LIMIT $2 OFFSET $3;

-- name: CountBalancesByGroup :one
SELECT COUNT(*)
FROM group_members
WHERE group_members.group_id = $1;

-- name: ListBalancesByGroupPaginated :many
WITH paid AS (
    SELECT paid_by_user AS user_id, SUM(amount_cents) AS paid_cents
    FROM expenses
    WHERE expenses.group_id = $1
    GROUP BY paid_by_user
),
owed AS (
    SELECT es.user_id, SUM(es.amount_cents) AS owed_cents
    FROM expense_splits es
    JOIN expenses e ON e.id = es.expense_id
    WHERE e.group_id = $1
    GROUP BY es.user_id
),
members AS (
    SELECT user_id
    FROM group_members
    WHERE group_members.group_id = $1
)
SELECT m.user_id,
       COALESCE(p.paid_cents, 0) - COALESCE(o.owed_cents, 0) AS balance_cents
FROM members m
LEFT JOIN paid p ON p.user_id = m.user_id
LEFT JOIN owed o ON o.user_id = m.user_id
ORDER BY m.user_id ASC
LIMIT $2 OFFSET $3;

-- name: CreateExpenseSplit :exec
INSERT INTO expense_splits (id, expense_id, user_id, amount_cents)
VALUES ($1, $2, $3, $4);

-- name: ListExpenseSplits :many
SELECT id, expense_id, user_id, amount_cents
FROM expense_splits
WHERE expense_id = $1;

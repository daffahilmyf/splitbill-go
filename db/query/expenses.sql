-- name: CreateExpense :exec
INSERT INTO expenses (id, group_id, paid_by_user, amount_cents, description, incurred_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: UpdateExpense :exec
UPDATE expenses
SET paid_by_user = $2,
    amount_cents = $3,
    description = $4,
    incurred_at = $5
WHERE id = $1;

-- name: DeleteExpenseSplitsByExpense :exec
DELETE FROM expense_splits
WHERE expense_id = $1;

-- name: DeleteExpense :exec
DELETE FROM expenses
WHERE id = $1;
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
payments_sent AS (
    SELECT payer_id AS user_id, SUM(amount_cents) AS sent_cents
    FROM payments
    WHERE group_id = $1
    GROUP BY payer_id
),
payments_received AS (
    SELECT payee_id AS user_id, SUM(amount_cents) AS received_cents
    FROM payments
    WHERE group_id = $1
    GROUP BY payee_id
),
members AS (
    SELECT user_id
    FROM group_members
    WHERE group_members.group_id = $1
)
SELECT m.user_id,
       COALESCE(p.paid_cents, 0)
       - COALESCE(o.owed_cents, 0)
       - COALESCE(ps.sent_cents, 0)
       + COALESCE(pr.received_cents, 0) AS balance_cents
FROM members m
LEFT JOIN paid p ON p.user_id = m.user_id
LEFT JOIN owed o ON o.user_id = m.user_id
LEFT JOIN payments_sent ps ON ps.user_id = m.user_id
LEFT JOIN payments_received pr ON pr.user_id = m.user_id
ORDER BY m.user_id ASC
LIMIT $2 OFFSET $3;

-- name: CreateExpenseSplit :exec
INSERT INTO expense_splits (id, expense_id, user_id, amount_cents)
VALUES ($1, $2, $3, $4);

-- name: ListExpenseSplits :many
SELECT id, expense_id, user_id, amount_cents
FROM expense_splits
WHERE expense_id = $1;

-- name: CreatePayment :exec
INSERT INTO payments (id, group_id, payer_id, payee_id, amount_cents, paid_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CountPaymentsByGroup :one
SELECT COUNT(*)
FROM payments
WHERE group_id = $1;

-- name: ListPaymentsByGroupPaginated :many
SELECT id, group_id, payer_id, payee_id, amount_cents, paid_at, created_at
FROM payments
WHERE group_id = $1
ORDER BY paid_at DESC
LIMIT $2 OFFSET $3;




-- name: GetExpenseByID :one
SELECT id, group_id, paid_by_user, amount_cents, description, incurred_at, created_at
FROM expenses
WHERE id = $1;

-- name: GetPaymentByID :one
SELECT id, group_id, payer_id, payee_id, amount_cents, paid_at, created_at
FROM payments
WHERE id = $1;

-- name: DeletePayment :exec
DELETE FROM payments
WHERE id = $1;


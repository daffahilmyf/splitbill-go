package domain

import "time"

type Expense struct {
    ID          string
    GroupID     string
    PaidByUser  string
    Amount      Money
    Description string
    IncurredAt  time.Time
    CreatedAt   time.Time
    Splits      []Split
}

type Split struct {
    ID        string
    ExpenseID string
    UserID    string
    Amount    Money
}

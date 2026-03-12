package domain

type Money struct {
    Amount   int64
    Currency string
}

func (m Money) IsNegative() bool {
    return m.Amount < 0
}

func (m Money) Add(other Money) Money {
    return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}
}

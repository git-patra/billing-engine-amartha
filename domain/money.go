package domain

// Money represents a monetary amount in the smallest currency unit (IDR 1).
// Using int64 avoids floating-point precision issues in financial calculations.
type Money int64

func NewMoney(amount int64) Money {
	return Money(amount)
}

func (m Money) Int64() int64 {
	return int64(m)
}

func (m Money) Add(other Money) Money {
	return m + other
}

func (m Money) Sub(other Money) Money {
	return m - other
}

func (m Money) Multiply(factor int64) Money {
	return Money(int64(m) * factor)
}

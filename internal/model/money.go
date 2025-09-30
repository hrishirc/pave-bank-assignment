package model

import (
	"pave-bank-assignment/internal/constants"

	"errors"
	"fmt"
)

// Currency represents supported currency types
type Currency string

// Money represents a monetary amount in smallest currency units
// For USD: 1.50 USD = 150 cents
// For GEL: 1.50 GEL = 150 tetri
type Money struct {
	Amount   int64    `json:"amount"`
	Currency Currency `json:"currency"`
}

// NewMoney creates a new Money instance with validation
func NewMoney(amount int64, currency Currency) (*Money, error) {
	if amount < 0 {
		return nil, errors.New("amount cannot be negative")
	}
	if currency != constants.CurrencyGEL && currency != constants.CurrencyUSD {
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}
	return &Money{
		Amount:   amount,
		Currency: currency,
	}, nil
}

// NewMoneyFromFloat creates Money from float value (with precision loss warning)
func NewMoneyFromFloat(amount float64, currency Currency) (*Money, error) {
	if amount < 0 {
		return nil, errors.New("amount cannot be negative")
	}
	if currency != constants.CurrencyGEL && currency != constants.CurrencyUSD {
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}

	// Convert to smallest currency unit
	intAmount := int64(amount * 100)
	return &Money{
		Amount:   intAmount,
		Currency: currency,
	}, nil
}

// ToFloat converts Money to float representation
func (m *Money) ToFloat() float64 {
	return float64(m.Amount) / 100.0
}

// String provides human-readable representation
func (m *Money) String() string {
	return fmt.Sprintf("%.2f %s", m.ToFloat(), m.Currency)
}

// Add adds two Money values (must be same currency)
func (m *Money) Add(other *Money) error {
	if m.Currency != other.Currency {
		return errors.New("cannot add money of different currencies")
	}
	m.Amount += other.Amount
	return nil
}

// Subtract subtracts Money value (must be same currency)
func (m *Money) Subtract(other *Money) error {
	if m.Currency != other.Currency {
		return errors.New("cannot subtract money of different currencies")
	}
	if m.Amount < other.Amount {
		return errors.New("result would be negative")
	}
	m.Amount -= other.Amount
	return nil
}

// Multiply multiplies Money by an integer factor
func (m *Money) Multiply(factor int64) {
	m.Amount *= factor
}

// Divide divides Money by an integer divisor
func (m *Money) Divide(divisor int64) error {
	if divisor == 0 {
		return errors.New("division by zero")
	}
	if m.Amount%divisor != 0 {
		return errors.New("division would result in fractional amount")
	}
	m.Amount /= divisor
	return nil
}

// IsZero checks if amount is zero
func (m *Money) IsZero() bool {
	return m.Amount == 0
}

// IsPositive checks if amount is positive
func (m *Money) IsPositive() bool {
	return m.Amount > 0
}

// Equal checks if two Money values are equal (same amount and currency)
func (m *Money) Equal(other *Money) bool {
	return m.Amount == other.Amount && m.Currency == other.Currency
}

// Validate checks if Money is valid
func (m *Money) Validate() error {
	if m.Amount < 0 {
		return errors.New("amount cannot be negative")
	}
	if m.Currency != constants.CurrencyGEL && m.Currency != constants.CurrencyUSD {
		return fmt.Errorf("unsupported currency: %s", m.Currency)
	}
	return nil
}

package model

import (
	"pave-bank-assignment/internal/constants"
	"testing"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		currency Currency
		wantErr  bool
	}{
		{"valid USD", 250, constants.CurrencyUSD, false},
		{"valid GEL", 100, constants.CurrencyGEL, false},
		{"zero amount", 0, constants.CurrencyUSD, false},
		{"negative amount", -100, constants.CurrencyUSD, true},
		{"unsupported currency", 200, "JPY", true},
		{"empty currency", 50, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, err := NewMoney(tt.amount, tt.currency)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewMoney() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if money.Amount != tt.amount {
					t.Errorf("NewMoney() amount = %d, want %d", money.Amount, tt.amount)
				}
				if money.Currency != tt.currency {
					t.Errorf("NewMoney() currency = %s, want %s", money.Currency, tt.currency)
				}
			}
		})
	}
}

func TestMoneyArithmetic(t *testing.T) {
	usd1, _ := NewMoney(250, constants.CurrencyUSD) // $2.50
	usd2, _ := NewMoney(150, constants.CurrencyUSD) // $1.50

	// Test addition
	err := usd1.Add(usd2)
	if err != nil {
		t.Errorf("Expected no error in addition, got: %v", err)
	}
	if usd1.Amount != 400 {
		t.Errorf("Expected amount 400, got: %d", usd1.Amount)
	}

	// Test currency mismatch in addition
	gel, _ := NewMoney(100, constants.CurrencyGEL)
	err = usd1.Add(gel)
	if err == nil {
		t.Error("Expected error for currency mismatch in addition")
	}
}

func TestMoneyToFloat(t *testing.T) {
	money, _ := NewMoney(250, constants.CurrencyUSD) // $2.50

	floatVal := money.ToFloat()
	if floatVal != 2.5 {
		t.Errorf("Expected 2.5, got: %f", floatVal)
	}
}

func TestMoneyString(t *testing.T) {
	money, _ := NewMoney(150, constants.CurrencyUSD) // $1.50

	str := money.String()
	expected := "1.50 USD"
	if str != expected {
		t.Errorf("Expected '%s', got: '%s'", expected, str)
	}
}

func TestMoneyValidation(t *testing.T) {
	validMoney, _ := NewMoney(100, constants.CurrencyGEL)
	err := validMoney.Validate()
	if err != nil {
		t.Errorf("Expected valid money to pass validation, got: %v", err)
	}

	validMoney.Amount = -50 // Make it negative
	err = validMoney.Validate()
	if err == nil {
		t.Error("Expected validation error for negative amount")
	}
}

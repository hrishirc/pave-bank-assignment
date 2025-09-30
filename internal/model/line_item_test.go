package model

import (
	"testing"
	"time"
)

func TestNewLineItem(t *testing.T) {
	validMoney, _ := NewMoney(2500, Currency("USD")) // $25.00
	zeroMoney, _ := NewMoney(0, Currency("USD"))
	// Create a Money object with a negative amount directly for testing NewLineItem's panic
	negativeMoney := &Money{Amount: -100, Currency: Currency("USD")}
	gelMoney, _ := NewMoney(100, Currency("GEL"))

	tests := []struct {
		name        string
		desc        string
		amount      *Money
		itemType    string
		expectedErr string
	}{
		{"valid transaction fee", "Transaction processing", validMoney, "transaction_fee", ""},
		{"valid service fee", "Monthly service", validMoney, "monthly_fee", ""},
		{"zero amount", "Zero fee", zeroMoney, "misc_fee", ""},
		{"empty description", "", validMoney, "fee", "description cannot be empty"},
		{"empty type", "Fee", validMoney, "", "type cannot be empty"},
		{"nil amount", "Fee", nil, "fee", "amount cannot be nil"},
		{"negative amount", "Negative fee", negativeMoney, "fee", "amount cannot be negative"},
		{"different currency", "Cross currency", gelMoney, "fee", ""}, // NewLineItem doesn't validate currency against a bill
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lineItem, err := NewLineItem(tt.desc, tt.amount, tt.itemType, time.Now())
			if tt.expectedErr != "" {
				if err == nil {
					t.Errorf("Expected error for %s, but got none", tt.name)
				} else if err.Error() != tt.expectedErr {
					t.Errorf("Expected error message '%s' for %s, got '%v'", tt.expectedErr, tt.name, err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for %s: %v", tt.name, err)
				}

				if lineItem.Description != tt.desc {
					t.Errorf("Description mismatch: got %s, want %s", lineItem.Description, tt.desc)
				}
				if !lineItem.Amount.Equal(tt.amount) {
					t.Errorf("Amount mismatch: got %v, want %v", lineItem.Amount, tt.amount)
				}
				if lineItem.Type != tt.itemType {
					t.Errorf("Type mismatch: got %s, want %s", lineItem.Type, tt.itemType)
				}
				if lineItem.ID == "" {
					t.Error("Line item ID should be generated")
				}
				if time.Since(lineItem.Timestamp) > time.Minute {
					t.Error("Expected recent timestamp")
				}
			}
		})
	}
}

func TestLineItemValidation(t *testing.T) {
	tests := []struct {
		name     string
		desc     string
		amount   *Money
		itemType string
		wantErr  bool
	}{
		{"positive amount", "Fee", func() *Money { m, _ := NewMoney(100, "USD"); return m }(), "fee", false},
		{"zero amount", "Zero", func() *Money { m, _ := NewMoney(0, "USD"); return m }(), "fee", false},
		{"negative amount", "Negative", func() *Money { m, _ := NewMoney(-100, "USD"); return m }(), "fee", true},
		{"empty description", "", func() *Money { m, _ := NewMoney(100, "USD"); return m }(), "fee", true},
		{"empty type", "Fee", func() *Money { m, _ := NewMoney(100, "USD"); return m }(), "", true},
		{"nil money", "Fee", nil, "fee", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lineItem, err := NewLineItem(tt.desc, tt.amount, tt.itemType, time.Now())
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error for %s, but got none", tt.name)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for %s: %v", tt.name, err)
				}
				if lineItem == nil {
					t.Errorf("Expected valid lineItem for %s, got nil", tt.name)
				}
			}
		})
	}

	t.Run("recent timestamp", func(t *testing.T) {
		money, _ := NewMoney(100, Currency("USD"))
		lineItem, err := NewLineItem("Fee", money, "fee", time.Now())
		if err != nil {
			t.Fatalf("Failed to create line item: %v", err)
		}
		if time.Since(lineItem.Timestamp) > time.Minute {
			t.Error("Expected recent timestamp")
		}
	})
}

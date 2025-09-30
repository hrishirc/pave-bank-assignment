package model

import (
	"testing"
	"time"
)

func TestNewBill(t *testing.T) {
	tests := []struct {
		name        string
		customerID  string
		currency    Currency
		expectedErr string // Expected panic message
	}{
		{"valid USD bill", "customer-123", "USD", ""},
		{"valid GEL bill", "customer-456", "GEL", ""},
		{"empty customer ID", "", "USD", "customer ID cannot be empty"},
		{"unsupported currency", "customer-789", "JPY", "unsupported currency: JPY"},
		{"empty currency", "customer-000", "", "unsupported currency: "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bill, err := NewBill(tt.customerID, tt.currency, time.Now())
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
				if bill.CustomerID != tt.customerID {
					t.Errorf("Customer ID mismatch: got %s, want %s", bill.CustomerID, tt.customerID)
				}
				if bill.Currency != tt.currency {
					t.Errorf("Currency mismatch: got %s, want %s", bill.Currency, tt.currency)
				}
				if bill.Status != "OPEN" {
					t.Errorf("Status should be OPEN, got %s", bill.Status)
				}
				if bill.ID == "" {
					t.Error("Bill ID should be generated")
				}
			}
		})
	}
}

func TestBillStatusLifecycle(t *testing.T) {
	bill, err := NewBill("customer-123", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}

	// Initial state
	if bill.Status != "OPEN" {
		t.Errorf("Expected initial status OPEN, got %s", bill.Status)
	}
	if bill.ClosedAt != nil {
		t.Error("Expected nil ClosedAt for open bill")
	}

	// Change to closed
	bill.Status = "CLOSED"
	closedTime := time.Now()
	bill.ClosedAt = &closedTime

	if bill.Status != "CLOSED" {
		t.Errorf("Expected CLOSED status, got %s", bill.Status)
	}
	if bill.ClosedAt == nil || !bill.ClosedAt.Equal(closedTime) {
		t.Error("Expected ClosedAt to be set correctly")
	}
}

// --- Additional tests for uncovered business logic ---

func TestBillWorkflowState_AddLineItem_CurrencyMismatch(t *testing.T) {
	bill, err := NewBill("customer-1", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	money, _ := NewMoney(100, "GEL") // Different currency
	item, err := NewLineItem("desc", money, "fee", time.Now())
	if err != nil {
		t.Fatalf("Failed to create line item: %v", err)
	}
	err = state.AddLineItem(item, time.Now())
	if err == nil {
		t.Error("Expected currency mismatch error")
	}
}

func TestBillWorkflowState_AddLineItem_TotalUpdate(t *testing.T) {
	bill, err := NewBill("customer-2", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	money, _ := NewMoney(100, "USD")
	item, err := NewLineItem("desc", money, "fee", time.Now())
	if err != nil {
		t.Fatalf("Failed to create line item: %v", err)
	}
	err = state.AddLineItem(item, time.Now())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if state.Total.Amount != 100 {
		t.Errorf("Total not updated correctly, got %d", state.Total.Amount)
	}
}

func TestBillWorkflowState_CloseBill_StatusTransition(t *testing.T) {
	bill, err := NewBill("customer-3", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	err = state.CloseBill(time.Now())
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if state.Bill.Status != "CLOSED" {
		t.Errorf("Expected CLOSED status, got %s", state.Bill.Status)
	}
	if state.Bill.ClosedAt == nil {
		t.Error("ClosedAt should be set")
	}
}

func TestBillWorkflowState_CloseBill_AlreadyClosed(t *testing.T) {
	bill, err := NewBill("customer-4", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	_ = state.CloseBill(time.Now())
	err = state.CloseBill(time.Now())
	if err == nil {
		t.Error("Expected error when closing already closed bill")
	}
}

func TestBillWorkflowState_ValidateState_CurrencyMismatch(t *testing.T) {
	bill, err := NewBill("customer-5", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	state.Total.Currency = "GEL" // mismatch
	err = state.ValidateState()
	if err == nil {
		t.Error("Expected currency mismatch error")
	}
}

func TestBillWorkflowState_ValidateState_TotalMismatch(t *testing.T) {
	bill, err := NewBill("customer-6", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	money, _ := NewMoney(100, Currency("USD"))
	item, err := NewLineItem("desc", money, "fee", time.Now())
	if err != nil {
		t.Fatalf("Failed to create line item: %v", err)
	}
	_ = state.AddLineItem(item, time.Now())
	state.Total.Amount = 200 // force mismatch
	err = state.ValidateState()
	if err == nil {
		t.Error("Expected total mismatch error")
	}
}

func TestBillWorkflowState_ValidateState_Valid(t *testing.T) {
	bill, err := NewBill("customer-7", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	money, _ := NewMoney(100, Currency("USD"))
	item, err := NewLineItem("desc", money, "fee", time.Now())
	if err != nil {
		t.Fatalf("Failed to create line item: %v", err)
	}
	_ = state.AddLineItem(item, time.Now())
	err = state.ValidateState()
	if err != nil {
		t.Errorf("Expected valid state, got error: %v", err)
	}
}

func TestBillWorkflowState_GetLineItemCount(t *testing.T) {
	bill, err := NewBill("customer-8", Currency("USD"), time.Now())
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := NewBillWorkflowState(bill, time.Now())
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}
	if state.GetLineItemCount() != 0 {
		t.Error("Expected 0 line items")
	}
	money, _ := NewMoney(100, Currency("USD"))
	item, err := NewLineItem("desc", money, "fee", time.Now())
	if err != nil {
		t.Fatalf("Failed to create line item: %v", err)
	}
	_ = state.AddLineItem(item, time.Now())
	if state.GetLineItemCount() != 1 {
		t.Error("Expected 1 line item")
	}
}

func TestGenerateBillID(t *testing.T) {
	id := generateBillID("customer-9", time.Now())
	if id == "" || id[:5] != "bill-" {
		t.Error("Bill ID format incorrect")
	}
}

func TestGenerateLineItemID(t *testing.T) {
	id := generateLineItemID(time.Now())
	if id == "" || id[:5] != "item-" {
		t.Error("LineItem ID format incorrect")
	}
}

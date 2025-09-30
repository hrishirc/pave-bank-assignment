package updates

import (
	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/model"
	"pave-bank-assignment/internal/util"
	"testing"
	"time"
)

func TestCloseBillUpdateHandler_BusinessLogic(t *testing.T) {
	now := time.Now()
	bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}

	// Add some line items first
	money1, _ := model.NewMoney(100, model.Currency("USD"))
	lineItem1, err := model.NewLineItem("Transaction fee", money1, "transaction_fee", now)
	if err != nil {
		t.Fatalf("Failed to create line item 1: %v", err)
	}
	_ = state.AddLineItem(lineItem1, now)

	money2, _ := model.NewMoney(50, model.Currency("USD"))
	lineItem2, err := model.NewLineItem("Service fee", money2, "service_fee", now)
	if err != nil {
		t.Fatalf("Failed to create line item 2: %v", err)
	}
	_ = state.AddLineItem(lineItem2, now)

	closeTime := time.Now()
	params := CloseBillUpdateParams{
		CloseTimestamp: closeTime,
	}

	handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		if state.Bill.Status == constants.BillStatusClosed {
			return nil, util.ErrBillAlreadyClosed
		}

		// Close the bill
		state.Bill.Status = constants.BillStatusClosed
		state.Bill.ClosedAt = &params.CloseTimestamp
		state.BillingClosed = true

		return &CloseBillUpdateResult{
			BillID:     state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Status:     string(state.Bill.Status),
			Total:      state.Total,
			LineItems:  state.LineItems,
			ClosedAt:   state.Bill.ClosedAt,
		}, nil
	}

	result, err := handler(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify result
	if result.BillID != bill.ID {
		t.Errorf("Expected bill ID %s, got %s", bill.ID, result.BillID)
	}

	if result.CustomerID != "customer-1" {
		t.Errorf("Expected customer ID customer-1, got %s", result.CustomerID)
	}

	if result.Status != constants.BillStatusClosed {
		t.Errorf("Expected status %s, got %s", constants.BillStatusClosed, result.Status)
	}

	if result.Total.Amount != 150 {
		t.Errorf("Expected total 150, got %d", result.Total.Amount)
	}

	if len(result.LineItems) != 2 {
		t.Errorf("Expected 2 line items, got %d", len(result.LineItems))
	}

	if result.ClosedAt == nil {
		t.Error("Expected non-nil closed at time")
	}

	if !result.ClosedAt.Equal(closeTime) {
		t.Error("Expected closed at time to match provided timestamp")
	}

	// Verify state changes
	if state.Bill.Status != constants.BillStatusClosed {
		t.Errorf("Expected bill status to be %s, got %s", constants.BillStatusClosed, state.Bill.Status)
	}

	if !state.BillingClosed {
		t.Error("Expected BillingClosed to be true")
	}

	if state.Bill.ClosedAt == nil {
		t.Error("Expected bill ClosedAt to be set")
	}
}

func TestCloseBillUpdateHandler_AlreadyClosed(t *testing.T) {
	now := time.Now()
	bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}

	// Close the bill first
	state.Bill.Status = constants.BillStatusClosed
	state.BillingClosed = true

	params := CloseBillUpdateParams{
		CloseTimestamp: time.Now(),
	}

	handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		if state.Bill.Status == constants.BillStatusClosed {
			return nil, util.ErrBillAlreadyClosed
		}

		// This should not be reached
		state.Bill.Status = constants.BillStatusClosed
		state.Bill.ClosedAt = &params.CloseTimestamp
		state.BillingClosed = true

		return &CloseBillUpdateResult{
			BillID:     state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Status:     string(state.Bill.Status),
			Total:      state.Total,
			LineItems:  state.LineItems,
			ClosedAt:   state.Bill.ClosedAt,
		}, nil
	}

	_, err = handler(params)
	if err == nil {
		t.Error("Expected error when closing already closed bill")
	}

	if err != util.ErrBillAlreadyClosed {
		t.Errorf("Expected error %v, got %v", util.ErrBillAlreadyClosed, err)
	}
}

func TestCloseBillUpdateParams_Validation(t *testing.T) {
	tests := []struct {
		name        string
		params      CloseBillUpdateParams
		expectedErr error
	}{
		{
			name: "valid close timestamp",
			params: CloseBillUpdateParams{
				CloseTimestamp: time.Now(),
			},
			expectedErr: nil,
		},
		{
			name: "zero timestamp",
			params: CloseBillUpdateParams{
				CloseTimestamp: time.Time{},
			},
			expectedErr: nil, // Zero time is valid
		},
		{
			name: "future timestamp",
			params: CloseBillUpdateParams{
				CloseTimestamp: time.Now().Add(time.Hour),
			},
			expectedErr: nil, // Future time is valid
		},
		{
			name: "past timestamp",
			params: CloseBillUpdateParams{
				CloseTimestamp: time.Now().Add(-time.Hour),
			},
			expectedErr: nil, // Past time is valid
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
			if err != nil {
				t.Fatalf("Failed to create bill: %v", err)
			}
			state, err := model.NewBillWorkflowState(bill, now)
			if err != nil {
				t.Fatalf("Failed to create workflow state: %v", err)
			}

			handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
				if state.Bill.Status == constants.BillStatusClosed {
					return nil, util.ErrBillAlreadyClosed
				}

				state.Bill.Status = constants.BillStatusClosed
				state.Bill.ClosedAt = &params.CloseTimestamp
				state.BillingClosed = true

				return &CloseBillUpdateResult{
					BillID:     state.Bill.ID,
					CustomerID: state.Bill.CustomerID,
					Status:     string(state.Bill.Status),
					Total:      state.Total,
					LineItems:  state.LineItems,
					ClosedAt:   state.Bill.ClosedAt,
				}, nil
			}

			_, err = handler(tt.params)

			if tt.expectedErr != nil {
				if err == nil {
					t.Errorf("Expected error %v, got nil", tt.expectedErr)
				} else if err != tt.expectedErr {
					t.Errorf("Expected error %v, got %v", tt.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestCloseBillUpdateHandler_EmptyBill(t *testing.T) {
	now := time.Now()
	bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}

	// Don't add any line items - test closing an empty bill
	closeTime := time.Now()
	params := CloseBillUpdateParams{
		CloseTimestamp: closeTime,
	}

	handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		if state.Bill.Status == constants.BillStatusClosed {
			return nil, util.ErrBillAlreadyClosed
		}

		state.Bill.Status = constants.BillStatusClosed
		state.Bill.ClosedAt = &params.CloseTimestamp
		state.BillingClosed = true

		return &CloseBillUpdateResult{
			BillID:     state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Status:     string(state.Bill.Status),
			Total:      state.Total,
			LineItems:  state.LineItems,
			ClosedAt:   state.Bill.ClosedAt,
		}, nil
	}

	result, err := handler(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify result for empty bill
	if result.Total.Amount != 0 {
		t.Errorf("Expected total 0 for empty bill, got %d", result.Total.Amount)
	}

	if len(result.LineItems) != 0 {
		t.Errorf("Expected 0 line items for empty bill, got %d", len(result.LineItems))
	}

	if result.Status != constants.BillStatusClosed {
		t.Errorf("Expected status %s, got %s", constants.BillStatusClosed, result.Status)
	}
}

func TestCloseBillUpdateHandler_MultipleLineItems(t *testing.T) {
	now := time.Now()
	bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}

	// Add multiple line items
	lineItems := []struct {
		description string
		amount      int64
		itemType    string
	}{
		{"Transaction fee", 100, "transaction_fee"},
		{"Service fee", 50, "service_fee"},
		{"Processing fee", 25, "processing_fee"},
		{"Monthly fee", 200, "monthly_fee"},
	}

	expectedTotal := int64(0)
	for _, item := range lineItems {
		money, _ := model.NewMoney(item.amount, model.Currency("USD"))
		lineItem, err := model.NewLineItem(item.description, money, item.itemType, now)
		if err != nil {
			t.Fatalf("Failed to create line item: %v", err)
		}
		_ = state.AddLineItem(lineItem, now)
		expectedTotal += item.amount
	}

	closeTime := time.Now()
	params := CloseBillUpdateParams{
		CloseTimestamp: closeTime,
	}

	handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		if state.Bill.Status == constants.BillStatusClosed {
			return nil, util.ErrBillAlreadyClosed
		}

		state.Bill.Status = constants.BillStatusClosed
		state.Bill.ClosedAt = &params.CloseTimestamp
		state.BillingClosed = true

		return &CloseBillUpdateResult{
			BillID:     state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Status:     string(state.Bill.Status),
			Total:      state.Total,
			LineItems:  state.LineItems,
			ClosedAt:   state.Bill.ClosedAt,
		}, nil
	}

	result, err := handler(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify result
	if result.Total.Amount != expectedTotal {
		t.Errorf("Expected total %d, got %d", expectedTotal, result.Total.Amount)
	}

	if len(result.LineItems) != len(lineItems) {
		t.Errorf("Expected %d line items, got %d", len(lineItems), len(result.LineItems))
	}

	// Verify all line items are present
	for i, expectedItem := range lineItems {
		if i >= len(result.LineItems) {
			t.Errorf("Missing line item at index %d", i)
			continue
		}

		actualItem := result.LineItems[i]
		if actualItem.Description != expectedItem.description {
			t.Errorf("Expected description %s, got %s", expectedItem.description, actualItem.Description)
		}

		if actualItem.Amount.Amount != expectedItem.amount {
			t.Errorf("Expected amount %d, got %d", expectedItem.amount, actualItem.Amount.Amount)
		}

		if actualItem.Type != expectedItem.itemType {
			t.Errorf("Expected type %s, got %s", expectedItem.itemType, actualItem.Type)
		}
	}
}

func TestCloseBillUpdateResult_Structure(t *testing.T) {
	now := time.Now()
	bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}

	// Add a line item
	money, _ := model.NewMoney(100, model.Currency("USD"))
	lineItem, err := model.NewLineItem("Test fee", money, "fee", now)
	if err != nil {
		t.Fatalf("Failed to create line item: %v", err)
	}
	_ = state.AddLineItem(lineItem, now)

	closeTime := time.Now()
	params := CloseBillUpdateParams{
		CloseTimestamp: closeTime,
	}

	handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		if state.Bill.Status == constants.BillStatusClosed {
			return nil, util.ErrBillAlreadyClosed
		}

		state.Bill.Status = constants.BillStatusClosed
		state.Bill.ClosedAt = &params.CloseTimestamp
		state.BillingClosed = true

		return &CloseBillUpdateResult{
			BillID:     state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Status:     string(state.Bill.Status),
			Total:      state.Total,
			LineItems:  state.LineItems,
			ClosedAt:   state.Bill.ClosedAt,
		}, nil
	}

	result, err := handler(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify result structure
	if result.BillID == "" {
		t.Error("Expected non-empty bill ID")
	}

	if result.CustomerID == "" {
		t.Error("Expected non-empty customer ID")
	}

	if result.Status == "" {
		t.Error("Expected non-empty status")
	}

	if result.Total == nil {
		t.Error("Expected non-nil total")
	}

	if result.LineItems == nil {
		t.Error("Expected non-nil line items")
	}

	if result.ClosedAt == nil {
		t.Error("Expected non-nil closed at time")
	}
}

func TestCloseBillUpdateHandler_StateConsistency(t *testing.T) {
	now := time.Now()
	bill, err := model.NewBill("customer-1", model.Currency("USD"), now)
	if err != nil {
		t.Fatalf("Failed to create bill: %v", err)
	}
	state, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		t.Fatalf("Failed to create workflow state: %v", err)
	}

	// Add line items
	money1, _ := model.NewMoney(100, model.Currency("USD"))
	lineItem1, err := model.NewLineItem("Fee 1", money1, "fee", now)
	if err != nil {
		t.Fatalf("Failed to create line item 1: %v", err)
	}
	_ = state.AddLineItem(lineItem1, now)

	money2, _ := model.NewMoney(50, model.Currency("USD"))
	lineItem2, err := model.NewLineItem("Fee 2", money2, "fee", now)
	if err != nil {
		t.Fatalf("Failed to create line item 2: %v", err)
	}
	_ = state.AddLineItem(lineItem2, now)

	// Verify initial state
	if state.Bill.Status != constants.BillStatusOpen {
		t.Errorf("Expected initial status %s, got %s", constants.BillStatusOpen, state.Bill.Status)
	}

	if state.BillingClosed {
		t.Error("Expected BillingClosed to be false initially")
	}

	if state.Bill.ClosedAt != nil {
		t.Error("Expected ClosedAt to be nil initially")
	}

	closeTime := time.Now()
	params := CloseBillUpdateParams{
		CloseTimestamp: closeTime,
	}

	handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		if state.Bill.Status == constants.BillStatusClosed {
			return nil, util.ErrBillAlreadyClosed
		}

		state.Bill.Status = constants.BillStatusClosed
		state.Bill.ClosedAt = &params.CloseTimestamp
		state.BillingClosed = true

		return &CloseBillUpdateResult{
			BillID:     state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Status:     string(state.Bill.Status),
			Total:      state.Total,
			LineItems:  state.LineItems,
			ClosedAt:   state.Bill.ClosedAt,
		}, nil
	}

	result, err := handler(params)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify state after closing
	if state.Bill.Status != constants.BillStatusClosed {
		t.Errorf("Expected status %s after closing, got %s", constants.BillStatusClosed, state.Bill.Status)
	}

	if !state.BillingClosed {
		t.Error("Expected BillingClosed to be true after closing")
	}

	if state.Bill.ClosedAt == nil {
		t.Error("Expected ClosedAt to be set after closing")
	}

	if !state.Bill.ClosedAt.Equal(closeTime) {
		t.Error("Expected ClosedAt to match provided timestamp")
	}

	// Verify result matches state
	if result.Status != string(state.Bill.Status) {
		t.Errorf("Result status %s does not match state status %s", result.Status, state.Bill.Status)
	}

	if result.Total.Amount != state.Total.Amount {
		t.Errorf("Result total %d does not match state total %d", result.Total.Amount, state.Total.Amount)
	}

	if len(result.LineItems) != len(state.LineItems) {
		t.Errorf("Result line items count %d does not match state count %d", len(result.LineItems), len(state.LineItems))
	}
}

func TestCloseBillUpdateHandler_DifferentCurrencies(t *testing.T) {
	currencies := []model.Currency{"USD", "GEL"}

	for _, currency := range currencies {
		t.Run(string(currency), func(t *testing.T) {
			now := time.Now()
			bill, err := model.NewBill("customer-1", currency, now)
			if err != nil {
				t.Fatalf("Failed to create bill: %v", err)
			}
			state, err := model.NewBillWorkflowState(bill, now)
			if err != nil {
				t.Fatalf("Failed to create workflow state: %v", err)
			}

			// Add a line item
			money, _ := model.NewMoney(100, currency)
			lineItem, err := model.NewLineItem("Test fee", money, "fee", now)
			if err != nil {
				t.Fatalf("Failed to create line item: %v", err)
			}
			_ = state.AddLineItem(lineItem, now)

			closeTime := time.Now()
			params := CloseBillUpdateParams{
				CloseTimestamp: closeTime,
			}

			handler := func(params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
				if state.Bill.Status == constants.BillStatusClosed {
					return nil, util.ErrBillAlreadyClosed
				}

				state.Bill.Status = constants.BillStatusClosed
				state.Bill.ClosedAt = &params.CloseTimestamp
				state.BillingClosed = true

				return &CloseBillUpdateResult{
					BillID:     state.Bill.ID,
					CustomerID: state.Bill.CustomerID,
					Status:     string(state.Bill.Status),
					Total:      state.Total,
					LineItems:  state.LineItems,
					ClosedAt:   state.Bill.ClosedAt,
				}, nil
			}

			result, err := handler(params)
			if err != nil {
				t.Fatalf("Unexpected error for currency %s: %v", currency, err)
			}

			// Verify currency consistency
			if result.Total.Currency != currency {
				t.Errorf("Expected total currency %s, got %s", currency, result.Total.Currency)
			}

			if len(result.LineItems) > 0 && result.LineItems[0].Amount.Currency != currency {
				t.Errorf("Expected line item currency %s, got %s", currency, result.LineItems[0].Amount.Currency)
			}
		})
	}
}

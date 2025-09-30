package services

import (
	"context"
	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/dto"
	"pave-bank-assignment/internal/model"
	"pave-bank-assignment/internal/util"
	"pave-bank-assignment/workflow/updates"
	"testing"
	"time"

	"strings"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/mocks"
)

// containsError checks if the error contains the expected error message
func containsError(err error, expected error) bool {
	return strings.Contains(err.Error(), expected.Error())
}

// mockTemporalClient is a mock implementation of client.Client for testing
type mockTemporalClient struct {
	client.Client
	executeWorkflowFunc func(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)
	updateWorkflowFunc  func(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error)
	queryWorkflowFunc   func(ctx context.Context, workflowID string, runID string, queryType string, args ...interface{}) (converter.EncodedValue, error)
}

func (m *mockTemporalClient) ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error) {
	if m.executeWorkflowFunc != nil {
		return m.executeWorkflowFunc(ctx, options, workflow, args...)
	}
	return &mocks.WorkflowRun{}, nil
}

func (m *mockTemporalClient) UpdateWorkflow(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error) {
	if m.updateWorkflowFunc != nil {
		return m.updateWorkflowFunc(ctx, options)
	}
	return &mocks.WorkflowUpdateHandle{}, nil
}

func (m *mockTemporalClient) QueryWorkflow(ctx context.Context, workflowID string, runID string, queryType string, args ...interface{}) (converter.EncodedValue, error) {
	if m.queryWorkflowFunc != nil {
		return m.queryWorkflowFunc(ctx, workflowID, runID, queryType, args...)
	}
	return nil, nil
}

// mockWorkflowRun is a mock implementation of client.WorkflowRun
type mockWorkflowRun struct {
	client.WorkflowRun
	id string
}

func (m *mockWorkflowRun) GetID() string {
	if m.id == "" {
		return "test-workflow-id"
	}
	return m.id
}

// mockWorkflowUpdateHandle is a mock implementation of client.WorkflowUpdateHandle
type mockWorkflowUpdateHandle struct {
	client.WorkflowUpdateHandle
	result interface{}
	err    error
}

func (m *mockWorkflowUpdateHandle) Get(ctx context.Context, valuePtr interface{}) error {
	if m.err != nil {
		return m.err
	}
	// Handle different types of valuePtr
	switch ptr := valuePtr.(type) {
	case *interface{}:
		*ptr = m.result
	case **updates.CloseBillUpdateResult:
		if result, ok := m.result.(*updates.CloseBillUpdateResult); ok {
			*ptr = result
		}
	case *updates.CloseBillUpdateResult:
		if result, ok := m.result.(*updates.CloseBillUpdateResult); ok {
			*ptr = *result
		}
	case **updates.AddLineItemUpdateResult:
		if result, ok := m.result.(*updates.AddLineItemUpdateResult); ok {
			*ptr = result
		}
	case *updates.AddLineItemUpdateResult:
		if result, ok := m.result.(*updates.AddLineItemUpdateResult); ok {
			*ptr = *result
		}
	}
	return nil
}

// mockEncodedValue is a mock implementation of converter.EncodedValue
type mockEncodedValue struct {
	result interface{}
	err    error
}

func (m *mockEncodedValue) HasValue() bool {
	return m.result != nil
}

func (m *mockEncodedValue) Get(valuePtr interface{}) error {
	if m.err != nil {
		return m.err
	}
	// Handle different types of valuePtr
	switch ptr := valuePtr.(type) {
	case *interface{}:
		*ptr = m.result
	case **model.BillWorkflowState:
		if state, ok := m.result.(*model.BillWorkflowState); ok {
			*ptr = state
		}
	case *model.BillWorkflowState:
		if state, ok := m.result.(*model.BillWorkflowState); ok {
			*ptr = *state
		}
	}
	return nil
}

func TestNewBillingService(t *testing.T) {
	mockClient := &mockTemporalClient{}
	service := NewBillingService(mockClient)

	if service == nil {
		t.Fatal("Expected non-nil BillingService")
	}
	if service.temporalClient == nil {
		t.Error("Expected temporal client to be set correctly")
	}
}

func TestBillingService_CreateBill(t *testing.T) {
	tests := []struct {
		name           string
		request        *dto.CreateBillRequest
		expectedError  error
		expectedBillID string
	}{
		{
			name: "valid USD bill creation",
			request: &dto.CreateBillRequest{
				CustomerID: "customer-123",
				Currency:   "USD",
			},
			expectedError:  nil,
			expectedBillID: "bill-customer-123-",
		},
		{
			name: "valid GEL bill creation",
			request: &dto.CreateBillRequest{
				CustomerID: "customer-456",
				Currency:   "GEL",
			},
			expectedError:  nil,
			expectedBillID: "bill-customer-456-",
		},
		{
			name: "empty customer ID",
			request: &dto.CreateBillRequest{
				CustomerID: "",
				Currency:   "USD",
			},
			expectedError: util.ErrInvalidCustomerID,
		},
		{
			name: "invalid currency",
			request: &dto.CreateBillRequest{
				CustomerID: "customer-789",
				Currency:   "JPY",
			},
			expectedError: util.ErrInvalidCurrency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTemporalClient{
				executeWorkflowFunc: func(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error) {
					// Verify workflow options
					if options.TaskQueue != constants.TaskQueueBilling {
						t.Errorf("Expected task queue %s, got %s", constants.TaskQueueBilling, options.TaskQueue)
					}

					// Verify workflow ID format
					if tt.expectedBillID != "" && options.ID[:len(tt.expectedBillID)] != tt.expectedBillID {
						t.Errorf("Expected workflow ID to start with %s, got %s", tt.expectedBillID, options.ID)
					}

					return &mockWorkflowRun{id: options.ID}, nil
				},
			}

			service := NewBillingService(mockClient)
			ctx := context.Background()

			response, err := service.CreateBill(ctx, tt.request)

			if tt.expectedError != nil {
				if err == nil {
					t.Errorf("Expected error %v, got nil", tt.expectedError)
				} else if err != tt.expectedError {
					t.Errorf("Expected error %v, got %v", tt.expectedError, err)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if response == nil {
				t.Fatal("Expected non-nil response")
			}

			if response.CustomerID != tt.request.CustomerID {
				t.Errorf("Expected customer ID %s, got %s", tt.request.CustomerID, response.CustomerID)
			}

			if response.Currency != tt.request.Currency {
				t.Errorf("Expected currency %s, got %s", tt.request.Currency, response.Currency)
			}

			if response.Status != constants.BillStatusOpen {
				t.Errorf("Expected status %s, got %s", constants.BillStatusOpen, response.Status)
			}

			if response.BillID == "" {
				t.Error("Expected non-empty bill ID")
			}
		})
	}
}

func TestBillingService_CreateBill_WorkflowError(t *testing.T) {
	mockClient := &mockTemporalClient{
		executeWorkflowFunc: func(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error) {
			return nil, util.ErrWorkflowNotFound
		},
	}

	service := NewBillingService(mockClient)
	ctx := context.Background()

	request := &dto.CreateBillRequest{
		CustomerID: "customer-123",
		Currency:   "USD",
	}

	_, err := service.CreateBill(ctx, request)
	if err == nil {
		t.Error("Expected error when workflow execution fails")
	}
}

func TestBillingService_AddLineItem(t *testing.T) {
	tests := []struct {
		name          string
		billID        string
		request       *dto.AddLineItemRequest
		expectedError error
	}{
		{
			name:   "valid line item addition",
			billID: "bill-123",
			request: &dto.AddLineItemRequest{
				Description: "Transaction fee",
				Amount:      100,
				Currency:    "USD",
				Type:        "transaction_fee",
			},
			expectedError: nil,
		},
		{
			name:   "empty description",
			billID: "bill-123",
			request: &dto.AddLineItemRequest{
				Description: "",
				Amount:      100,
				Currency:    "USD",
				Type:        "transaction_fee",
			},
			expectedError: util.ErrInvalidDescription,
		},
		{
			name:   "negative amount",
			billID: "bill-123",
			request: &dto.AddLineItemRequest{
				Description: "Transaction fee",
				Amount:      -100,
				Currency:    "USD",
				Type:        "transaction_fee",
			},
			expectedError: util.ErrNegativeAmount,
		},
		{
			name:   "zero amount",
			billID: "bill-123",
			request: &dto.AddLineItemRequest{
				Description: "Transaction fee",
				Amount:      0,
				Currency:    "USD",
				Type:        "transaction_fee",
			},
			expectedError: util.ErrNegativeAmount,
		},
		{
			name:   "invalid currency",
			billID: "bill-123",
			request: &dto.AddLineItemRequest{
				Description: "Transaction fee",
				Amount:      100,
				Currency:    "JPY",
				Type:        "transaction_fee",
			},
			expectedError: util.ErrInvalidCurrency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTemporalClient{
				updateWorkflowFunc: func(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error) {
					// Verify update options
					if options.WorkflowID != tt.billID {
						t.Errorf("Expected workflow ID %s, got %s", tt.billID, options.WorkflowID)
					}

					if options.UpdateName != constants.UpdateAddLineItem {
						t.Errorf("Expected update name %s, got %s", constants.UpdateAddLineItem, options.UpdateName)
					}

					if options.WaitForStage != client.WorkflowUpdateStageCompleted {
						t.Errorf("Expected wait for stage %v, got %v", client.WorkflowUpdateStageCompleted, options.WaitForStage)
					}

					// Return mock result
					mockResult := &updates.AddLineItemUpdateResult{
						LineItemID: "item-123",
						Total:      &model.Money{Amount: 100, Currency: "USD"},
					}

					return &mockWorkflowUpdateHandle{result: mockResult}, nil
				},
			}

			service := NewBillingService(mockClient)
			ctx := context.Background()

			response, err := service.AddLineItem(ctx, tt.billID, tt.request)

			if tt.expectedError != nil {
				if err == nil {
					t.Errorf("Expected error %v, got nil", tt.expectedError)
				} else if err != tt.expectedError {
					t.Errorf("Expected error %v, got %v", tt.expectedError, err)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if response == nil {
				t.Fatal("Expected non-nil response")
			}

			if response.Description != tt.request.Description {
				t.Errorf("Expected description %s, got %s", tt.request.Description, response.Description)
			}
		})
	}
}

func TestBillingService_AddLineItem_UpdateError(t *testing.T) {
	mockClient := &mockTemporalClient{
		updateWorkflowFunc: func(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error) {
			return nil, util.ErrWorkflowNotFound
		},
	}

	service := NewBillingService(mockClient)
	ctx := context.Background()

	request := &dto.AddLineItemRequest{
		Description: "Transaction fee",
		Amount:      100,
		Currency:    "USD",
		Type:        "transaction_fee",
	}

	_, err := service.AddLineItem(ctx, "bill-123", request)
	if err == nil {
		t.Error("Expected error when update execution fails")
	}
}

func TestBillingService_AddLineItem_GetResultError(t *testing.T) {
	mockClient := &mockTemporalClient{
		updateWorkflowFunc: func(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error) {
			return &mockWorkflowUpdateHandle{err: util.ErrWorkflowNotFound}, nil
		},
	}

	service := NewBillingService(mockClient)
	ctx := context.Background()

	request := &dto.AddLineItemRequest{
		Description: "Transaction fee",
		Amount:      100,
		Currency:    "USD",
		Type:        "transaction_fee",
	}

	_, err := service.AddLineItem(ctx, "bill-123", request)
	if err == nil {
		t.Error("Expected error when getting update result fails")
	}
}

func TestBillingService_CloseBill(t *testing.T) {
	mockClient := &mockTemporalClient{
		updateWorkflowFunc: func(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error) {
			// Verify update options
			if options.WorkflowID != "bill-123" {
				t.Errorf("Expected workflow ID bill-123, got %s", options.WorkflowID)
			}

			if options.UpdateName != constants.UpdateCloseBill {
				t.Errorf("Expected update name %s, got %s", constants.UpdateCloseBill, options.UpdateName)
			}

			if options.WaitForStage != client.WorkflowUpdateStageCompleted {
				t.Errorf("Expected wait for stage %v, got %v", client.WorkflowUpdateStageCompleted, options.WaitForStage)
			}

			// Return mock result
			closedAt := time.Now()
			mockResult := &updates.CloseBillUpdateResult{
				BillID:     "bill-123",
				CustomerID: "customer-123",
				Status:     constants.BillStatusClosed,
				Total:      &model.Money{Amount: 250, Currency: "USD"},
				LineItems:  []*model.LineItem{},
				ClosedAt:   &closedAt,
			}

			return &mockWorkflowUpdateHandle{result: mockResult}, nil
		},
	}

	service := NewBillingService(mockClient)
	ctx := context.Background()

	request := &dto.CloseBillRequest{}

	response, err := service.CloseBill(ctx, "bill-123", request)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if response == nil {
		t.Fatal("Expected non-nil response")
	}

	if response.BillID != "bill-123" {
		t.Errorf("Expected bill ID bill-123, got %s", response.BillID)
	}

	if response.CustomerID != "customer-123" {
		t.Errorf("Expected customer ID customer-123, got %s", response.CustomerID)
	}

	if response.Status != constants.BillStatusClosed {
		t.Errorf("Expected status %s, got %s", constants.BillStatusClosed, response.Status)
	}
}

func TestBillingService_CloseBill_UpdateError(t *testing.T) {
	mockClient := &mockTemporalClient{
		updateWorkflowFunc: func(ctx context.Context, options client.UpdateWorkflowOptions) (client.WorkflowUpdateHandle, error) {
			return nil, util.ErrWorkflowNotFound
		},
	}

	service := NewBillingService(mockClient)
	ctx := context.Background()

	request := &dto.CloseBillRequest{}

	_, err := service.CloseBill(ctx, "bill-123", request)
	if err == nil {
		t.Error("Expected error when update execution fails")
	}
}

func TestBillingService_GetBills(t *testing.T) {
	service := NewBillingService(&mockTemporalClient{})
	ctx := context.Background()

	response, err := service.GetBills(ctx)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if response == nil {
		t.Fatal("Expected non-nil response")
	}

	if response.Count != 0 {
		t.Errorf("Expected count 0, got %d", response.Count)
	}

	if len(response.Bills) != 0 {
		t.Errorf("Expected empty bills list, got %d bills", len(response.Bills))
	}
}

func TestBillingService_GetBill(t *testing.T) {
	tests := []struct {
		name          string
		billID        string
		mockState     *model.BillWorkflowState
		queryError    error
		expectedError error
	}{
		{
			name:   "successful bill retrieval",
			billID: "bill-123",
			mockState: &model.BillWorkflowState{
				Bill: &model.Bill{
					ID:         "bill-123",
					CustomerID: "customer-123",
					Currency:   "USD",
					Status:     constants.BillStatusOpen,
					CreatedAt:  time.Now(),
				},
				Total:     &model.Money{Amount: 100, Currency: "USD"},
				LineItems: []*model.LineItem{},
			},
			queryError:    nil,
			expectedError: nil,
		},
		{
			name:          "query error",
			billID:        "bill-123",
			mockState:     nil,
			queryError:    util.ErrWorkflowNotFound,
			expectedError: util.ErrWorkflowNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockTemporalClient{
				queryWorkflowFunc: func(ctx context.Context, workflowID string, runID string, queryType string, args ...interface{}) (converter.EncodedValue, error) {
					if workflowID != tt.billID {
						t.Errorf("Expected workflow ID %s, got %s", tt.billID, workflowID)
					}

					if queryType != constants.QueryGetBillSummary {
						t.Errorf("Expected query type %s, got %s", constants.QueryGetBillSummary, queryType)
					}

					if tt.queryError != nil {
						return nil, tt.queryError
					}

					return &mockEncodedValue{result: tt.mockState}, nil
				},
			}

			service := NewBillingService(mockClient)
			ctx := context.Background()

			response, err := service.GetBill(ctx, tt.billID)

			if tt.expectedError != nil {
				if err == nil {
					t.Errorf("Expected error %v, got nil", tt.expectedError)
				} else if !containsError(err, tt.expectedError) {
					t.Errorf("Expected error containing %v, got %v", tt.expectedError, err)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if response == nil {
				t.Fatal("Expected non-nil response")
			}

			if response.Bill.ID != tt.mockState.Bill.ID {
				t.Errorf("Expected bill ID %s, got %s", tt.mockState.Bill.ID, response.Bill.ID)
			}
		})
	}
}

func TestBillingService_GetBill_GetResultError(t *testing.T) {
	mockClient := &mockTemporalClient{
		queryWorkflowFunc: func(ctx context.Context, workflowID string, runID string, queryType string, args ...interface{}) (converter.EncodedValue, error) {
			return &mockEncodedValue{err: util.ErrWorkflowNotFound}, nil
		},
	}

	service := NewBillingService(mockClient)
	ctx := context.Background()

	_, err := service.GetBill(ctx, "bill-123")
	if err == nil {
		t.Error("Expected error when getting query result fails")
	}
}

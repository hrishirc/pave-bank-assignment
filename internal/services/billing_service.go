package services

import (
	"context"
	"fmt"
	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/database"
	"pave-bank-assignment/internal/dto"
	"pave-bank-assignment/internal/model"
	"pave-bank-assignment/internal/util"
	"pave-bank-assignment/workflow/core"
	"pave-bank-assignment/workflow/updates"
	"time"

	"go.temporal.io/sdk/client"
)

// BillingService handles all business logic for billing operations
type BillingService struct {
	temporalClient client.Client
}

// NewBillingService creates a new BillingService
func NewBillingService(temporalClient client.Client) *BillingService {
	return &BillingService{temporalClient: temporalClient}
}

// CreateBill creates a new bill workflow
func (s *BillingService) CreateBill(ctx context.Context, req *dto.CreateBillRequest) (*dto.CreateBillResponse, error) {
	// Validate request
	if req.CustomerID == "" {
		return nil, util.ErrInvalidCustomerID
	}

	// Validate currency
	if req.Currency != constants.CurrencyGEL && req.Currency != constants.CurrencyUSD {
		return nil, util.ErrInvalidCurrency
	}

	// Generate bill period (current month)
	billPeriod := time.Now().Format(constants.DateFormatYearMonth)

	// Start workflow
	workflowID := fmt.Sprintf("bill-%s-%s", req.CustomerID, billPeriod)

	workflowOptions := client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: constants.TaskQueueBilling,
	}

	params := core.MonthlyBillingWorkflowParams{
		CustomerID: req.CustomerID,
		Currency:   req.Currency,
		BillPeriod: billPeriod,
	}

	run, err := s.temporalClient.ExecuteWorkflow(ctx, workflowOptions, core.MonthlyBillingWorkflow, params)
	if err != nil {
		return nil, fmt.Errorf("failed to start workflow: %w", err)
	}

	// Return the initial bill details
	return &dto.CreateBillResponse{
		BillID:     run.GetID(),
		CustomerID: req.CustomerID,
		Currency:   req.Currency,
		Status:     constants.BillStatusOpen,
		CreatedAt:  time.Now(),
	}, nil
}

// AddLineItem adds a line item to an existing bill
func (s *BillingService) AddLineItem(ctx context.Context, billID string, req *dto.AddLineItemRequest) (*dto.AddLineItemResponse, error) {
	// Validate request
	if req.Description == "" {
		return nil, util.ErrInvalidDescription
	}
	if req.Amount <= 0 {
		return nil, util.ErrNegativeAmount
	}
	if req.Currency != constants.CurrencyGEL && req.Currency != constants.CurrencyUSD {
		return nil, util.ErrInvalidCurrency
	}

	// Execute synchronous update to add line item
	updateParams := updates.AddLineItemUpdateParams{
		Description: req.Description,
		Amount:      req.Amount,
		Currency:    req.Currency,
		Type:        req.Type,
	}

	updateHandle, err := s.temporalClient.UpdateWorkflow(ctx, client.UpdateWorkflowOptions{
		WorkflowID:   billID,
		UpdateName:   constants.UpdateAddLineItem,
		Args:         []interface{}{updateParams},
		WaitForStage: client.WorkflowUpdateStageCompleted,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to execute update: %w", err)
	}

	var updateResult updates.AddLineItemUpdateResult
	err = updateHandle.Get(ctx, &updateResult)
	if err != nil {
		return nil, fmt.Errorf("failed to get update result: %w", err)
	}

	return &dto.AddLineItemResponse{
		LineItemID:  updateResult.LineItemID,
		Description: req.Description,
		Amount:      updateResult.Total,
	}, nil
}

// CloseBill closes an existing bill
func (s *BillingService) CloseBill(ctx context.Context, billID string, req *dto.CloseBillRequest) (*dto.CloseBillResponse, error) {
	// Execute synchronous update to close bill
	updateParams := updates.CloseBillUpdateParams{
		CloseTimestamp: time.Now(),
	}

	updateHandle, err := s.temporalClient.UpdateWorkflow(ctx, client.UpdateWorkflowOptions{
		WorkflowID:   billID,
		UpdateName:   constants.UpdateCloseBill,
		Args:         []interface{}{updateParams},
		WaitForStage: client.WorkflowUpdateStageCompleted,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to execute close bill update: %w", err)
	}

	var updateResult updates.CloseBillUpdateResult
	err = updateHandle.Get(ctx, &updateResult)
	if err != nil {
		return nil, fmt.Errorf("failed to get close bill update result: %w", err)
	}

	// Extract line items for response
	lineItems := make([]dto.BillLineItem, len(updateResult.LineItems))
	for i, item := range updateResult.LineItems {
		lineItems[i] = dto.BillLineItem{
			ID:          item.ID,
			Description: item.Description,
			Amount:      item.Amount,
			Timestamp:   item.Timestamp,
			Type:        item.Type,
		}
	}

	return &dto.CloseBillResponse{
		BillID:     updateResult.BillID,
		CustomerID: updateResult.CustomerID,
		Status:     model.BillStatus(updateResult.Status),
		Total:      updateResult.Total,
		LineItems:  lineItems,
		ClosedAt:   updateResult.ClosedAt,
	}, nil
}

// GetBills returns a list of bills (currently returns empty list for simplicity)
func (s *BillingService) GetBills(ctx context.Context) (*dto.GetBillsResponse, error) {
	// For simplicity, return an empty list - in a real implementation
	// you might have a way to list workflow IDs (perhaps from a database index)
	return &dto.GetBillsResponse{
		Bills: []dto.BillSummary{},
		Count: 0,
	}, nil
}

// GetBill retrieves a single bill by ID
func (s *BillingService) GetBill(ctx context.Context, billID string) (*dto.GetBillResponse, error) {
	var state *model.BillWorkflowState
	var err error

	// Use repository pattern with context-awareness
	repo := database.NewBillRepository()

	// Try to get bill from database via repository
	state, err = repo.GetByID(ctx, billID)
	if err != nil {
		// Log warning but continue with fallback
		// Note: In production, use proper structured logging
		fmt.Printf("Warning: Failed to query bill from database: %v, falling back to Temporal\n", err)
	}

	// If database failed or bill not found, fall back to Temporal
	if state == nil {
		// Query workflow state
		var temporalState model.BillWorkflowState
		queryHandle, err := s.temporalClient.QueryWorkflow(ctx, billID, "", constants.QueryGetBillSummary, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to query bill: %w", err)
		}
		err = queryHandle.Get(&temporalState)
		if err != nil {
			return nil, fmt.Errorf("failed to get bill summary query result: %w", err)
		}
		state = &temporalState
	}

	// Extract line items for response
	lineItems := make([]dto.BillLineItem, len(state.LineItems))
	for i, item := range state.LineItems {
		lineItems[i] = dto.BillLineItem{
			ID:          item.ID,
			Description: item.Description,
			Amount:      item.Amount,
			Timestamp:   item.Timestamp,
			Type:        item.Type,
		}
	}

	return &dto.GetBillResponse{
		Bill: dto.BillSummary{
			ID:         state.Bill.ID,
			CustomerID: state.Bill.CustomerID,
			Currency:   state.Bill.Currency,
			Status:     state.Bill.Status,
			Total:      state.Total,
			CreatedAt:  state.Bill.CreatedAt,
			ClosedAt:   state.Bill.ClosedAt,
		},
		LineItems: lineItems,
	}, nil
}

// GetWorkflowState retrieves detailed workflow state information
func (s *BillingService) GetWorkflowState(ctx context.Context, billID string) (*dto.WorkflowStateResponse, error) {
	// Query workflow state details
	queryHandle, err := s.temporalClient.QueryWorkflow(ctx, billID, "", "GetWorkflowStateDetails", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to query workflow state: %w", err)
	}

	var stateDetails map[string]interface{}
	err = queryHandle.Get(&stateDetails)
	if err != nil {
		return nil, fmt.Errorf("failed to get workflow state details: %w", err)
	}

	// Convert map to structured response
	response := &dto.WorkflowStateResponse{
		BillingClosed:              getBoolFromMap(stateDetails, "billing_closed"),
		CanWorkflowClose:           getBoolFromMap(stateDetails, "can_workflow_close"),
		DependentActivitiesCount:   getIntFromMap(stateDetails, "dependent_activities_count"),
		IndependentActivitiesCount: getIntFromMap(stateDetails, "independent_activities_count"),
		BillStatus:                 getStringFromMap(stateDetails, "bill_status"),
		BillID:                     getStringFromMap(stateDetails, "bill_id"),
		CustomerID:                 getStringFromMap(stateDetails, "customer_id"),
		TotalAmount:                getInt64FromMap(stateDetails, "total_amount"),
		TotalCurrency:              getStringFromMap(stateDetails, "total_currency"),
		LineItemsCount:             getIntFromMap(stateDetails, "line_items_count"),
		Version:                    getIntFromMap(stateDetails, "version"),
		LastUpdate:                 getTimeFromMap(stateDetails, "last_update"),
	}

	// Add activity manager details if available
	if activityManagerData, ok := stateDetails["activity_manager"].(map[string]interface{}); ok {
		response.ActivityManager = &dto.ActivityManagerDetails{
			DependentQueueEmpty:    getBoolFromMap(activityManagerData, "dependent_queue_empty"),
			IndependentComplete:    getBoolFromMap(activityManagerData, "independent_complete"),
			CurrentDependentFuture: getBoolFromMap(activityManagerData, "current_dependent_future"),
		}
	}

	return response, nil
}

// Helper functions to safely extract values from map[string]interface{}
func getBoolFromMap(m map[string]interface{}, key string) bool {
	if val, ok := m[key].(bool); ok {
		return val
	}
	return false
}

func getIntFromMap(m map[string]interface{}, key string) int {
	if val, ok := m[key].(int); ok {
		return val
	}
	if val, ok := m[key].(float64); ok {
		return int(val)
	}
	return 0
}

func getInt64FromMap(m map[string]interface{}, key string) int64 {
	if val, ok := m[key].(int64); ok {
		return val
	}
	if val, ok := m[key].(float64); ok {
		return int64(val)
	}
	return 0
}

func getStringFromMap(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getTimeFromMap(m map[string]interface{}, key string) time.Time {
	if val, ok := m[key].(time.Time); ok {
		return val
	}
	if val, ok := m[key].(string); ok {
		if t, err := time.Parse(time.RFC3339, val); err == nil {
			return t
		}
	}
	return time.Time{}
}

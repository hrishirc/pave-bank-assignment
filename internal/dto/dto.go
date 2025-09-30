package dto

import (
	"pave-bank-assignment/internal/model"
	"time"
)

// API Request/Response types for Encore endpoints

// Bill creation
type CreateBillRequest struct {
	CustomerID string         `json:"customer_id"`
	Currency   model.Currency `json:"currency"`
}

type CreateBillResponse struct {
	BillID     string           `json:"bill_id"`
	CustomerID string           `json:"customer_id"`
	Currency   model.Currency   `json:"currency"`
	Status     model.BillStatus `json:"status"`
	CreatedAt  time.Time        `json:"created_at"`
}

// Line item addition
type AddLineItemRequest struct {
	Description string         `json:"description"`
	Amount      int64          `json:"amount"` // Amount in smallest currency units
	Currency    model.Currency `json:"currency"`
	Type        string         `json:"type"` // e.g., "transaction_fee", "service_fee"
}

type AddLineItemResponse struct {
	LineItemID  string       `json:"line_item_id"`
	Description string       `json:"description"`
	Amount      *model.Money `json:"current_total"` // Updated bill total after addition
}

// Bill closure
type CloseBillRequest struct{} // Empty for now, could add notes/metadata later

type CloseBillResponse struct {
	BillID     string           `json:"bill_id"`
	CustomerID string           `json:"customer_id"`
	Status     model.BillStatus `json:"status"`
	Total      *model.Money     `json:"total"`
	LineItems  []BillLineItem   `json:"line_items"`
	ClosedAt   *time.Time       `json:"closed_at"`
}

// Bill listing and retrieval
type GetBillsResponse struct {
	Bills []BillSummary `json:"bills"`
	Count int           `json:"count"`
}

type BillSummary struct {
	ID         string           `json:"id"`
	CustomerID string           `json:"customer_id"`
	Currency   model.Currency   `json:"currency"`
	Status     model.BillStatus `json:"status"`
	Total      *model.Money     `json:"total"`
	CreatedAt  time.Time        `json:"created_at"`
	ClosedAt   *time.Time       `json:"closed_at,omitempty"`
}

type GetBillResponse struct {
	Bill      BillSummary    `json:"bill"`
	LineItems []BillLineItem `json:"line_items"`
}

type BillLineItem struct {
	ID          string       `json:"id"`
	Description string       `json:"description"`
	Amount      *model.Money `json:"amount"`
	Timestamp   time.Time    `json:"timestamp"`
	Type        string       `json:"type"`
}

// Health check response
type HealthResponse struct {
	Status string `json:"status"`
}

// WorkflowStateResponse provides detailed information about the current state of a billing workflow
type WorkflowStateResponse struct {
	BillingClosed              bool                    `json:"billing_closed"`
	CanWorkflowClose           bool                    `json:"can_workflow_close"`
	DependentActivitiesCount   int                     `json:"dependent_activities_count"`
	IndependentActivitiesCount int                     `json:"independent_activities_count"`
	BillStatus                 string                  `json:"bill_status"`
	BillID                     string                  `json:"bill_id"`
	CustomerID                 string                  `json:"customer_id"`
	TotalAmount                int64                   `json:"total_amount"`
	TotalCurrency              string                  `json:"total_currency"`
	LineItemsCount             int                     `json:"line_items_count"`
	Version                    int                     `json:"version"`
	LastUpdate                 time.Time               `json:"last_update"`
	ActivityManager            *ActivityManagerDetails `json:"activity_manager,omitempty"`
}

// ActivityManagerDetails provides information about the workflow's activity execution state
type ActivityManagerDetails struct {
	DependentQueueEmpty    bool `json:"dependent_queue_empty"`
	IndependentComplete    bool `json:"independent_complete"`
	CurrentDependentFuture bool `json:"current_dependent_future"`
}

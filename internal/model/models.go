package model

import (
	"fmt"
	"time"

	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/util"
)

// TODO: Import workflow package when needed for Future type assertions in workflow.go

// BillStatus represents the lifecycle state of a bill
type BillStatus string

// Bill represents a monthly billing period
type Bill struct {
	ID         string     `json:"id"`
	CustomerID string     `json:"customer_id"`
	Currency   Currency   `json:"currency"`
	Status     BillStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ClosedAt   *time.Time `json:"closed_at,omitempty"`
}

// LineItem represents an individual fee entry in a bill
type LineItem struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Amount      *Money    `json:"amount"`
	Timestamp   time.Time `json:"timestamp"`
	Type        string    `json:"type"` // e.g., "transaction_fee", "service_fee", etc.
}

// BillWorkflowState represents the complete state of a billing workflow
type BillWorkflowState struct {
	Bill          *Bill       `json:"bill"`
	LineItems     []*LineItem `json:"line_items"`
	Total         *Money      `json:"total"`
	LastUpdate    time.Time   `json:"last_update"`
	Version       int         `json:"version"` // For optimistic concurrency
	BillingClosed bool        `json:"billing_closed"`

	// Activity execution state - managed by ActivityQueueManager
	ActivityManager *ActivityQueueManager `json:"activity_manager"`
}

// NewBill creates a new bill instance
func NewBill(customerID string, currency Currency, createdAt time.Time) (*Bill, error) {
	return NewBillWithID(customerID, currency, createdAt, "")
}

// NewBillWithID creates a new bill instance with a specific ID
func NewBillWithID(customerID string, currency Currency, createdAt time.Time, billID string) (*Bill, error) {
	if customerID == "" {
		return nil, fmt.Errorf("customer ID cannot be empty")
	}
	if currency != constants.CurrencyGEL && currency != constants.CurrencyUSD {
		return nil, fmt.Errorf("unsupported currency: %s", currency)
	}

	// Use provided billID or generate one
	id := billID
	if id == "" {
		id = generateBillID(customerID, createdAt)
	}

	return &Bill{
		ID:         id,
		CustomerID: customerID,
		Currency:   currency,
		Status:     constants.BillStatusOpen,
		CreatedAt:  createdAt,
	}, nil
}

// NewLineItem creates a new line item
func NewLineItem(description string, amount *Money, itemType string, timestamp time.Time) (*LineItem, error) {
	if description == "" {
		return nil, fmt.Errorf("description cannot be empty")
	}
	if itemType == "" {
		return nil, fmt.Errorf("type cannot be empty")
	}
	if amount == nil {
		return nil, fmt.Errorf("amount cannot be nil")
	}
	if amount.Amount < 0 {
		return nil, fmt.Errorf("amount cannot be negative")
	}

	return &LineItem{
		ID:          generateLineItemID(timestamp), // Placeholder - will implement
		Description: description,
		Amount:      amount,
		Timestamp:   timestamp,
		Type:        itemType,
	}, nil
}

// NewBillWorkflowState creates initial workflow state for a new bill
func NewBillWorkflowState(bill *Bill, lastUpdate time.Time) (*BillWorkflowState, error) {
	total, err := NewMoney(0, bill.Currency)
	if err != nil {
		return nil, fmt.Errorf("failed to create initial total: %w", err)
	}
	return &BillWorkflowState{
		Bill:            bill,
		LineItems:       make([]*LineItem, 0),
		Total:           total,
		LastUpdate:      lastUpdate,
		Version:         1,
		ActivityManager: NewActivityQueueManager(), // Will be initialized later to avoid circular dependency
	}, nil
}

// AddLineItem adds a line item to the workflow state
func (state *BillWorkflowState) AddLineItem(item *LineItem, lastUpdate time.Time) error {
	// Validate currency consistency
	if item.Amount.Currency != state.Total.Currency {
		return util.ErrCurrencyMismatch
	}

	// Add item to list
	state.LineItems = append(state.LineItems, item)

	// Update total
	err := state.Total.Add(item.Amount)
	if err != nil {
		return err
	}

	state.LastUpdate = lastUpdate
	state.Version++
	return nil
}

// CloseBill closes the bill and sets the final total
func (state *BillWorkflowState) CloseBill(closeTime time.Time) error {
	if state.Bill.Status == constants.BillStatusClosed {
		return util.ErrBillAlreadyClosed
	}

	state.Bill.Status = constants.BillStatusClosed
	state.Bill.ClosedAt = &closeTime
	state.BillingClosed = true
	state.LastUpdate = closeTime
	state.Version++
	return nil
}

// GetLineItemCount returns the number of line items
func (state *BillWorkflowState) GetLineItemCount() int {
	return len(state.LineItems)
}

// ValidateState validates the integrity of the workflow state
func (state *BillWorkflowState) ValidateState() error {
	if state.Bill == nil {
		return util.ErrInvalidState
	}

	// Validate currency consistency
	if state.Total.Currency != state.Bill.Currency {
		return util.ErrCurrencyMismatch
	}

	// Validate line items currency
	for _, item := range state.LineItems {
		if item.Amount.Currency != state.Total.Currency {
			return util.ErrCurrencyMismatch
		}
	}

	// Validate total calculation
	expectedTotal, _ := NewMoney(0, state.Total.Currency)
	for _, item := range state.LineItems {
		err := expectedTotal.Add(item.Amount)
		if err != nil {
			return err
		}
	}

	if !expectedTotal.Equal(state.Total) {
		return util.ErrTotalMismatch
	}

	return nil
}

// Activity management convenience methods that delegate to ActivityQueueManager

// AddDependentActivity forwards to ActivityQueueManager
func (state *BillWorkflowState) AddDependentActivity(activityFunc interface{}, activityName string, params interface{}) {
	if state.ActivityManager != nil {
		state.ActivityManager.AddDependentActivity(activityFunc, activityName, params)
	}
}

func (state *BillWorkflowState) DequeueDependentActivity() (DependentActivityItem, bool) {
	if state.ActivityManager != nil {
		return state.ActivityManager.DequeueDependentActivity()
	}
	return DependentActivityItem{}, false
}

func (state *BillWorkflowState) GetNextDependentActivity() (DependentActivityItem, bool) {
	if state.ActivityManager != nil {
		return state.ActivityManager.GetNextDependentActivity()
	}
	return DependentActivityItem{}, false
}

func (state *BillWorkflowState) IsDependentActivitiesQueueEmpty() bool {
	if state.ActivityManager != nil {
		return state.ActivityManager.IsDependentActivitiesQueueEmpty()
	}
	return true
}

func (state *BillWorkflowState) GetDependentActivitiesCount() int {
	if state.ActivityManager != nil {
		return state.ActivityManager.GetDependentActivitiesCount()
	}
	return 0
}

func (state *BillWorkflowState) AddIndependentActivity(activityFunc interface{}, activityName string, params interface{}, future interface{}, startTime time.Time) {
	if state.ActivityManager != nil {
		state.ActivityManager.AddIndependentActivity(activityFunc, activityName, params, future, startTime)
	}
}

func (state *BillWorkflowState) AddIndependentActivityFuture(future interface{}, activityName string, startTime time.Time) {
	if state.ActivityManager != nil {
		state.ActivityManager.AddIndependentActivityFuture(future, activityName, startTime)
	}
}

func (state *BillWorkflowState) RemoveIndependentActivityFuture(index int) {
	if state.ActivityManager != nil {
		state.ActivityManager.RemoveIndependentActivityFuture(index)
	}
}

func (state *BillWorkflowState) CleanupCompletedIndependentActivities() int {
	if state.ActivityManager != nil {
		return state.ActivityManager.CleanupCompletedIndependentActivities()
	}
	return 0
}

func (state *BillWorkflowState) AreAllIndependentActivitiesComplete() bool {
	if state.ActivityManager != nil {
		return state.ActivityManager.AreAllIndependentActivitiesComplete()
	}
	return true
}

func (state *BillWorkflowState) GetIndependentActivitiesCount() int {
	if state.ActivityManager != nil {
		return state.ActivityManager.GetIndependentActivitiesCount()
	}
	return 0
}

func (state *BillWorkflowState) GetIndependentActivityInfo(activityName string) (IndependentActivityItem, bool) {
	if state.ActivityManager != nil {
		return state.ActivityManager.GetIndependentActivityInfo(activityName)
	}
	return IndependentActivityItem{}, false
}

func (state *BillWorkflowState) GetIndependentActivityFuture(activityName string) (interface{}, bool) {
	if state.ActivityManager != nil {
		return state.ActivityManager.GetIndependentActivityFuture(activityName)
	}
	return nil, false
}

func (state *BillWorkflowState) RemoveIndependentActivity(activityName string) {
	if state.ActivityManager != nil {
		state.ActivityManager.RemoveIndependentActivity(activityName)
	}
}

func (state *BillWorkflowState) AddIndependentActivitiesBulk(activities []IndependentActivityItem, futures []*IndependentActivityFuture) {
	if state.ActivityManager != nil {
		state.ActivityManager.AddIndependentActivitiesBulk(activities, futures)
	}
}

func (state *BillWorkflowState) CanWorkflowClose() bool {
	if state.ActivityManager != nil {
		return state.ActivityManager.CanWorkflowClose()
	}
	return true
}

// Placeholder ID generation functions
func generateBillID(customerID string, createdAt time.Time) string {
	// Use the same format as workflow ID: bill-{customerID}-{YYYY-MM}
	return "bill-" + customerID + "-" + createdAt.Format("2006-01")
}

func generateLineItemID(timestamp time.Time) string {
	// Generate unique ID using timestamp and nanoseconds for better uniqueness
	return fmt.Sprintf("item-%d", timestamp.UnixNano())
}

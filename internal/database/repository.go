package database

import (
	"context"
	"fmt"
	"pave-bank-assignment/internal/model"
)

// BillRepository defines operations for bill persistence
type BillRepository interface {
	// Create creates a new bill
	Create(ctx context.Context, bill *model.Bill) error

	// GetByID retrieves a bill by ID
	GetByID(ctx context.Context, id string) (*model.BillWorkflowState, error)

	// Update updates an existing bill
	Update(ctx context.Context, bill *model.Bill) error

	// Delete marks a bill as deleted (soft delete)
	Delete(ctx context.Context, id string) error

	// ListBills lists bills with pagination and filtering
	ListBills(ctx context.Context, filter BillFilter) ([]*model.BillWorkflowState, error)

	// AddLineItem adds a line item to a bill
	AddLineItem(ctx context.Context, billID string, item *model.LineItem) error

	// UpdateLineItem updates a line item
	UpdateLineItem(ctx context.Context, billID, itemID string, item *model.LineItem) error

	// RemoveLineItem removes a line item
	RemoveLineItem(ctx context.Context, billID, itemID string) error
}

// BillFilter defines filtering options for bill listing
type BillFilter struct {
	CustomerID *string
	Currency   *model.Currency
	Status     *model.BillStatus
	Limit      int
	Offset     int
}

// globalRepositoryImpl implements BillRepository using global DB
type globalRepositoryImpl struct{}

// NewBillRepository creates a new bill repository
func NewBillRepository() BillRepository {
	return &globalRepositoryImpl{}
}

// Create creates a new bill
func (r *globalRepositoryImpl) Create(ctx context.Context, bill *model.Bill) error {
	return SyncBillToDatabase(bill)
}

// GetByID retrieves a bill by ID
func (r *globalRepositoryImpl) GetByID(ctx context.Context, id string) (*model.BillWorkflowState, error) {
	return GetBillFromDatabase(id)
}

// Update updates an existing bill
func (r *globalRepositoryImpl) Update(ctx context.Context, bill *model.Bill) error {
	return SyncBillToDatabase(bill)
}

// Delete marks a bill as deleted (soft delete)
func (r *globalRepositoryImpl) Delete(ctx context.Context, id string) error {
	// For now, this is a placeholder. In a real system, you'd mark as deleted
	return fmt.Errorf("delete operation not implemented")
}

// ListBills lists bills with pagination and filtering
func (r *globalRepositoryImpl) ListBills(ctx context.Context, filter BillFilter) ([]*model.BillWorkflowState, error) {
	bills, err := ListBillsFromDatabase()
	if err != nil {
		return nil, err
	}

	// Convert to []*model.BillWorkflowState
	result := make([]*model.BillWorkflowState, len(bills))
	for i := range bills {
		result[i] = &bills[i]
	}
	return result, nil
}

// AddLineItem adds a line item to a bill
func (r *globalRepositoryImpl) AddLineItem(ctx context.Context, billID string, item *model.LineItem) error {
	return SyncLineItemToDatabase(item, billID)
}

// UpdateLineItem updates a line item
func (r *globalRepositoryImpl) UpdateLineItem(ctx context.Context, billID, itemID string, item *model.LineItem) error {
	// For now, just sync again. In a real system, you'd update existing
	return SyncLineItemToDatabase(item, billID)
}

// RemoveLineItem removes a line item
func (r *globalRepositoryImpl) RemoveLineItem(ctx context.Context, billID, itemID string) error {
	// Placeholder - in a real system, you'd have delete operations
	return fmt.Errorf("remove line item operation not implemented")
}

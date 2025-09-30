package pave_activity

import (
	"context"

	"pave-bank-assignment/internal/database"
	"pave-bank-assignment/internal/model"

	"go.temporal.io/sdk/activity"
)

// SyncBillToDatabaseActivity creates a bill record in SQLite
func SyncBillToDatabaseActivity(ctx context.Context, bill *model.Bill) error {
	logger := activity.GetLogger(ctx)

	if bill == nil {
		logger.Error("Bill is nil, skipping sync")
		return nil
	}

	if syncErr := database.SyncBillToDatabase(bill); syncErr != nil {
		logger.Error("Failed to sync bill to database", "bill_id", bill.ID, "error", syncErr)
		return syncErr
	}

	logger.Info("Successfully synced bill to database", "bill_id", bill.ID)
	return nil
}

// SyncLineItemToDatabaseActivity adds/updates a line item in SQLite
func SyncLineItemToDatabaseActivity(ctx context.Context, params *LineItemSyncParams) error {
	logger := activity.GetLogger(ctx)

	if params == nil || params.LineItem == nil {
		logger.Error("LineItemSyncParams is nil or LineItem is nil, skipping sync")
		return nil
	}

	if syncErr := database.SyncLineItemToDatabase(params.LineItem, params.BillID); syncErr != nil {
		logger.Error("Failed to sync line item to database",
			"line_item_id", params.LineItem.ID, "bill_id", params.BillID, "error", syncErr)
		return syncErr
	}

	logger.Info("Successfully synced line item to database",
		"line_item_id", params.LineItem.ID, "bill_id", params.BillID)
	return nil
}

// LineItemSyncParams represents parameters for line item sync activity
type LineItemSyncParams struct {
	LineItem *model.LineItem `json:"line_item"`
	BillID   string          `json:"bill_id"`
}

// RegisterActivities registers all DB synchronization activities with Temporal
func RegisterActivities() {
	// Register activity functions
	// Note: Activities will be registered with Temporal client in main.go
}

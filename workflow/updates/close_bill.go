package updates

import (
	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/model"
	"pave-bank-assignment/internal/util"
	"pave-bank-assignment/workflow/pave_activity"

	"time"

	"go.temporal.io/sdk/workflow"
)

// CloseBillUpdateParams represents the parameters for the CloseBill update
type CloseBillUpdateParams struct {
	CloseTimestamp time.Time `json:"close_timestamp"`
}

// CloseBillUpdateResult represents the result of the CloseBill update
type CloseBillUpdateResult struct {
	BillID     string            `json:"bill_id"`
	CustomerID string            `json:"customer_id"`
	Status     string            `json:"status"`
	Total      *model.Money      `json:"total"`
	LineItems  []*model.LineItem `json:"line_items"`
	ClosedAt   *time.Time        `json:"closed_at"`
}

// SetupCloseBillUpdateHandler configures the workflow update handler for closing bills
func SetupCloseBillUpdateHandler(ctx workflow.Context, ctrlCh workflow.Channel, workflowState *model.BillWorkflowState) error {
	return workflow.SetUpdateHandler(ctx, constants.UpdateCloseBill, func(ctx workflow.Context, params CloseBillUpdateParams) (*CloseBillUpdateResult, error) {
		logger := workflow.GetLogger(ctx)

		logger.Info("CloseBill update handler invoked",
			"bill_id", workflowState.Bill.ID,
			"customer_id", workflowState.Bill.CustomerID,
			"close_timestamp", params.CloseTimestamp,
			"current_bill_status", workflowState.Bill.Status,
			"current_total", workflowState.Total.String(),
			"current_line_item_count", workflowState.GetLineItemCount(),
			"billing_closed_flag", workflowState.BillingClosed)

		// Check if bill is already closed
		if workflowState.Bill.Status == constants.BillStatusClosed {
			logger.Error("Cannot close already closed bill",
				"bill_id", workflowState.Bill.ID,
				"current_status", workflowState.Bill.Status,
				"close_timestamp", params.CloseTimestamp)
			return nil, util.ErrBillAlreadyClosed
		}

		logger.Info("Bill status validation passed - bill is not closed")

		// Close the bill
		logger.Info("Closing bill",
			"bill_id", workflowState.Bill.ID,
			"previous_status", workflowState.Bill.Status,
			"close_timestamp", params.CloseTimestamp)

		err := workflowState.CloseBill(params.CloseTimestamp)
		if err != nil {
			logger.Error("Failed to close bill",
				"error", err,
				"bill_id", workflowState.Bill.ID,
				"close_timestamp", params.CloseTimestamp)
			return nil, err
		}

		logger.Info("Bill closure state updated",
			"bill_id", workflowState.Bill.ID,
			"new_status", workflowState.Bill.Status,
			"closed_at", workflowState.Bill.ClosedAt,
			"billing_closed_flag", workflowState.BillingClosed)

		logger.Info("Bill closed successfully via update",
			"bill_id", workflowState.Bill.ID,
			"customer_id", workflowState.Bill.CustomerID,
			"final_total", workflowState.Total.String(),
			"line_item_count", workflowState.GetLineItemCount(),
			"closed_at", workflowState.Bill.ClosedAt)

		// Add bill closure sync as a dependent activity (will be executed sequentially)
		logger.Info("Adding bill closure sync activity to dependent activities",
			"bill_id", workflowState.Bill.ID,
			"activity_name", "SyncBillToDatabaseActivity")

		workflowState.AddDependentActivity(pave_activity.SyncBillToDatabaseActivity, "SyncBillToDatabaseActivity", workflowState.Bill)

		logger.Info("Bill closure sync activity added to dependent activities",
			"activity_name", "SyncBillToDatabaseActivity",
			"bill_id", workflowState.Bill.ID,
			"total_dependent_activities", workflowState.GetDependentActivitiesCount())

		// Return the final bill state
		logger.Info("Preparing close bill result",
			"bill_id", workflowState.Bill.ID,
			"customer_id", workflowState.Bill.CustomerID,
			"status", workflowState.Bill.Status,
			"total", workflowState.Total.String(),
			"line_items_count", len(workflowState.LineItems),
			"closed_at", workflowState.Bill.ClosedAt)

		result := &CloseBillUpdateResult{
			BillID:     workflowState.Bill.ID,
			CustomerID: workflowState.Bill.CustomerID,
			Status:     string(workflowState.Bill.Status),
			Total:      workflowState.Total,
			LineItems:  workflowState.LineItems, // Return copy of line items
			ClosedAt:   workflowState.Bill.ClosedAt,
		}

		logger.Info("CloseBill update handler completed successfully",
			"bill_id", result.BillID,
			"customer_id", result.CustomerID,
			"final_status", result.Status,
			"final_total", result.Total.String(),
			"line_items_returned", len(result.LineItems),
			"closed_at", result.ClosedAt)

		ctrlCh.Send(ctx, "wake") // unblocks the selector in the main branch

		return result, nil
	})
}

package queries

import (
	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/model"

	"go.temporal.io/sdk/workflow"
)

// setupQueryHandlers configures workflow query handlers
func SetupQueryHandlers(ctx workflow.Context, workflowState *model.BillWorkflowState) {
	// Query handler for getting bill status and summary
	workflow.SetQueryHandler(ctx, constants.QueryGetBillSummary, func() (*model.BillWorkflowState, error) {
		// Return a copy to prevent external mutation
		return workflowState, nil
	})

	// Query handler for getting current total
	workflow.SetQueryHandler(ctx, constants.QueryGetBillTotal, func() (*model.Money, error) {
		return workflowState.Total, nil
	})

	// Query handler for listing line items
	workflow.SetQueryHandler(ctx, constants.QueryGetLineItems, func() ([]*model.LineItem, error) {
		// Return a copy of the line items slice
		items := make([]*model.LineItem, len(workflowState.LineItems))
		copy(items, workflowState.LineItems)
		return items, nil
	})

	// Query handler for getting bill details
	workflow.SetQueryHandler(ctx, constants.QueryGetBill, func() (*model.Bill, error) {
		return workflowState.Bill, nil
	})

	// Query handler for getting detailed workflow state
	workflow.SetQueryHandler(ctx, "GetWorkflowStateDetails", func() (map[string]interface{}, error) {
		details := map[string]interface{}{
			"billing_closed":               workflowState.BillingClosed,
			"can_workflow_close":           workflowState.CanWorkflowClose(),
			"dependent_activities_count":   workflowState.GetDependentActivitiesCount(),
			"independent_activities_count": workflowState.GetIndependentActivitiesCount(),
			"bill_status":                  workflowState.Bill.Status,
			"bill_id":                      workflowState.Bill.ID,
			"customer_id":                  workflowState.Bill.CustomerID,
			"total_amount":                 workflowState.Total.Amount,
			"total_currency":               workflowState.Total.Currency,
			"line_items_count":             len(workflowState.LineItems),
			"version":                      workflowState.Version,
			"last_update":                  workflowState.LastUpdate,
		}

		// Add activity manager details if available
		if workflowState.ActivityManager != nil {
			details["activity_manager"] = map[string]interface{}{
				"dependent_queue_empty":    workflowState.ActivityManager.IsDependentActivitiesQueueEmpty(),
				"independent_complete":     workflowState.ActivityManager.AreAllIndependentActivitiesComplete(),
				"current_dependent_future": workflowState.ActivityManager.CurrentDependentFuture != nil,
			}
		}

		return details, nil
	})
}

package core

import (
	"time"

	"pave-bank-assignment/internal/model"
	"pave-bank-assignment/workflow/pave_activity"
	"pave-bank-assignment/workflow/pave_activity/background"
	"pave-bank-assignment/workflow/queries"
	"pave-bank-assignment/workflow/signals"
	"pave-bank-assignment/workflow/updates"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

//// Temporal workflow declarations for compilation - these are registered in the main function

// MonthlyBillingWorkflowParams contains the parameters for starting a billing workflow
type MonthlyBillingWorkflowParams struct {
	CustomerID string         `json:"customer_id"`
	Currency   model.Currency `json:"currency"`
	BillPeriod string         `json:"bill_period"` // e.g., "2025-09"
}

// MonthlyBillingWorkflow is the main Temporal workflow function
func MonthlyBillingWorkflow(ctx workflow.Context, params MonthlyBillingWorkflowParams) (*model.BillWorkflowState, error) {
	logger := workflow.GetLogger(ctx)

	// Setup workflow options
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 30,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: time.Second,
			MaximumInterval: time.Minute,
			MaximumAttempts: 0, // Retry indefinitely until success
		},
	})

	// Create initial bill and workflow state
	now := workflow.Now(ctx)
	workflowID := workflow.GetInfo(ctx).WorkflowExecution.ID
	bill, err := model.NewBillWithID(params.CustomerID, params.Currency, now, workflowID)
	if err != nil {
		logger.Error("Failed to create bill", "error", err)
		return nil, err
	}
	workflowState, err := model.NewBillWorkflowState(bill, now)
	if err != nil {
		logger.Error("Failed to create workflow state", "error", err)
		return nil, err
	}

	// Initialize activity service
	activityService := background.NewActivityService()

	logger.Info("Starting monthly billing workflow",
		"customer_id", params.CustomerID,
		"currency", params.Currency,
		"bill_period", params.BillPeriod,
		"bill_id", bill.ID)

	// Add initial bill sync as a dependent activity (will be executed sequentially)
	workflowState.AddDependentActivity(pave_activity.SyncBillToDatabaseActivity, "SyncBillToDatabaseActivity", bill)

	// Set up query handlers
	queries.SetupQueryHandlers(ctx, workflowState)

	selector := workflow.NewSelector(ctx)

	ctrlCh := workflow.NewChannel(ctx)

	selector.AddReceive(ctrlCh, func(c workflow.ReceiveChannel, more bool) {
		var msg string
		c.Receive(ctx, &msg)
		logger.Info("selector unblocked by ctrlCh", "msg", msg)
		// handle wake-up
	})

	// Set up update handlers
	logger.Info("Setting up workflow update handlers")
	updates.SetupUpdateHandlers(ctx, ctrlCh, workflowState)
	logger.Info("Workflow update handlers setup completed")

	// Main workflow loop - handle signals, futures, and execute activities until billing period ends

	// Set up signal handlers
	signals.SetupSignalHandlers(ctx, selector, workflowState)

	for {
		// Check if we should exit the loop
		billingClosed := workflowState.BillingClosed
		canClose := workflowState.CanWorkflowClose()
		shouldContinue := !billingClosed || !canClose

		logger.Info("Workflow loop condition check",
			"billing_closed", billingClosed,
			"can_workflow_close", canClose,
			"should_continue", shouldContinue,
			"dependent_activities_count", workflowState.GetDependentActivitiesCount())

		if !shouldContinue {
			logger.Info("Exiting workflow loop - conditions met for closure")
			break
		}

		// Execute activity cycle - handles both dependent and independent activities
		err := activityService.ExecuteActivityCycle(ctx, workflowState, selector)
		if err != nil {
			logger.Error("Failed to execute activity cycle", "error", err)
			return nil, err
		}

		// Wait for next signal or future completion
		logger.Info("Waiting for next signal or future completion",
			"bill_id", bill.ID,
			"dependent_activities_count", workflowState.GetDependentActivitiesCount(),
			"billing_closed", workflowState.BillingClosed)

		selector.Select(ctx)

		logger.Info("Selector returned - processing next iteration",
			"bill_id", bill.ID,
			"dependent_activities_count", workflowState.GetDependentActivitiesCount(),
			"billing_closed", workflowState.BillingClosed)
	}

	logger.Info("Monthly billing workflow completed",
		"bill_id", bill.ID,
		"customer_id", params.CustomerID,
		"final_total", workflowState.Total.String(),
		"billing_closed", workflowState.BillingClosed,
		"can_workflow_close", workflowState.CanWorkflowClose())

	return workflowState, nil
}

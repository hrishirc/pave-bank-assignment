package updates

import (
	"pave-bank-assignment/internal/model"

	"go.temporal.io/sdk/workflow"
)

// setupUpdateHandlers configures workflow update handlers by registering individual update handlers
func SetupUpdateHandlers(ctx workflow.Context, ctrlCh workflow.Channel, workflowState *model.BillWorkflowState) {
	logger := workflow.GetLogger(ctx)

	logger.Info("Setting up workflow update handlers",
		"bill_id", workflowState.Bill.ID,
		"customer_id", workflowState.Bill.CustomerID,
		"current_status", workflowState.Bill.Status)

	// Setup add line item update handler
	logger.Info("Registering add line item update handler")
	if err := SetupAddLineItemUpdateHandler(ctx, ctrlCh, workflowState); err != nil {
		logger.Error("Failed to set add line item update handler", "error", err)
	} else {
		logger.Info("Successfully registered add line item update handler")
	}

	// Setup close bill update handler
	logger.Info("Registering close bill update handler")
	if err := SetupCloseBillUpdateHandler(ctx, ctrlCh, workflowState); err != nil {
		logger.Error("Failed to set close bill update handler", "error", err)
	} else {
		logger.Info("Successfully registered close bill update handler")
	}

	logger.Info("All workflow update handlers registered successfully")
}

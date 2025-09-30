package signals

import (
	"pave-bank-assignment/internal/model"

	"go.temporal.io/sdk/workflow"
)

// CloseBillingSignal represents a signal to close the billing period
// DEPRECATED: No longer used - CloseBill now handled via UpdateCloseBill update handler
// type CloseBillingSignal struct {
// 	CloseTimestamp time.Time `json:"close_timestamp"`
// }

// setupSignalHandlers configures workflow signal handlers
// Note: CloseBillingSignal is no longer used - now handled via UpdateCloseBill update handler
func SetupSignalHandlers(ctx workflow.Context, selector workflow.Selector, workflowState *model.BillWorkflowState) {
	// No signal handlers are currently active - CloseBill moved to Updates
	// This function is kept for future signal handler additions
}

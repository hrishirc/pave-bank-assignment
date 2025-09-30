package updates

import (
	"pave-bank-assignment/internal/constants"
	"pave-bank-assignment/internal/model"
	"pave-bank-assignment/internal/util"
	activity "pave-bank-assignment/workflow/pave_activity"

	"go.temporal.io/sdk/workflow"
)

// AddLineItemUpdateParams represents the parameters for the AddLineItem update
type AddLineItemUpdateParams struct {
	Description string         `json:"description"`
	Amount      int64          `json:"amount"`
	Currency    model.Currency `json:"currency"`
	Type        string         `json:"type"`
}

// AddLineItemUpdateResult represents the result of the AddLineItem update
type AddLineItemUpdateResult struct {
	LineItemID string       `json:"line_item_id"`
	Total      *model.Money `json:"total"`
}

// SetupAddLineItemUpdateHandler configures the workflow update handler for adding line items
func SetupAddLineItemUpdateHandler(ctx workflow.Context, ctrlCh workflow.Channel, workflowState *model.BillWorkflowState) error {
	return workflow.SetUpdateHandler(ctx, constants.UpdateAddLineItem, func(ctx workflow.Context, params AddLineItemUpdateParams) (*AddLineItemUpdateResult, error) {
		logger := workflow.GetLogger(ctx)

		logger.Info("AddLineItem update handler invoked",
			"bill_id", workflowState.Bill.ID,
			"customer_id", workflowState.Bill.CustomerID,
			"description", params.Description,
			"amount", params.Amount,
			"currency", params.Currency,
			"type", params.Type,
			"current_bill_status", workflowState.Bill.Status,
			"current_total", workflowState.Total.String(),
			"current_line_item_count", workflowState.GetLineItemCount())

		// Check if bill is already closed
		if workflowState.Bill.Status == constants.BillStatusClosed {
			logger.Error("Cannot add line item to closed bill",
				"bill_id", workflowState.Bill.ID,
				"bill_status", workflowState.Bill.Status)
			return nil, util.ErrBillAlreadyClosed
		}

		logger.Info("Bill status validation passed - bill is not closed")

		// Validate parameters
		if params.Amount <= 0 {
			logger.Error("Invalid amount in update",
				"amount", params.Amount,
				"description", params.Description)
			return nil, util.ErrNegativeAmount
		}

		logger.Info("Amount validation passed", "amount", params.Amount)

		// Validate that the provided currency matches the bill currency
		if params.Currency != workflowState.Bill.Currency {
			logger.Error("Currency mismatch in update - provided currency does not match bill currency",
				"provided_currency", params.Currency,
				"bill_currency", workflowState.Bill.Currency,
				"description", params.Description)
			return nil, util.ErrCurrencyMismatch
		}

		logger.Info("Currency validation passed",
			"currency", params.Currency,
			"matches_bill_currency", true)

		// Create money object and line item
		logger.Info("Creating money object", "amount", params.Amount, "currency", params.Currency)
		amount, err := model.NewMoney(params.Amount, params.Currency)
		if err != nil {
			logger.Error("Failed to create money object",
				"error", err,
				"amount", params.Amount,
				"currency", params.Currency)
			return nil, err
		}

		logger.Info("Money object created successfully", "money_string", amount.String())

		logger.Info("Creating line item",
			"description", params.Description,
			"amount", amount.String(),
			"type", params.Type)
		now := workflow.Now(ctx)
		lineItem, err := model.NewLineItem(params.Description, amount, params.Type, now)
		if err != nil {
			logger.Error("Failed to create line item",
				"error", err,
				"description", params.Description)
			return nil, err
		}

		logger.Info("Line item created",
			"line_item_id", lineItem.ID,
			"line_item_description", lineItem.Description,
			"line_item_amount", lineItem.Amount.String(),
			"line_item_type", lineItem.Type)

		// Add line item to workflow state
		logger.Info("Adding line item to workflow state", "line_item_id", lineItem.ID)
		err = workflowState.AddLineItem(lineItem, now)
		if err != nil {
			logger.Error("Failed to add line item to workflow state",
				"error", err,
				"line_item_id", lineItem.ID,
				"description", lineItem.Description)
			return nil, err
		}

		logger.Info("Line item added to workflow state successfully",
			"line_item_id", lineItem.ID,
			"new_total", workflowState.Total.String(),
			"new_line_item_count", workflowState.GetLineItemCount())

		logger.Info("Line item added successfully via update",
			"line_item_id", lineItem.ID,
			"current_total", workflowState.Total.String(),
			"line_item_count", workflowState.GetLineItemCount())

		// Add line item sync as a dependent activity (will be executed sequentially)
		logger.Info("Adding line item sync activity to dependent activities",
			"line_item_id", lineItem.ID,
			"bill_id", workflowState.Bill.ID)

		syncParams := &activity.LineItemSyncParams{
			LineItem: lineItem,
			BillID:   workflowState.Bill.ID,
		}
		workflowState.AddDependentActivity(activity.SyncLineItemToDatabaseActivity, "SyncLineItemToDatabaseActivity", syncParams)

		logger.Info("Line item sync activity added to dependent activities",
			"activity_name", "SyncLineItemToDatabaseActivity",
			"line_item_id", lineItem.ID,
			"total_dependent_activities", workflowState.GetDependentActivitiesCount())

		// Return the result
		result := &AddLineItemUpdateResult{
			LineItemID: lineItem.ID,
			Total:      workflowState.Total,
		}

		logger.Info("AddLineItem update handler completed successfully",
			"line_item_id", result.LineItemID,
			"final_total", result.Total.String())

		ctrlCh.Send(ctx, "wake") // unblocks the selector in the main branch

		return result, nil
	})
}

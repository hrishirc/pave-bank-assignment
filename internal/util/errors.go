package util

import "errors"

var (
	// Bill-related errors
	ErrBillNotFound      = errors.New("bill not found")
	ErrBillAlreadyClosed = errors.New("bill is already closed")
	ErrBillAlreadyOpen   = errors.New("bill is already open")

	// Line item errors
	ErrInvalidLineItem  = errors.New("invalid line item")
	ErrLineItemNotFound = errors.New("line item not found")

	// Currency and money errors
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrNegativeAmount   = errors.New("amount cannot be negative")

	// Workflow and state errors
	ErrInvalidState      = errors.New("invalid workflow state")
	ErrTotalMismatch     = errors.New("calculated total does not match stored total")
	ErrWorkflowNotFound  = errors.New("workflow not found")
	ErrWorkflowRunning   = errors.New("workflow is still running")
	ErrWorkflowCompleted = errors.New("workflow is already completed")

	// Validation errors
	ErrInvalidCustomerID  = errors.New("invalid customer ID")
	ErrInvalidBillID      = errors.New("invalid bill ID")
	ErrInvalidDescription = errors.New("invalid description")

	// API errors
	ErrInvalidRequest = errors.New("invalid request")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
)

package constants

// Date Formats
const (
	DateFormatYearMonth = "2006-01" // Format for year-month dates like bill periods
)

// Task Queue Names
const (
	TaskQueueBilling = "billing" // Task queue for billing workflows
)

// Bill Status Values
const (
	BillStatusOpen   = "OPEN"   // Bill status when open/pending
	BillStatusClosed = "CLOSED" // Bill status when closed/finalized
)

// Currency Values
const (
	CurrencyGEL = "GEL" // Georgian Lari currency
	CurrencyUSD = "USD" // US Dollar currency
)

// Test Constants
const (
	TestInvalidCurrency = "INVALID" // Invalid currency for testing
)

// Workflow Handler Names
const (
	QueryGetBill        = "GetBill"        // Query handler for getting bill details
	QueryGetBillSummary = "GetBillSummary" // Query handler for getting bill summary
	QueryGetBillTotal   = "GetBillTotal"   // Query handler for getting bill total
	QueryGetLineItems   = "GetLineItems"   // Query handler for getting line items
	// SignalCloseBilling  = "CloseBilling"      // DEPRECATED: Signal for closing billing period (replaced by UpdateCloseBill)
	UpdateAddLineItem = "AddLineItemUpdate" // Update handler for adding line items
	UpdateCloseBill   = "CloseBillUpdate"   // Update handler for closing bills
)

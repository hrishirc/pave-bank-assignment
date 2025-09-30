package database

import (
	"context"
	"database/sql"
	"fmt"
	"pave-bank-assignment/internal/database/migrations"
	"pave-bank-assignment/internal/model"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// HealthResponse for database health checks
type HealthResponse struct {
	Status string
}

// InitDatabase initializes the SQLite database connection and creates schema
func InitDatabase(dbPath string) error {
	var err error

	// Use in-memory SQLite for demo, but persist to file
	if dbPath == "" {
		dbPath = ":memory:"
	}

	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	// Configure connection pool
	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxLifetime(time.Hour)

	// Run migrations instead of inline schema
	cfg, err := GetConfig()
	if err != nil {
		return fmt.Errorf("failed to get config: %w", err)
	}

	migrationConfig := &migrations.MigrationConfig{
		MigrationsDir: cfg.MigrationsDir,
	}
	if err := migrations.RunMigrations(DB, migrationConfig); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// IsDatabaseHealthy checks if database connection is working
func IsDatabaseHealthy() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	// Simple health check query
	_, err := DB.Exec("SELECT 1;")
	return err
}

// HealthCheck provides a health check for the database
func HealthCheck(ctx context.Context) (*HealthResponse, error) {
	err := IsDatabaseHealthy()
	if err != nil {
		return &HealthResponse{Status: "unhealthy"}, err
	}
	return &HealthResponse{Status: "healthy"}, nil
}

// Query bill and line items from SQLite
func GetBillFromDatabase(billID string) (*model.BillWorkflowState, error) {
	if DB == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	// Query bill
	billQuery := `SELECT id, customer_id, currency, status, created_at, closed_at FROM bills WHERE id = ?`
	billRow := DB.QueryRow(billQuery, billID)

	var bill model.Bill
	var createdAtStr string
	var closedAtStr sql.NullString
	err := billRow.Scan(&bill.ID, &bill.CustomerID, &bill.Currency, &bill.Status, &createdAtStr, &closedAtStr)
	if err != nil {
		return nil, err
	}

	// Parse timestamps (SQLite stores as RFC3339/ISO8601)
	bill.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse created_at: %w", err)
	}

	if closedAtStr.Valid {
		parsedClosedAt, err := time.Parse(time.RFC3339, closedAtStr.String)
		if err != nil {
			return nil, fmt.Errorf("failed to parse closed_at: %w", err)
		}
		bill.ClosedAt = &parsedClosedAt
	}

	// Query line items
	lineItemsQuery := `
		SELECT id, description, amount, currency, item_type, timestamp
		FROM line_items
		WHERE bill_id = ?
		ORDER BY timestamp ASC`

	rows, err := DB.Query(lineItemsQuery, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lineItems []*model.LineItem
	var total *model.Money
	total, _ = model.NewMoney(0, bill.Currency)

	for rows.Next() {
		var item model.LineItem
		var amountValue int64
		var currencyStr string
		err := rows.Scan(&item.ID, &item.Description, &amountValue,
			&currencyStr, &item.Type, &item.Timestamp)
		if err != nil {
			return nil, err
		}

		// Create Money object
		money, err := model.NewMoney(amountValue, model.Currency(currencyStr))
		if err != nil {
			return nil, err
		}
		item.Amount = money

		lineItems = append(lineItems, &item)

		// Accumulate total
		total.Add(item.Amount)
	}

	workflowState := &model.BillWorkflowState{
		Bill:       &bill,
		LineItems:  lineItems,
		Total:      total,
		LastUpdate: bill.CreatedAt, // Simplified
		Version:    len(lineItems), // Simplified
	}

	return workflowState, nil
}

// List bills from SQLite
func ListBillsFromDatabase() ([]model.BillWorkflowState, error) {
	if DB == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	// Query all bills with their line items
	billsQuery := `SELECT id, customer_id, currency, status, created_at, closed_at FROM bills`

	rows, err := DB.Query(billsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bills []model.BillWorkflowState
	for rows.Next() {
		var bill model.Bill
		var createdAtStr string
		var closedAtStr sql.NullString
		err := rows.Scan(&bill.ID, &bill.CustomerID, &bill.Currency, &bill.Status, &createdAtStr, &closedAtStr)
		if err != nil {
			return nil, err
		}

		// Parse created_at timestamp
		bill.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse created_at: %w", err)
		}

		// Parse closed_at timestamp if present
		if closedAtStr.Valid {
			parsedClosedAt, err := time.Parse(time.RFC3339, closedAtStr.String)
			if err != nil {
				return nil, fmt.Errorf("failed to parse closed_at: %w", err)
			}
			bill.ClosedAt = &parsedClosedAt
		}

		// Get line items for this bill
		lineItems, total, err := GetLineItemsForBill(bill.ID, bill.Currency)
		if err != nil {
			return nil, err
		}

		workflowState := model.BillWorkflowState{
			Bill:       &bill,
			LineItems:  lineItems,
			Total:      total,
			LastUpdate: bill.CreatedAt,
			Version:    len(lineItems),
		}

		bills = append(bills, workflowState)
	}

	return bills, nil
}

// Helper function to get line items and calculate total for a bill
func GetLineItemsForBill(billID string, currency model.Currency) ([]*model.LineItem, *model.Money, error) {
	lineItemsQuery := `
		SELECT id, description, amount, currency, item_type, timestamp
		FROM line_items
		WHERE bill_id = ?
		ORDER BY timestamp ASC`

	rows, err := DB.Query(lineItemsQuery, billID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var lineItems []*model.LineItem
	total, _ := model.NewMoney(0, currency)

	for rows.Next() {
		var item model.LineItem
		var amountValue int64
		var currencyStr string
		err := rows.Scan(&item.ID, &item.Description, &amountValue,
			&currencyStr, &item.Type, &item.Timestamp)
		if err != nil {
			return nil, nil, err
		}

		// Create Money object
		money, err := model.NewMoney(amountValue, model.Currency(currencyStr))
		if err != nil {
			return nil, nil, err
		}
		item.Amount = money

		lineItems = append(lineItems, &item)

		// Accumulate total
		total.Add(item.Amount)
	}

	return lineItems, total, nil
}

// CloseDatabase closes the database connection
func CloseDatabase() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// SyncBillToDatabase inserts or updates bill record in SQLite
func SyncBillToDatabase(bill *model.Bill) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}
	if bill == nil {
		return fmt.Errorf("bill cannot be nil")
	}

	query := `
		INSERT OR REPLACE INTO bills (id, customer_id, currency, status, created_at, closed_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	var closedAt interface{}
	if bill.ClosedAt != nil {
		closedAt = bill.ClosedAt.UTC().Format("2006-01-02 15:04:05")
	} else {
		closedAt = nil
	}

	_, err := DB.Exec(query,
		bill.ID,
		bill.CustomerID,
		string(bill.Currency),
		string(bill.Status),
		bill.CreatedAt.UTC().Format("2006-01-02 15:04:05"),
		closedAt,
	)

	return err
}

// SyncLineItemToDatabase inserts or replaces line item record in SQLite (idempotent)
func SyncLineItemToDatabase(lineItem *model.LineItem, billID string) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}
	if lineItem == nil {
		return fmt.Errorf("line item cannot be nil")
	}
	if billID == "" {
		return fmt.Errorf("bill ID cannot be empty")
	}

	query := `
		INSERT OR REPLACE INTO line_items (id, bill_id, description, amount, currency, item_type, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := DB.Exec(query,
		lineItem.ID,
		billID,
		lineItem.Description,
		lineItem.Amount.Amount,
		string(lineItem.Amount.Currency),
		lineItem.Type,
		lineItem.Timestamp.UTC(),
	)

	return err
}

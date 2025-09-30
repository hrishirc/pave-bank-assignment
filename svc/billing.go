package svc

import (
	"context"
	"fmt"
	"log"
	"sync"

	"pave-bank-assignment/internal/config"
	"pave-bank-assignment/internal/database"
	"pave-bank-assignment/internal/dto"
	"pave-bank-assignment/internal/services"
	temporalworker "pave-bank-assignment/internal/temporal"

	"go.temporal.io/sdk/client"

	_ "encore.dev"
)

var (
	temporalClient client.Client
	clientOnce     sync.Once
)

// getTemporalClient returns the temporal client, initializing it if needed
func getTemporalClient() (client.Client, error) {
	var err error
	clientOnce.Do(func() {
		// Initialize database
		dbErr := database.InitDatabase("")
		if dbErr != nil {
			log.Printf("Warning: Failed to initialize database: %v", dbErr)
		}

		// Initialize Temporal client
		temporalClient, err = client.Dial(client.Options{
			HostPort: config.GetHostPort(),
		})
		if err != nil {
			log.Printf("Warning: Failed to initialize Temporal client: %v", err)
		} else {
			// Start embedded Temporal worker
			temporalworker.StartWorker(temporalClient)
		}
	})
	return temporalClient, err
}

// SetTemporalClient sets the global temporal client for the service layer
func SetTemporalClient(client client.Client) {
	temporalClient = client
}

//encore:api public method=POST path=/bills
func CreateBill(ctx context.Context, req *dto.CreateBillRequest) (*dto.CreateBillResponse, error) {
	client, err := getTemporalClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get temporal client: %v", err)
	}
	service := services.NewBillingService(client)
	return service.CreateBill(ctx, req)
}

//encore:api public method=GET path=/health
func Health(ctx context.Context) (*dto.HealthResponse, error) {
	return &dto.HealthResponse{Status: "ok"}, nil
}

//encore:api public method=POST path=/bills/:billID/items
func AddLineItem(ctx context.Context, billID string, req *dto.AddLineItemRequest) (*dto.AddLineItemResponse, error) {
	client, err := getTemporalClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get temporal client: %v", err)
	}
	service := services.NewBillingService(client)
	return service.AddLineItem(ctx, billID, req)
}

//encore:api public method=POST path=/bills/:billID/close
func CloseBill(ctx context.Context, billID string, req *dto.CloseBillRequest) (*dto.CloseBillResponse, error) {
	client, err := getTemporalClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get temporal client: %v", err)
	}
	service := services.NewBillingService(client)
	return service.CloseBill(ctx, billID, req)
}

//encore:api public method=GET path=/bills
func GetBills(ctx context.Context) (*dto.GetBillsResponse, error) {
	client, err := getTemporalClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get temporal client: %v", err)
	}
	service := services.NewBillingService(client)
	return service.GetBills(ctx)
}

//encore:api public method=GET path=/bills/:billID
func GetBill(ctx context.Context, billID string) (*dto.GetBillResponse, error) {
	client, err := getTemporalClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get temporal client: %v", err)
	}
	service := services.NewBillingService(client)
	return service.GetBill(ctx, billID)
}

//encore:api public method=GET path=/bills/:billID/state
func GetWorkflowState(ctx context.Context, billID string) (*dto.WorkflowStateResponse, error) {
	// Validate input
	if billID == "" {
		return nil, fmt.Errorf("bill ID cannot be empty")
	}

	client, err := getTemporalClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get temporal client: %v", err)
	}
	service := services.NewBillingService(client)
	return service.GetWorkflowState(ctx, billID)
}

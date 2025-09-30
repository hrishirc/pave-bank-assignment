# Fees API Module Important Commands

## Prerequisites
- Go 1.24+ installed (for workspace support)
- Encore CLI installed (`encore.dev/docs/install`)
- Temporal CLI installed (`temporal.io/docs/server/quick-install`)
- Docker for running Temporal server locally

## Go Workspace Commands

### Workspace Management
- **Initialize Go Workspace**:
  ```bash
  go work init
  go work use .
  go work use ./common
  go work use ./feesapi
  ```
- **Import Workspace**:
  ```bash
  go work sync
  go work use -r .
  ```
- **List Workspace Modules**:
  ```bash
  go list -m -json all
  ```

### Multi-Module Development
- **Run Tests Across All Modules**:
  ```bash
  go test all
  ```
- **Install Dependencies for All Modules**:
  ```bash
  go mod download all
  go work sync
  ```
- **Build All Modules**:
  ```bash
  go build all
  ```
- **Run Specific Module**:
  ```bash
  go run ./feesapi
  ```
- **Update All Module Dependencies**:
  ```bash
  go get -u all
  go mod tidy all
  ```

## Common Commands

### Build & Compile
- **Encore Project Setup**:
  ```bash
  encore app init fees-api
  ```
- **Build Project**:
  ```bash
  go build
  ```
- **Build Docker Image (for deployment)**:
  ```bash
  encore build docker IMAGE_TAG
  ```
  Note: Requires an image tag name as parameter

-### Running Locally
- **Start Full Dev Stack (single command)**:
  ```bash
  ./scripts/setup-dev.sh
  ```
  This command:
  - Starts Temporal development server
  - Initializes Encore application with embedded worker
  - Makes API available at http://localhost:4000
- **Accessing Local Instance**:
  - API: `http://localhost:4000`
  - Temporal UI: `http://localhost:8233`
  - Encore Dashboard: `http://localhost:9400`

### Testing
- **Run Unit Tests**:
  ```bash
  go test ./...
  ```
- **Run Tests with Coverage**:
  ```bash
  go test -cover ./...
  ```
- **Run Tests with Verbose Output**:
  ```bash
  go test -v ./...
  ```
- **View Test Coverage Report**:
  ```bash
  go test -coverprofile=coverage.out ./...
  go tool cover -html=coverage.out
  ```

### Linting & Formatting
- **Format Code**:
  ```bash
  gofmt -w .
  go mod tidy
  ```
- **Run Linter**:
  ```bash
  golangci-lint run
  ```
- **Check for Vulnerabilities**:
  ```bash
  govulncheck ./...
  ```

### Database Operations
- **Connect to Temporal Database**:
  ```bash
  temporal operator search-attribute list
  ```
- **Reset Temporal Data**:
  ```bash
  temporal server reset-dev
  ```
- **Check Database Health**:
  ```bash
  # Database health is monitored via API health endpoints
  curl http://localhost:4000/__encore/healthz
  ```

### Deployment
- **Deploy to Encore Cloud**:
  ```bash
  encore deploy
  ```

### Monitoring & Debugging
- **View Encore Logs**:
  ```bash
  encore logs
  ```
- **View Temporal Workflows**:
  ```bash
  temporal workflow list
  ```
- **Health Check**:
  ```bash
  curl http://localhost:4000/__encore/healthz
  ```
- **Debug Workflow**:
  ```bash
  temporal workflow describe --workflow-id {workflow_id}
  ```

### Documentation & Analysis
- **Generate Encore API Docs**:
  ```bash
  encore docs
  ```
- **View Module Dependencies**:
  ```bash
  go mod graph
  ```

## Environment-Specific Commands
### Development Environment
```bash
# Start full development stack in one step
./scripts/setup-dev.sh
```

### Testing Environment
```bash
# Run integration tests with Temporal
TEMPORAL_ADDRESS=localhost:7233 go test -tags=integration ./...
```

## Troubleshooting Commands
- **Check Temporal Connection**:
  ```bash
  temporal workflow list --namespace default
  ```
- **Reset Encore Application**:
  ```bash
  encore reset
  ```
- **Clear Encore Cache**:
  ```bash
  rm -rf ~/.encore/cache
  ```

## Specialized Commands
- **Create Temporal Workflow**:
  ```bash
  encore gen workflow MonthlyBilling
  ```
- **Signal Workflow**:
  ```bash
  temporal workflow signal --workflow-id {id} --name AddLineItem --input '{"amount": 1000}'
  ```
- **Query Workflow State**:
  ```bash
  temporal workflow query --workflow-id {id} --name GetBillTotal
  ```

## Custom Scripts
- **Setup Development Environment**:
  ```bash
  ./scripts/setup-dev.sh
  ```
- **Run All Tests**:
  ```bash
  ./scripts/test-all.sh
  ```

## Notes
- The Temporal worker starts automatically with the Encore app
- Use `encore auth login` to authenticate with Encore Cloud
- Workflow IDs should follow the pattern: `bill-{customer_id}-{period}`
- Database is automatically initialized in the Encore app process

## Troubleshooting
- **"unknown update AddLineItemUpdate"**: Ensure Temporal dev server is running
- **"database not initialized"**: Check app logs; initialization happens on startup
- **"first parameter of handler must be a workflow.Context"**: Update handler signature issue (fixed)

## Document History
- **Version**: 1.4
- **Last Updated**: 2025-09-30
- **Updated By**: AI Assistant
- **Changes**: Simplified dev setup to single command and embedded worker

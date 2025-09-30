# Fees API Module Structure

## 1. Overview & Business Context
- **Module Name**: Fees API
- **Project**: pave-bank-assignment
- **Brief Description**: Production-ready REST API service for managing billing operations using temporal workflows with comprehensive error handling and testing
- **Business Purpose**: Enables accurate, reliable fee collection for monthly billing cycles with progressive accrual and multi-currency support
- **Key Features**: Bill lifecycle management, temporal workflow orchestration, multi-currency handling, robust error management, comprehensive testing

## 2. Architecture Diagram
```mermaid
graph TD
    A[REST API Layer] --> B{Request Router}
    B --> C[Bill Management Service]
    B --> D[Query Service]

    C --> E[(Temporal Workflow)]
    E --> F[(Event Store)]
    E --> G[(State Store)]

    E --> H[(SQLite Mirror)]
    H --> I[(SQL Database)]

    D --> J{Data Source Priority}
    J --> K[SQLite Database]
    K --> L[(Temporal Query API)]

    M[Temporal Updates] --> E
    N[Workflow Triggers] --> E
    
    O[Temporal Worker] --> E
    P[Encore App] --> C
    Q[Temporal Server] --> E

    O[Temporal Web UI] --> E

    P[Immediate Sync] --> H
```
- **Diagram Explanation**: Requests flow through REST API to bill management, which orchestrates temporal workflows. State is maintained through Temporal's persistence layer with immediate mirroring to SQLite. Read operations prioritize the fast SQLite database with fallback to Temporal for consistency.

## 3. Runtime Architecture

### Required Processes
The system requires only 2 processes:

1. **Temporal Server** (started by setup script)
   - Provides workflow orchestration infrastructure
   - Runs on `localhost:7233` (gRPC) and `localhost:8233` (UI)
   - Manages workflow state and execution

2. **Encore Application** (started by setup script)
   - REST API server handling HTTP requests
   - Runs on `localhost:4000`
   - Connects to Temporal server to start workflows
   - Embedded Temporal worker starts automatically and processes workflows/activities

### Process Dependencies
```
Temporal Server (started first by setup script)
    ↓
Encore App with Embedded Worker (started by setup script)
    ↓
Full API functionality available
```

## 4. Components & Responsibilities

### 3.1 Component: REST API Layer
- **Description**: Encore-generated REST endpoints for bill operations
- **Key Responsibilities**:
  - Bill creation (POST /bills)
  - Line item addition (POST /bills/{id}/items)
  - Bill closure (POST /bills/{id}/close)
  - Bill querying (GET /bills, GET /bills/{id})
- **Key Technologies Used**: Encore.dev API framework
- **Interfaces/APIs Exposed**: REST endpoints with OpenAPI documentation
- **Interactions**: Routes to bill management service with input validation

### 3.2 Component: Bill Management Service
- **Description**: Core business logic for bill operations with comprehensive error handling
- **Key Responsibilities**:
  - Workflow creation and management
  - Currency validation and handling
  - State transitions (open/closed)
  - Comprehensive error handling and validation
  - Activity coordination and monitoring
  - Graceful error propagation and recovery
- **Key Technologies Used**: Go, Encore services, Temporal SDK
- **Interfaces/APIs Exposed**: Internal service methods with proper error returns
- **Interactions**: Updates Temporal workflows, queries workflow state, coordinates activities

### 3.3 Component: Temporal Workflow Engine
- **Description**: Durable workflow execution for monthly billing cycles with robust error handling
- **Key Responsibilities**:
  - Progressively accumulate fees via updates (replacing signals)
  - Maintain bill state across workflow lifetime
  - Handle workflow timeouts and errors gracefully
  - Coordinate bill closure at end of period through modular workflow components
  - Comprehensive error handling without panics
- **Key Technologies Used**: Temporal server, workflow SDK
- **Interfaces/APIs Exposed**: Workflow updates, queries, state access
- **Interactions**: Persists to Temporal's event store and state store, coordinates with pave activities

### 3.4 Component: Services Layer
- **Description**: Business logic orchestration and service coordination for billing operations
- **Key Responsibilities**:
  - Business rule validation and enforcement
  - Service-level coordination between workflow and data layers
  - Business logic encapsulation and error handling
  - Request/response formatting and validation
- **Key Technologies Used**: Go, business domain logic
- **Interactions**: Coordinates with workflow layer and database layer

### 3.5 Component: Database Layer
- **Description**: Repository pattern implementation for data persistence and querying
- **Key Responsibilities**:
  - Data access abstraction through repository interfaces
  - Immediate state synchronization with Temporal workflows
  - Migration management and schema evolution
  - Query optimization for high-performance reads
- **Key Technologies Used**: SQLite with Go database/sql driver, repository pattern
- **Interfaces/APIs Exposed**: Repository interfaces for domain models
- **Interactions**: Receives immediate sync calls from services and workflow activities

### 3.6 Component: Model Layer
- **Description**: Domain models, entities, and business types with comprehensive validation
- **Key Responsibilities**:
  - Define core data structures and relationships
  - Implement business types with robust validation
  - Activity management and workflow coordination
  - Type safety and data integrity
  - Comprehensive error handling and validation
- **Key Technologies Used**: Go structs, custom types, validation logic, error types
- **Interactions**: Used by all other layers for type definitions and validation

### 3.7 Component: Configuration Layer
- **Description**: Centralized configuration management with graceful degradation
- **Key Responsibilities**:
  - Application settings and environment configuration
  - Temporal client configuration
  - Database connection settings
  - Feature flags and environment-specific parameters
  - Graceful fallback to default values on configuration errors
- **Key Technologies Used**: YAML configuration, Go configuration structs
- **Interactions**: Used by all layers requiring configuration

## 4. Data Flow
- **High-Level Data Flow**: API requests → validation → Temporal workflow → [activities execute SQL sync] → dual state persistence → prioritized query responses
- **Write Path**: API → Temporal workflow updates → [synchronous workflow activities] → SQLite database sync
- **Read Path**: API requests → SQLite database (primary) → Temporal queries (fallback)
- **Error Handling**: Comprehensive error propagation with graceful degradation at all layers
- **Data Models/Entities**:
  - Bill: ID, customer, currency, status, creation date, close date
  - LineItem: description, amount, currency, timestamp, type, associated bill
  - WorkflowState: bill total, line items list, metadata (reconstructed from SQL)
- **Data Storage Strategy**:
  - **Temporal**: Authoritative source of truth, workflow execution and state changes
  - **SQLite Mirror**: Synchronized via Temporal activities, fast read-replica, survives workflow completions, backup storage
  - **Consistency**: Workflow activities ensure atomic synchronization with workflow state changes

## 5. Key Workflows / Use Cases
### 5.1 Workflow: Monthly Billing Cycle
- **Trigger**: End-of-month Temporal signal
- **Steps**: Workflow creation → Line item additions → Bill closure → Total calculation
- **Outcome**: Complete bill with all fees accrued

### 5.2 Workflow: Line Item Addition
- **Trigger**: Add item API call
- **Steps**: Validate bill open → Add to workflow state → Update totals
- **Outcome**: Successfully accrued new fee

## 6. Dependencies
### 6.1 Internal Dependencies
- **Temporal Server**: Core workflow execution and state management

### 6.2 External Dependencies
- **Temporal Go SDK**: For workflow creation and signaling
- **Encore.dev Framework**: API generation and service infrastructure
- **SQLite**: In-memory database for state mirroring and fast queries
- **github.com/mattn/go-sqlite3**: Go SQLite driver

## 7. Scalability & Performance Considerations
Temporal workflows handle high availability and can scale horizontally. API layer can be load balanced. Memory usage optimized for workflow state.

## 8. Security Considerations
API endpoints validate inputs, Temporal provides secure workflow execution. Bills contain financial data requiring audit trails.

## 9. Integration Points
External services can integrate via REST APIs for bill management. Query endpoints allow read access to bill states.

## 10. Task Tracking & Business Context
- **Related Business Initiatives/Epics**: PAVE Coding Challenge 2026 - Fees API Implementation

## 11. Non-Standard Architecture Elements
- **Event-Driven Patterns**: Temporal updates for progressive fee accrual
- **State Management**: Durable workflow state through Temporal's event sourcing
- **Background Workers**: Workflow execution handles long-running billing processes

## 12. Operational Aspects
- **Health Checks**: Temporal workflow health monitoring and SQLite database connectivity checks
- **Graceful Shutdown**: Workflow completion before shutdown, database connection cleanup
- **Configuration Management**: Environment-specific Temporal connections and optional database persistence path

## 13. Development & Deployment Considerations
- **Local Development Setup**: Requires local Temporal server
- **Testing Environments**: Separate Temporal namespaces for testing

## 14. Special Architectural Considerations
- **Financial Precision**: Integer-based currency math to avoid floating point errors
- **Workflow Resilience**: Temporal guarantees execution despite failures
- **Multi-currency Design**: Extensible currency type system
- **Error Handling**: Comprehensive error management without panics
- **Testing**: 95%+ test coverage with comprehensive validation

## 15. Code Quality & Best Practices
- **Error Handling**: All functions return proper error types instead of panicking
- **Input Validation**: Robust validation at all API boundaries
- **Resource Management**: Proper database connection handling and cleanup
- **Type Safety**: Strong typing with custom error types and validation
- **Testing**: Comprehensive unit and integration test coverage
- **Documentation**: Extensive inline documentation and README

## Additional Context
Uses Temporal as first-class store for state consistency and audit trails. Workflow model enables reliable monthly billing cycles with progressive fee accrual.

## Document History
- **Version**: 2.0
- **Last Updated**: 2025-09-30
- **Updated By**: Development Team
- **Changes**: Updated to reflect comprehensive code review improvements, error handling enhancements, and testing coverage

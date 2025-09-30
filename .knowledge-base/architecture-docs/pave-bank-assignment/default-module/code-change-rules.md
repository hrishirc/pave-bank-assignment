# Fees API Module Code Change Rules & SOPs

## 1. Coding Standards
- **Language Version(s)**: Go 1.19+
- **Style Guide**: Standard Go idioms and conventions (Effective Go)
  - Use `gofmt` for formatting
  - Prefer idiomatic Go patterns
- **Naming Conventions**:
  - Variables and functions: camelCase
  - Types and structs: PascalCase
  - Package names: lowercase, single word
- **Formatting**: Use `go fmt` and `gofmt` for all code formatting

## 2. Design Patterns
- **Preferred Patterns**: Service Layer, Repository (via Temporal), Strategy (for currencies)
- **Anti-Patterns to Avoid**: Global mutable state outside of workflows, premature optimization

## 3. Version Control & Branching
- **Branching Strategy**: GitHub Flow (main, feature branches)
- **Commit Messages**: Clear, imperative mood (e.g., "Add bill creation endpoint")
- **Pull Request (PR) Process**:
  - Minimum Reviewers: 1
  - CI Checks: Unit tests, Go formatting, linting

## 4. Code Review Process
- **Reviewers**: At least one team member familiar with Go/Temporal
- **Checklist for Reviewers**:
  - Workflow logic correctly handles state transitions
  - Money types use integer arithmetic only
  - Proper error handling for Temporal operations
  - Currency validation and consistency
  - State immutability in workflow queries

## 5. Testing Requirements
- **Unit Tests**:
  - **Coverage Target**: >80% line coverage
  - **Frameworks**: Go testing package
  - **Requirements**: Test all service methods, workflow activities, money operations
- **Integration Tests**:
  - **When Required**: For API endpoints and workflow coordination
  - **Scope**: End-to-end bill lifecycle testing with Temporal

## 6. Error Handling
- **Exception Strategy**: Return errors explicitly, use custom error types for domain errors
- **Logging Errors**: Structured logging with error context
- **User-Facing Errors**: HTTP status codes with consistent error response format

## 7. Logging Standards
- **Library**: Structured logging (slog package)
- **Levels**: DEBUG, INFO, WARN, ERROR
- **Format**: JSON format with correlation IDs
- **Sensitive Information**: Never log money amounts, use masked values for debugging

## 8. API Design
- **Style**: RESTful JSON APIs
- **Versioning**: URL path versioning (/v1/bills)
- **Request/Response Standards**: camelCase JSON fields, consistent error format
- **Authentication/Authorization**: API key or JWT-based (implementation-defined)

## 9. Security Best Practices
- **Input Validation**: Validate all request inputs, especially monetary values
- **Parameterized Queries**: N/A (using Temporal for state)
- **Principle of Least Privilege**: Workflows operate with minimal required permissions

## 10. Performance Guidelines
- **Performance Standards**: API response <500ms, workflow operations <5s
- **Optimization Practices**: Efficient state serialization in Temporal workflows
- **Resource Management**: Careful memory usage in workflow activities

## 11. Documentation Requirements
- **Code Documentation**: Go doc comments for all exported functions/structs
- **API Documentation**: Encore auto-generates OpenAPI specs
- **Architecture Documentation**: Update after significant changes

## 12. Database Change Management
- **Migration Scripts**: Not applicable (Temporal handles persistence)
- **Schema Changes**: Managed through Go struct changes with migration activities

## 13. Configuration Management
- **Environment Variables**: Use Encore environment configuration
- **Configuration Validation**: Validate at service startup

## 14. SOP: Adding a New Feature/Component/Endpoint
1. Create feature branch from main
2. Design API endpoints and workflow logic
3. Consider database schema changes if needed
4. Implement activities for database operations
5. Implement with tests (TDD approach, including database tests)
6. Update architecture docs if needed
7. Submit PR for review
8. CI must pass all checks
9. Merge after approval

## 15. SOP: Bug Fix Process
1. Create fix branch from main
2. Write test case that reproduces bug (include database scenarios if applicable)
3. Implement minimal fix
4. Ensure all tests pass, including database integration tests
5. Update relevant docs
6. Submit PR for review

## 16. SOP: Dependency Updates
1. Check Go module vulnerabilities with `govulncheck`
2. Update dependencies with careful review of breaking changes, especially Temporal SDK versions
3. Run full test suite, including integration tests
4. Update tech-stack.md if major version changes
5. Test workflow activities and database operations after updates

## 17. Dependency Management
- **Adding New Dependencies**: Review for security, license compatibility, necessity
- **Updating Dependencies**: Security patches immediately, major versions with thorough testing

## 18. Specialized Development Practices

### 18.1 Temporal-Specific Practices
- **Workflow Design**: Single workflow per billing period, use signals for progressive updates
- **State Management**: Treat Temporal as primary state store, minimize external dependencies
- **Error Recovery**: Design workflows to be resilient to failures and timeouts

### 18.2 Financial Development
- **Money Types**: Always use integers with explicit precision (e.g., cents for USD)
- **Currency Handling**: Validate currency consistency within bills
- **Precision Mathematics**: No floating point operations on monetary values

## 19. Compliance and Regulatory Requirements
- **Financial Regulations**: Audit trails for all bill modifications
- **Data Retention**: Maintain bill history per regulatory requirements

## Document History
- **Version**: 1.0
- **Last Updated**: 2025-09-23
- **Updated By**: Development Team
- **Changes**: Initial coding standards

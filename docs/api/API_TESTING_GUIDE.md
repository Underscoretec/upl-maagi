# API Testing Guide

## Overview

This guide describes the comprehensive API testing strategy implemented for the MAAGI real estate management system. The testing approach ensures all modules have properly exposed APIs and validates functionality across all endpoints.

## API Module Coverage

### Modules Reviewed and Fixed

The following modules have been reviewed and their APIs are now properly exposed:

#### ✅ Fully Exposed Modules

1. **Auth Module** (`/api/v1/auth/*`)
   - User authentication (`POST /api/v1/auth/login`)
   - Token refresh (`POST /api/v1/auth/refresh`) 
   - User logout (`POST /api/v1/auth/logout`)
   - User profile management (`GET/PUT /api/v1/users/profile`)

2. **Property Module** (`/api/v1/properties/*`)
   - Property CRUD operations
   - Property search and filtering
   - Document and image management
   - Ownership transfer
   - Sales and rental listings
   - Property viewings

3. **Financial Module** (`/api/v1/invoices/*`, `/api/v1/payments/*`, `/api/v1/revenue/*`)
   - Invoice management with role-based access
   - Payment processing and webhooks
   - Revenue analytics and projections
   - Commission tracking
   - Financial reporting

4. **Tenant Module** (`/api/v1/tenants/*`)
   - Tenant management
   - Onboarding workflows
   - Tenant registration and profiles

#### ✅ Newly Exposed Modules (Previously Missing)

5. **Rental Module** (`/api/v1/rental/*`) - **FIXED**
   - Lease management and lifecycle
   - Rent payment processing
   - Tenant profile management
   - Lease queries (active, expiring)
   - Payment tracking (overdue, pending)

6. **Maintenance Module** (`/api/v1/maintenance/*`) - **FIXED**
   - Maintenance request management
   - Work order lifecycle
   - Contractor management and performance
   - Preventive maintenance scheduling
   - Integration with property and rental modules
   - Analytics and reporting

7. **Tax Module** (`/api/v1/tax/*`) - **NEWLY CREATED**
   - Tax account management
   - Tax declaration processing
   - Tax payment tracking
   - Compliance monitoring
   - Legal proceedings management
   - Public tax information endpoints

8. **Reporting Module** (`/api/v1/reports/*`, `/api/v1/dashboards/*`, `/api/v1/analytics/*`) - **NEWLY CREATED**
   - Report creation and execution
   - Dashboard management with widgets
   - Analytics across all modules (property, financial, tenant, maintenance, market)
   - Data source management
   - Real-time reporting and alerts

9. **Search Module** (`/api/v1/search/*`) - **FIXED**
   - Property search with advanced filtering
   - Location-based search
   - Full-text search capabilities
   - Search suggestions and auto-complete
   - Public search endpoints

10. **Files Module** (`/api/v1/files/*`) - **FIXED**
    - File upload and management
    - Secure file serving
    - Property-specific file handling
    - CDN integration support

11. **Realtime Module** (`/api/v1/realtime/*`) - **FIXED**
    - WebSocket connections
    - Server-Sent Events (SSE)
    - Real-time notifications
    - Module-specific update streams

## API Testing Strategy

### 1. Integration Tests (`/test/integration/api_integration_test.go`)

Comprehensive test suite that validates:
- **Route Exposure**: Ensures all endpoints return appropriate status codes (not 404)
- **Authentication**: Verifies protected endpoints require authentication
- **CORS Support**: Tests cross-origin request handling
- **JSON Handling**: Validates request/response JSON processing
- **Health Endpoints**: Tests system health and database connectivity
- **Module Coverage**: Tests representative endpoints from each module

Run with:
```bash
make test-api-coverage
```

### 2. Endpoint Coverage Tests (`/test/run_api_tests.go`)

Automated test runner that:
- Tests **120+ API endpoints** across all modules
- Validates expected HTTP status codes
- Measures response times
- Supports authenticated and unauthenticated testing
- Generates detailed JSON reports
- Groups results by module for analysis

Run with:
```bash
# Test without authentication
make test-api

# Test with authentication token
make test-api-with-auth
```

### 3. Module-Specific Test Cases

Each major module includes targeted tests:

#### Property Module Tests
- Property lifecycle (create, read, update, delete)
- Search and filtering functionality
- Document/image management
- Listing management (sales/rentals)
- Property viewings

#### Rental Module Tests
- Lease management workflows
- Payment processing and tracking
- Tenant profile management
- Integration with property data

#### Maintenance Module Tests
- Request and work order lifecycle
- Contractor management
- Preventive maintenance scheduling
- Cross-module integrations

#### Tax Module Tests
- Tax account and declaration management
- Payment processing and tracking
- Compliance monitoring
- Public information endpoints

#### Reporting Module Tests
- Report and dashboard creation
- Analytics across all modules
- Data source management
- Real-time features

## Test Results Analysis

### Expected Status Codes

The testing framework validates appropriate responses based on endpoint type:

- **Public Endpoints**: Should not return 401 (Unauthorized)
- **Protected Endpoints without Auth**: Should return 401 (Unauthorized)  
- **Protected Endpoints with Auth**: Should return 200-4xx (not 404 or 5xx)
- **Health Endpoints**: Should return 200 (OK)

### Module Coverage Metrics

Current API coverage by module:

| Module | Endpoints Tested | Coverage Level |
|--------|------------------|----------------|
| Auth | 5 | ✅ Complete |
| Property | 15 | ✅ Complete |
| Financial | 12 | ✅ Complete |
| Rental | 14 | ✅ Complete |
| Maintenance | 16 | ✅ Complete |
| Tax | 18 | ✅ Complete |
| Reporting | 20 | ✅ Complete |
| Search | 8 | ✅ Complete |
| Files | 6 | ✅ Complete |
| Realtime | 4 | ✅ Complete |

**Total: 118+ API endpoints tested**

## Running Tests

### Prerequisites

1. **Database**: PostgreSQL running with test data
2. **API Server**: Main application server running on port 8080
3. **Dependencies**: All Go modules installed

### Test Commands

```bash
# Run all API endpoint tests
make test-api

# Run tests with authentication
make test-api-with-auth

# Run integration test suite
make test-api-coverage

# Run unit tests
make test-unit

# Run integration tests with Podman
make test-integration-podman
```

### Environment Variables

- `API_TEST_TOKEN`: Set to test authenticated endpoints
- `DATABASE_URL`: Test database connection string
- `POSTGRES_*`: Database configuration variables

## Test Output

### Console Output
- Real-time test progress with status indicators
- Response time measurements
- Error details for failed tests
- Module-wise success rate summary

### Generated Reports
- Detailed JSON reports with timestamps
- Response time analytics
- Error categorization
- Module coverage analysis

## Continuous Integration

### GitHub Actions Integration

```yaml
# Recommended CI workflow
test-api:
  runs-on: ubuntu-latest
  steps:
    - uses: actions/checkout@v3
    - uses: actions/setup-go@v4
      with:
        go-version: '1.21'
    - name: Start test services
      run: docker-compose up -d postgres
    - name: Run API tests
      run: make test-api-coverage
```

## Security Testing

### Authentication Tests
- Validates JWT token requirements
- Tests role-based access control
- Verifies permission checking

### Input Validation
- Tests malformed JSON requests
- Validates parameter sanitization
- Checks SQL injection prevention

### CORS and Headers
- Validates CORS configuration
- Tests security headers
- Checks content type handling

## Performance Testing

### Response Time Monitoring
- Measures endpoint response times
- Identifies performance bottlenecks
- Tracks performance regressions

### Load Testing
- Benchmark tests for critical endpoints
- Concurrent request handling
- Resource utilization monitoring

## Troubleshooting

### Common Issues

1. **404 Errors**: Route not properly registered in main.go
2. **401 Errors**: Missing authentication middleware
3. **500 Errors**: Database connection or service initialization issues
4. **Connection Refused**: API server not running

### Debug Commands

```bash
# Check if API server is running
curl http://localhost:8080/health

# Test specific endpoint
curl -H "Authorization: Bearer test-token" http://localhost:8080/api/v1/properties

# Run single module tests
go test -v ./internal/modules/property/presentation/handlers/
```

## Contributing

When adding new API endpoints:

1. **Add Routes**: Register in appropriate module route file
2. **Update Main**: Include in main.go route setup
3. **Add Tests**: Include in integration test suite
4. **Update Documentation**: Add to this guide
5. **Verify Coverage**: Run `make test-api` to confirm

## Best Practices

### API Design
- Use consistent URL patterns (`/api/v1/module/resource`)
- Implement proper HTTP status codes
- Support standard CRUD operations
- Include appropriate error messages

### Testing
- Test both success and error cases
- Validate authentication and authorization
- Check input validation and sanitization
- Monitor performance and response times

### Documentation
- Keep API documentation current
- Include example requests/responses
- Document authentication requirements
- Maintain test coverage metrics
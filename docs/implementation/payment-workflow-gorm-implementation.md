# PaymentWorkflow GORM Implementation Guide

## Overview

This document details the implementation of the PaymentWorkflow domain model with custom GORM Value/Scanner interfaces to handle complex data structures like slices and maps in PostgreSQL.

## Problem Statement

GORM doesn't natively support complex Go data structures like:
- `[]WorkflowStep` (slice of structs)
- `map[string]interface{}` (arbitrary JSON maps)

These fields need custom serialization to store as JSONB in PostgreSQL while maintaining type safety in Go.

## Solution Architecture

### Custom Types with Value/Scanner Interfaces

We implemented custom types that satisfy the `driver.Valuer` and `sql.Scanner` interfaces for seamless database operations.

#### 1. WorkflowSteps Type

```go
// WorkflowSteps is a custom type that implements database serialization
type WorkflowSteps []WorkflowStep

// Value implements the driver Valuer interface for database storage
func (ws WorkflowSteps) Value() (driver.Value, error) {
    if len(ws) == 0 {
        return "[]", nil
    }
    return json.Marshal(ws)
}

// Scan implements the sql Scanner interface for database retrieval
func (ws *WorkflowSteps) Scan(value interface{}) error {
    if value == nil {
        *ws = WorkflowSteps{}
        return nil
    }
    
    var bytes []byte
    switch v := value.(type) {
    case []byte:
        bytes = v
    case string:
        bytes = []byte(v)
    default:
        return fmt.Errorf("cannot scan %T into WorkflowSteps", value)
    }
    
    return json.Unmarshal(bytes, ws)
}
```

#### 2. WorkflowMetadata Type

```go
// WorkflowMetadata is a custom type for metadata storage
type WorkflowMetadata map[string]interface{}

// Value implements the driver Valuer interface for database storage
func (wm WorkflowMetadata) Value() (driver.Value, error) {
    if len(wm) == 0 {
        return "{}", nil
    }
    return json.Marshal(wm)
}

// Scan implements the sql Scanner interface for database retrieval
func (wm *WorkflowMetadata) Scan(value interface{}) error {
    if value == nil {
        *wm = WorkflowMetadata{}
        return nil
    }
    
    var bytes []byte
    switch v := value.(type) {
    case []byte:
        bytes = v
    case string:
        bytes = []byte(v)
    default:
        return fmt.Errorf("cannot scan %T into WorkflowMetadata", value)
    }
    
    return json.Unmarshal(bytes, wm)
}
```

### Updated Domain Models

#### WorkflowStep Structure
```go
type WorkflowStep struct {
    ID          sharedDomain.ID       `json:"id"`
    Name        string                `json:"name"`
    State       PaymentWorkflowState  `json:"state"`
    Action      PaymentWorkflowAction `json:"action"`
    StartedAt   time.Time             `json:"started_at"`
    CompletedAt *time.Time            `json:"completed_at,omitempty"`
    Duration    *time.Duration        `json:"duration,omitempty"`
    Success     bool                  `json:"success"`
    ErrorCode   string                `json:"error_code,omitempty"`
    ErrorMsg    string                `json:"error_message,omitempty"`
    RetryCount  int                   `json:"retry_count"`
    MaxRetries  int                   `json:"max_retries"`
    Metadata    WorkflowMetadata      `json:"metadata,omitempty"`
}
```

#### PaymentWorkflow Structure
```go
type PaymentWorkflow struct {
    sharedDomain.AggregateRoot
    PaymentID       sharedDomain.ID      `json:"payment_id"`
    WorkflowType    string               `json:"workflow_type"`
    CurrentState    PaymentWorkflowState `json:"current_state"`
    PreviousState   PaymentWorkflowState `json:"previous_state"`
    Steps           WorkflowSteps        `json:"steps" gorm:"type:jsonb"`
    StartedAt       time.Time            `json:"started_at"`
    CompletedAt     *time.Time           `json:"completed_at,omitempty"`
    ExpiresAt       *time.Time           `json:"expires_at,omitempty"`
    TotalRetries    int                  `json:"total_retries"`
    MaxRetries      int                  `json:"max_retries"`
    TimeoutDuration time.Duration        `json:"timeout_duration"`
    Priority        int                  `json:"priority"`
    Metadata        WorkflowMetadata     `json:"metadata,omitempty" gorm:"type:jsonb"`
}
```

## Database Schema

### Generated PostgreSQL Table

```sql
CREATE TABLE payment_workflows (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version INTEGER DEFAULT 0,
    
    payment_id UUID NOT NULL,
    workflow_type VARCHAR(255) NOT NULL,
    current_state VARCHAR(50) NOT NULL,
    previous_state VARCHAR(50),
    steps JSONB DEFAULT '[]'::jsonb,
    started_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    total_retries INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    timeout_duration BIGINT NOT NULL,
    priority INTEGER DEFAULT 1,
    metadata JSONB DEFAULT '{}'::jsonb
);

-- Indexes for better performance
CREATE INDEX idx_payment_workflows_payment_id ON payment_workflows(payment_id);
CREATE INDEX idx_payment_workflows_state ON payment_workflows(current_state);
CREATE INDEX idx_payment_workflows_tenant ON payment_workflows(tenant_id);
CREATE INDEX idx_payment_workflows_expires ON payment_workflows(expires_at);
```

## Usage Examples

### Creating a PaymentWorkflow

```go
// Create new workflow
workflow := financialDomain.NewPaymentWorkflow(
    paymentID,
    tenantID,
    "standard_payment",
    30*time.Minute, // timeout
    3,              // max retries
    1,              // priority
)

// Add complex metadata
workflow.Metadata = financialDomain.WorkflowMetadata{
    "payment_method": "mobile_money",
    "provider": "orange_money",
    "customer_data": map[string]interface{}{
        "phone": "+223XXXXXXXX",
        "name": "Customer Name",
        "verification_level": "basic",
    },
    "business_rules": []string{"fraud_check", "compliance_verify"},
}

// Save to database
err := db.Create(workflow).Error
```

### State Transitions

```go
// Transition workflow state
err := workflow.TransitionTo(
    financialDomain.WorkflowStateValidating,
    financialDomain.ActionValidate,
    financialDomain.WorkflowMetadata{
        "validation_rules": []string{"amount_check", "fraud_detection"},
        "validator": "system",
        "timestamp": time.Now().Unix(),
    },
)

// Save the transition
err = db.Save(workflow).Error
```

### Querying Workflows

```go
// Find by payment ID
var workflow financialDomain.PaymentWorkflow
err := db.Where("payment_id = ?", paymentID).First(&workflow).Error

// Find by state
var workflows []financialDomain.PaymentWorkflow
err := db.Where("current_state = ?", "processing").Find(&workflows).Error

// Complex queries with JSONB
err := db.Where("metadata->>'provider' = ?", "orange_money").Find(&workflows).Error
```

### Accessing Complex Data

```go
// Access steps
for i, step := range workflow.Steps {
    fmt.Printf("Step %d: %s (%s)\n", i+1, step.Name, step.State)
    
    // Access step metadata
    if validator, ok := step.Metadata["validator"]; ok {
        fmt.Printf("Validated by: %s\n", validator)
    }
}

// Access workflow metadata
if customerData, ok := workflow.Metadata["customer_data"]; ok {
    if data, ok := customerData.(map[string]interface{}); ok {
        if phone, ok := data["phone"]; ok {
            fmt.Printf("Customer phone: %s\n", phone)
        }
    }
}
```

## Performance Considerations

### 1. JSONB Indexing
PostgreSQL JSONB supports efficient indexing:

```sql
-- Index on metadata fields
CREATE INDEX idx_payment_workflows_metadata_provider 
ON payment_workflows USING GIN ((metadata->>'provider'));

-- Index on steps array
CREATE INDEX idx_payment_workflows_steps 
ON payment_workflows USING GIN (steps);
```

### 2. Query Optimization

```go
// Efficient queries using JSONB operators
var workflows []PaymentWorkflow

// Query by metadata field
err := db.Where("metadata->>'provider' = ?", "orange_money").Find(&workflows).Error

// Query by array contains
err := db.Where("metadata->'business_rules' ? ?", "fraud_check").Find(&workflows).Error

// Query by nested object
err := db.Where("metadata->'customer_data'->>'verification_level' = ?", "premium").Find(&workflows).Error
```

### 3. Memory Usage
The Value/Scanner implementation is memory-efficient:
- Empty slices return minimal JSON: `"[]"`
- Empty maps return minimal JSON: `"{}"`
- No unnecessary allocations during serialization

## Testing

### Unit Tests for Serialization

```go
func TestWorkflowStepsValueScanner(t *testing.T) {
    // Create test steps
    steps := WorkflowSteps{
        {
            ID:     domain.NewID(),
            Name:   "validate",
            Action: ActionValidate,
            Metadata: WorkflowMetadata{
                "rule": "basic",
                "complex": map[string]interface{}{
                    "nested": []int{1, 2, 3},
                },
            },
        },
    }
    
    // Test Value() method
    value, err := steps.Value()
    assert.NoError(t, err)
    assert.NotNil(t, value)
    
    // Test Scan() method
    var scannedSteps WorkflowSteps
    err = scannedSteps.Scan(value)
    assert.NoError(t, err)
    assert.Equal(t, len(steps), len(scannedSteps))
    assert.Equal(t, steps[0].Name, scannedSteps[0].Name)
}
```

### Integration Tests

```go
func TestWorkflowDatabasePersistence(t *testing.T) {
    // Create workflow with complex data
    workflow := createComplexWorkflow()
    
    // Save to database
    err := db.Create(workflow).Error
    assert.NoError(t, err)
    
    // Retrieve from database
    var retrieved PaymentWorkflow
    err = db.First(&retrieved, workflow.ID).Error
    assert.NoError(t, err)
    
    // Verify complex data integrity
    assert.Equal(t, len(workflow.Steps), len(retrieved.Steps))
    assert.Equal(t, len(workflow.Metadata), len(retrieved.Metadata))
}
```

## Migration Strategy

### Development to Production Migration

1. **Phase 1**: Deploy without PaymentWorkflow
```go
// Temporarily exclude from AutoMigrate
// &financialDomain.PaymentWorkflow{},
```

2. **Phase 2**: Enable after verification
```go
// Re-enable once ready
&financialDomain.PaymentWorkflow{},
```

3. **Phase 3**: Data migration (if needed)
```sql
-- Migrate existing data if any
UPDATE payment_workflows 
SET steps = '[]'::jsonb 
WHERE steps IS NULL;
```

## Best Practices

### 1. Type Safety
Always use the custom types for consistency:
```go
// Good
metadata := WorkflowMetadata{"key": "value"}

// Avoid
metadata := map[string]interface{}{"key": "value"}
```

### 2. Error Handling
Handle scanning errors gracefully:
```go
func (ws *WorkflowSteps) Scan(value interface{}) error {
    if value == nil {
        *ws = WorkflowSteps{}
        return nil
    }
    // ... rest of implementation
}
```

### 3. JSON Validation
Consider adding JSON schema validation for complex metadata:
```go
func (wm WorkflowMetadata) Validate() error {
    // Implement validation logic
    return nil
}
```

### 4. Migration Safety
Always test migrations in staging environment:
```bash
# Test migration
go run scripts/test_workflow_migration.go

# Verify data integrity
go run scripts/verify_workflow_data.go
```

## Troubleshooting

### Common Issues

#### 1. "cannot scan into WorkflowSteps"
**Cause**: Database value is not JSON format
**Solution**: Ensure GORM tag is `gorm:"type:jsonb"`

#### 2. Empty data after retrieval
**Cause**: Scanning null values incorrectly
**Solution**: Handle nil values in Scan method

#### 3. Performance issues with large JSON
**Cause**: Inefficient JSONB queries
**Solution**: Add appropriate JSONB indexes

### Debugging Tips

```go
// Log JSON during development
func (ws WorkflowSteps) Value() (driver.Value, error) {
    json, err := json.Marshal(ws)
    if err == nil {
        log.Printf("WorkflowSteps JSON: %s", string(json))
    }
    return json, err
}
```

## Conclusion

The PaymentWorkflow GORM implementation provides:

✅ **Type Safety**: Custom Go types maintain compile-time type checking  
✅ **Performance**: Efficient JSONB storage and querying in PostgreSQL  
✅ **Flexibility**: Support for arbitrary nested data structures  
✅ **Maintainability**: Clean separation of concerns with Value/Scanner interfaces  
✅ **Scalability**: Optimized for high-throughput financial operations  

This implementation serves as a reference for handling complex data structures with GORM while maintaining both performance and type safety.
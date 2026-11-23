# MAAGI Bulk Import Deployment & Testing Guide

This guide provides comprehensive instructions for deploying and testing the bulk import feature in production environments.

## Table of Contents

1. [Pre-Deployment Checklist](#pre-deployment-checklist)
2. [Environment Setup](#environment-setup)
3. [Database Migration](#database-migration)
4. [Testing Strategy](#testing-strategy)
5. [Performance Testing](#performance-testing)
6. [Production Deployment](#production-deployment)
7. [Monitoring & Alerts](#monitoring--alerts)
8. [Troubleshooting](#troubleshooting)

## Pre-Deployment Checklist

### Code Review Checklist ✅

- [ ] All bulk import domain models implemented
- [ ] CSV parsing utilities with proper validation
- [ ] Import services with error handling
- [ ] REST API endpoints with authentication
- [ ] WebSocket progress tracking
- [ ] Repository implementations
- [ ] Comprehensive unit tests
- [ ] Integration tests
- [ ] API documentation
- [ ] Security review completed

### Infrastructure Requirements ✅

- [ ] Database schema changes reviewed
- [ ] File upload storage configured (S3/local)
- [ ] WebSocket support enabled
- [ ] Background job processing (if using async)
- [ ] Monitoring and logging setup
- [ ] Rate limiting configured
- [ ] Security headers configured

### Dependencies ✅

- [ ] GORM for database operations
- [ ] Gin for HTTP routing
- [ ] Gorilla WebSocket for real-time updates
- [ ] CSV parsing libraries
- [ ] Authentication middleware
- [ ] File upload handling

## Environment Setup

### Development Environment

```bash
# 1. Clone repository and checkout feature branch
git clone https://github.com/your-org/maagi.git
cd maagi
git checkout feature/bulk-import

# 2. Install dependencies
go mod download

# 3. Setup environment variables
cp .env.example .env.local

# Edit .env.local with:
# DATABASE_URL=postgres://user:pass@localhost:5432/maagi_dev
# JWT_SECRET=your-jwt-secret
# UPLOAD_PATH=/tmp/uploads
# MAX_UPLOAD_SIZE=52428800  # 50MB
# WEBSOCKET_ORIGIN=http://localhost:3000

# 4. Run database migrations
make migrate-up

# 5. Start development server
make dev
```

### Staging Environment

```bash
# 1. Deploy to staging server
docker-compose -f docker-compose.staging.yml up -d

# 2. Run database migrations
docker exec maagi-api make migrate-up

# 3. Verify services
curl -H "Authorization: Bearer $STAGING_TOKEN" \
     https://staging-api.maagi.sn/v1/health

# 4. Test upload limits
curl -X POST https://staging-api.maagi.sn/v1/imports/templates/owners \
     -H "Authorization: Bearer $STAGING_TOKEN"
```

### Production Environment

```yaml
# docker-compose.production.yml additions
version: '3.8'
services:
  api:
    environment:
      - MAX_UPLOAD_SIZE=52428800
      - UPLOAD_PATH=/app/uploads
      - WEBSOCKET_ORIGINS=https://app.maagi.sn,https://dashboard.maagi.sn
      - IMPORT_BATCH_SIZE=100
      - IMPORT_TIMEOUT=300
    volumes:
      - uploads:/app/uploads
    deploy:
      resources:
        limits:
          memory: 2G
          cpus: '1.0'

volumes:
  uploads:
    driver: local
```

## Database Migration

### Required Tables

The bulk import feature requires the following database schema:

```sql
-- Bulk import jobs table
CREATE TABLE IF NOT EXISTS bulk_import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    job_type VARCHAR(50) NOT NULL CHECK (job_type IN ('owners', 'properties', 'renters')),
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'validating', 'processing', 'completed', 'failed', 'cancelled')),
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT NOT NULL,
    total_records INTEGER DEFAULT 0,
    processed_count INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    error_count INTEGER DEFAULT 0,
    skipped_count INTEGER DEFAULT 0,
    progress DECIMAL(5,2) DEFAULT 0.0,
    import_options JSONB DEFAULT '{}',
    summary JSONB DEFAULT '{}',
    error_summary JSONB DEFAULT '[]',
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    estimated_completion TIMESTAMP WITH TIME ZONE,
    created_by UUID REFERENCES users(id),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes for performance
CREATE INDEX idx_bulk_import_jobs_tenant_id ON bulk_import_jobs(tenant_id);
CREATE INDEX idx_bulk_import_jobs_status ON bulk_import_jobs(status);
CREATE INDEX idx_bulk_import_jobs_job_type ON bulk_import_jobs(job_type);
CREATE INDEX idx_bulk_import_jobs_created_at ON bulk_import_jobs(created_at);

-- Import validation errors table
CREATE TABLE IF NOT EXISTS import_validation_errors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES bulk_import_jobs(id) ON DELETE CASCADE,
    row_number INTEGER NOT NULL,
    field_name VARCHAR(255) NOT NULL,
    error_message TEXT NOT NULL,
    error_code VARCHAR(100) NOT NULL,
    severity VARCHAR(20) DEFAULT 'error' CHECK (severity IN ('error', 'warning')),
    raw_value TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for error queries
CREATE INDEX idx_import_validation_errors_job_id ON import_validation_errors(job_id);
CREATE INDEX idx_import_validation_errors_severity ON import_validation_errors(severity);
```

### Migration Commands

```bash
# Development
make migrate-up

# Staging
docker exec maagi-staging-api make migrate-up

# Production (with backup)
pg_dump maagi_production > backup_$(date +%Y%m%d_%H%M%S).sql
docker exec maagi-production-api make migrate-up
```

## Testing Strategy

### Unit Tests

```go
// Test CSV parsing functionality
func TestCSVParser(t *testing.T) {
    parser := shared.NewCSVParser(',')
    
    // Test valid CSV
    data := "first_name,last_name,email\nJohn,Doe,john@example.com"
    records, err := parser.Parse(strings.NewReader(data))
    assert.NoError(t, err)
    assert.Len(t, records, 1)
    
    // Test invalid CSV
    invalidData := "first_name,last_name\nJohn"
    _, err = parser.Parse(strings.NewReader(invalidData))
    assert.Error(t, err)
}

// Test import validation
func TestOwnerImportValidation(t *testing.T) {
    validator := services.NewImportValidator()
    
    // Valid owner data
    validOwner := map[string]string{
        "first_name": "John",
        "last_name": "Doe",
        "email": "john@example.com",
        "phone": "+221771234567",
    }
    
    errors := validator.ValidateOwner(validOwner)
    assert.Empty(t, errors)
    
    // Invalid email
    invalidOwner := map[string]string{
        "first_name": "John",
        "last_name": "Doe",
        "email": "invalid-email",
    }
    
    errors = validator.ValidateOwner(invalidOwner)
    assert.NotEmpty(t, errors)
    assert.Contains(t, errors[0].Message, "Invalid email format")
}
```

### Integration Tests

```go
func TestBulkImportAPI(t *testing.T) {
    // Setup test database and server
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    server := setupTestServer(t, db)
    defer server.Close()
    
    // Create test CSV file
    csvContent := `first_name,last_name,email,phone
John,Doe,john@example.com,+221771234567
Jane,Smith,jane@example.com,+221771234568`
    
    csvFile := createTempCSVFile(t, csvContent)
    defer os.Remove(csvFile)
    
    // Test file upload
    resp := uploadTestFile(t, server.URL, csvFile, "owners")
    assert.Equal(t, http.StatusCreated, resp.StatusCode)
    
    var job domain.BulkImportJob
    err := json.NewDecoder(resp.Body).Decode(&job)
    assert.NoError(t, err)
    assert.Equal(t, "owners", job.JobType)
    assert.Equal(t, "pending", job.Status)
    
    // Test job processing
    processResp := processTestJob(t, server.URL, job.ID)
    assert.Equal(t, http.StatusAccepted, processResp.StatusCode)
    
    // Wait for completion and verify results
    finalJob := waitForJobCompletion(t, server.URL, job.ID)
    assert.Equal(t, "completed", finalJob.Status)
    assert.Equal(t, 2, finalJob.TotalRecords)
    assert.Equal(t, 2, finalJob.SuccessCount)
    assert.Equal(t, 0, finalJob.ErrorCount)
}
```

### End-to-End Tests

```bash
#!/bin/bash
# e2e-test.sh - End-to-end test script

set -e

API_BASE="http://localhost:8080/v1"
TOKEN="test-jwt-token"

echo "Running E2E tests for bulk import..."

# 1. Download templates
echo "Testing template download..."
curl -H "Authorization: Bearer $TOKEN" \
     "$API_BASE/imports/templates/owners" \
     -o owners_template.csv

if [ ! -f owners_template.csv ]; then
    echo "❌ Template download failed"
    exit 1
fi

# 2. Create test data
echo "Creating test data..."
cat > test_owners.csv << EOF
first_name,last_name,email,phone,address,city,id_number
John,Doe,john.doe@example.com,+221771234567,123 Main St,Dakar,1234567890123
Jane,Smith,jane.smith@example.com,+221771234568,456 Oak Ave,Dakar,1234567890124
Bob,Johnson,bob.johnson@example.com,+221771234569,789 Pine Rd,Thiès,1234567890125
EOF

# 3. Upload and process
echo "Testing file upload..."
JOB_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
    -H "Authorization: Bearer $TOKEN" \
    -F "file=@test_owners.csv" \
    -F "job_type=owners" \
    -F "skip_duplicates=true")

JOB_ID=$(echo $JOB_RESPONSE | jq -r '.id')

if [ "$JOB_ID" = "null" ]; then
    echo "❌ Job creation failed"
    echo $JOB_RESPONSE
    exit 1
fi

echo "Job created: $JOB_ID"

# 4. Process job
echo "Processing job..."
curl -s -X POST "$API_BASE/imports/jobs/$JOB_ID/process" \
    -H "Authorization: Bearer $TOKEN" > /dev/null

# 5. Wait for completion
echo "Waiting for completion..."
for i in {1..30}; do
    JOB_STATUS=$(curl -s "$API_BASE/imports/jobs/$JOB_ID" \
        -H "Authorization: Bearer $TOKEN" | jq -r '.status')
    
    echo "Status: $JOB_STATUS"
    
    if [ "$JOB_STATUS" = "completed" ]; then
        echo "✅ Import completed successfully"
        break
    elif [ "$JOB_STATUS" = "failed" ]; then
        echo "❌ Import failed"
        curl -s "$API_BASE/imports/jobs/$JOB_ID" \
            -H "Authorization: Bearer $TOKEN" | jq '.error_summary'
        exit 1
    fi
    
    sleep 2
done

# 6. Verify results
FINAL_STATUS=$(curl -s "$API_BASE/imports/jobs/$JOB_ID" \
    -H "Authorization: Bearer $TOKEN")

SUCCESS_COUNT=$(echo $FINAL_STATUS | jq '.success_count')
ERROR_COUNT=$(echo $FINAL_STATUS | jq '.error_count')

echo "✅ E2E test completed successfully"
echo "Records processed: $SUCCESS_COUNT"
echo "Errors: $ERROR_COUNT"

# Cleanup
rm -f owners_template.csv test_owners.csv

echo "🎉 All tests passed!"
```

## Performance Testing

### Load Testing Script

```javascript
// load-test.js - Using k6 for load testing
import http from 'k6/http';
import { check, sleep } from 'k6';
import { FormData } from 'https://jslib.k6.io/formdata/0.0.2/index.js';

export let options = {
    stages: [
        { duration: '2m', target: 10 },  // Ramp up to 10 users
        { duration: '5m', target: 10 },  // Stay at 10 users
        { duration: '2m', target: 20 },  // Ramp up to 20 users
        { duration: '5m', target: 20 },  // Stay at 20 users
        { duration: '2m', target: 0 },   // Ramp down to 0 users
    ],
    thresholds: {
        http_req_duration: ['p(95)<5000'], // 95% of requests under 5s
        http_req_failed: ['rate<0.1'],      // Error rate under 10%
    },
};

const API_BASE = 'http://localhost:8080/v1';
const TOKEN = 'your-test-token';

export default function() {
    // Create test CSV data
    const csvData = `first_name,last_name,email,phone
User${__VU}_${__ITER},Test,user${__VU}_${__ITER}@example.com,+22177123456${__VU}`;
    
    // Upload file
    const formData = new FormData();
    formData.append('file', http.file(csvData, 'test.csv', 'text/csv'));
    formData.append('job_type', 'owners');
    formData.append('skip_duplicates', 'true');
    
    const uploadResponse = http.post(`${API_BASE}/imports/jobs`, formData.body(), {
        headers: {
            'Authorization': `Bearer ${TOKEN}`,
            'Content-Type': formData.contentType,
        },
    });
    
    check(uploadResponse, {
        'upload status is 201': (r) => r.status === 201,
        'job ID returned': (r) => JSON.parse(r.body).id !== undefined,
    });
    
    if (uploadResponse.status === 201) {
        const job = JSON.parse(uploadResponse.body);
        
        // Process job
        const processResponse = http.post(`${API_BASE}/imports/jobs/${job.id}/process`, null, {
            headers: {
                'Authorization': `Bearer ${TOKEN}`,
            },
        });
        
        check(processResponse, {
            'process status is 202': (r) => r.status === 202,
        });
    }
    
    sleep(1);
}
```

### Memory and CPU Testing

```bash
#!/bin/bash
# performance-test.sh

echo "Starting performance tests..."

# 1. Create large test file (10,000 records)
echo "Creating large test dataset..."
cat > large_test.csv << 'EOF'
first_name,last_name,email,phone,address,city,id_number
EOF

for i in {1..10000}; do
    echo "User$i,Test$i,user$i@example.com,+22177123$i,Address $i,Dakar,123456789012$i" >> large_test.csv
done

# 2. Monitor system resources during import
echo "Starting resource monitoring..."
top -pid $(pgrep -f "maagi-api") -l 0 -s 1 > cpu_usage.log &
MONITOR_PID=$!

# 3. Run import
echo "Uploading large file..."
time curl -X POST "http://localhost:8080/v1/imports/jobs" \
    -H "Authorization: Bearer $TOKEN" \
    -F "file=@large_test.csv" \
    -F "job_type=owners" \
    -F "batch_size=100" \
    -F "continue_on_error=true"

# 4. Stop monitoring
kill $MONITOR_PID

# 5. Analyze results
echo "Performance test completed. Check cpu_usage.log for resource usage."

# Cleanup
rm -f large_test.csv cpu_usage.log
```

## Production Deployment

### Deployment Steps

1. **Pre-deployment**
```bash
# 1. Create deployment branch
git checkout -b deploy/bulk-import-v1.0
git push origin deploy/bulk-import-v1.0

# 2. Build and test Docker image
docker build -t maagi-api:bulk-import .
docker run --rm maagi-api:bulk-import go test ./...

# 3. Tag for production
docker tag maagi-api:bulk-import maagi-api:v1.0.0-bulk-import
```

2. **Database Migration**
```bash
# 1. Backup production database
kubectl exec -it postgres-0 -- pg_dump maagi > backup-$(date +%Y%m%d).sql

# 2. Apply migrations
kubectl apply -f migrations/bulk-import.yaml

# 3. Verify schema
kubectl exec -it postgres-0 -- psql maagi -c "\d bulk_import_jobs"
```

3. **Application Deployment**
```bash
# 1. Update Kubernetes deployment
kubectl set image deployment/maagi-api maagi-api=maagi-api:v1.0.0-bulk-import

# 2. Wait for rollout
kubectl rollout status deployment/maagi-api

# 3. Verify health
kubectl get pods -l app=maagi-api
curl -H "Authorization: Bearer $PROD_TOKEN" https://api.maagi.sn/v1/health
```

4. **Feature Validation**
```bash
# 1. Test template download
curl -H "Authorization: Bearer $PROD_TOKEN" \
     https://api.maagi.sn/v1/imports/templates/owners \
     -o owners_template.csv

# 2. Test small import
# Create small test file and upload
# Monitor logs for any issues
```

### Rollback Plan

```bash
#!/bin/bash
# rollback.sh

echo "Starting rollback procedure..."

# 1. Rollback application
kubectl rollout undo deployment/maagi-api

# 2. Wait for rollback
kubectl rollout status deployment/maagi-api

# 3. Verify old version is running
kubectl get pods -l app=maagi-api

# 4. If database changes need rollback
# kubectl apply -f migrations/rollback-bulk-import.yaml

echo "Rollback completed. Verify application functionality."
```

## Monitoring & Alerts

### Application Metrics

```go
// Add Prometheus metrics to your application
var (
    importJobsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "maagi_import_jobs_total",
            Help: "Total number of import jobs created",
        },
        []string{"job_type", "status"},
    )
    
    importDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "maagi_import_duration_seconds",
            Help: "Time taken to complete import jobs",
        },
        []string{"job_type"},
    )
    
    importRecordsProcessed = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "maagi_import_records_processed_total",
            Help: "Total number of records processed in imports",
        },
        []string{"job_type", "result"},
    )
)

// In your import service
func (s *BulkImportService) ProcessJob(jobID string) error {
    start := time.Now()
    job, err := s.repo.GetByID(jobID)
    if err != nil {
        return err
    }
    
    defer func() {
        importDuration.WithLabelValues(job.JobType).Observe(time.Since(start).Seconds())
        importJobsTotal.WithLabelValues(job.JobType, job.Status).Inc()
    }()
    
    // Process job...
    return nil
}
```

### Grafana Dashboard

```json
{
  "dashboard": {
    "title": "MAAGI Bulk Import Monitoring",
    "panels": [
      {
        "title": "Import Jobs per Hour",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(maagi_import_jobs_total[1h])",
            "legendFormat": "{{job_type}} - {{status}}"
          }
        ]
      },
      {
        "title": "Import Duration",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, maagi_import_duration_seconds_bucket)",
            "legendFormat": "95th percentile"
          }
        ]
      },
      {
        "title": "Error Rate",
        "type": "stat",
        "targets": [
          {
            "expr": "rate(maagi_import_jobs_total{status=\"failed\"}[5m]) / rate(maagi_import_jobs_total[5m])",
            "legendFormat": "Error Rate"
          }
        ]
      }
    ]
  }
}
```

### Alert Rules

```yaml
# alerts.yaml
groups:
  - name: maagi_bulk_import
    rules:
      - alert: HighImportErrorRate
        expr: rate(maagi_import_jobs_total{status="failed"}[5m]) / rate(maagi_import_jobs_total[5m]) > 0.1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High import error rate detected"
          description: "Import error rate is {{ $value | humanizePercentage }} over the last 5 minutes"
      
      - alert: ImportJobStuck
        expr: time() - max(maagi_import_job_started_timestamp) > 1800
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "Import job appears to be stuck"
          description: "An import job has been running for more than 30 minutes"
      
      - alert: HighMemoryUsage
        expr: container_memory_usage_bytes{container="maagi-api"} / container_spec_memory_limit_bytes > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage during imports"
          description: "API container memory usage is {{ $value | humanizePercentage }}"
```

## Troubleshooting

### Common Issues

1. **File Upload Failures**
```bash
# Check file size limits
curl -I -X POST https://api.maagi.sn/v1/imports/jobs \
     -H "Authorization: Bearer $TOKEN" \
     -F "file=@large_file.csv"

# Check nginx/ingress limits
kubectl logs -l app=nginx-ingress | grep "413"
```

2. **WebSocket Connection Issues**
```javascript
// Debug WebSocket connections
const ws = new WebSocket('ws://api.maagi.sn/v1/imports/progress/job-id', {
    headers: { 'Authorization': 'Bearer token' }
});

ws.onerror = (error) => {
    console.log('WebSocket error:', error);
    console.log('ReadyState:', ws.readyState);
};
```

3. **Database Performance Issues**
```sql
-- Check for slow queries
SELECT query, mean_time, calls 
FROM pg_stat_statements 
WHERE query LIKE '%bulk_import%' 
ORDER BY mean_time DESC;

-- Check index usage
SELECT schemaname, tablename, attname, n_distinct, correlation 
FROM pg_stats 
WHERE tablename = 'bulk_import_jobs';
```

4. **Memory Leaks**
```bash
# Monitor Go heap
curl http://localhost:8080/debug/pprof/heap > heap.prof
go tool pprof heap.prof

# Check for goroutine leaks
curl http://localhost:8080/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof
```

### Log Analysis

```bash
# Search for import-related errors
kubectl logs -l app=maagi-api | grep -i "import\|bulk" | grep -i "error\|fail"

# Monitor job processing
kubectl logs -l app=maagi-api -f | grep "Processing batch"

# Check WebSocket connections
kubectl logs -l app=maagi-api | grep -i "websocket"
```

### Performance Optimization

1. **Database Optimization**
```sql
-- Add additional indexes if needed
CREATE INDEX CONCURRENTLY idx_bulk_import_jobs_tenant_status 
ON bulk_import_jobs(tenant_id, status) 
WHERE status IN ('processing', 'pending');

-- Analyze table statistics
ANALYZE bulk_import_jobs;
```

2. **Application Tuning**
```go
// Optimize batch processing
const (
    DefaultBatchSize = 100
    MaxBatchSize = 1000
    MinBatchSize = 10
)

func (s *ImportService) OptimizeBatchSize(recordCount int) int {
    // Adjust batch size based on record count and available memory
    if recordCount < 1000 {
        return MinBatchSize
    } else if recordCount > 50000 {
        return MaxBatchSize
    }
    return DefaultBatchSize
}
```

3. **Resource Limits**
```yaml
# kubernetes/deployment.yaml
resources:
  limits:
    memory: "2Gi"
    cpu: "1000m"
  requests:
    memory: "1Gi"
    cpu: "500m"
```

This deployment and testing guide ensures a smooth rollout of the bulk import feature with comprehensive monitoring and troubleshooting capabilities.
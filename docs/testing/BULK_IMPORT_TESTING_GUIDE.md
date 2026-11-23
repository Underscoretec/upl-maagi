# MAAGI Bulk Import API Testing Guide

This guide provides step-by-step instructions for testing the bulk import functionality using cURL and Postman.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Environment Setup](#environment-setup)
3. [Authentication](#authentication)
4. [Testing with cURL](#testing-with-curl)
5. [Testing with Postman](#testing-with-postman)
6. [WebSocket Testing](#websocket-testing)
7. [Test Scenarios](#test-scenarios)
8. [Troubleshooting](#troubleshooting)

## Prerequisites

### Required Tools
- cURL (command line)
- Postman (desktop app or web version)
- WebSocket testing tool (optional: wscat, Postman)
- Text editor for creating CSV files

### API Endpoints
```
Base URL: http://localhost:8080/v1 (development)
Base URL: https://api.maagi.sn/v1 (production)

Endpoints:
- POST   /imports/jobs              - Create import job
- GET    /imports/jobs              - List import jobs
- GET    /imports/jobs/{id}         - Get job details
- POST   /imports/jobs/{id}/process - Process job
- POST   /imports/jobs/{id}/validate - Validate job
- POST   /imports/jobs/{id}/cancel  - Cancel job
- GET    /imports/templates/{type}  - Download template
- WS     /imports/progress/{id}     - Progress updates
```

## Environment Setup

### 1. Start the MAAGI API Server

```bash
# Development mode
cd /Users/animr/work/ethos/maagi
make dev

# Or using Docker
docker-compose up -d api

# Verify server is running
curl http://localhost:8080/health
```

### 2. Environment Variables

```bash
# Set your environment variables
export API_BASE="http://localhost:8080/v1"
export JWT_TOKEN="your-jwt-token-here"

# For production testing
export API_BASE="https://api.maagi.sn/v1"
export JWT_TOKEN="your-production-token"
```

### 3. Create Test Data Files

Create sample CSV files for testing:

**owners_test.csv**:
```csv
first_name,last_name,email,phone,address,city,id_number,bank_name,bank_account_number,bank_account_type
John,Doe,john.doe@example.com,+221771234567,123 Main St,Dakar,1234567890123,UBA Senegal,1234567890,current
Jane,Smith,jane.smith@example.com,+221771234568,456 Oak Ave,Dakar,1234567890124,SGBS,0987654321,savings
Bob,Johnson,bob.johnson@example.com,+221771234569,789 Pine Rd,Thiès,1234567890125,BHS,1122334455,current
```

**properties_test.csv**:
```csv
name,address,city,property_type,bedrooms,bathrooms,rent_amount,currency,owner_email,description
Apartment Dakar 1,123 Main St Apt 1,Dakar,apartment,2,1,150000,XOF,john.doe@example.com,Modern 2-bedroom apartment
Villa Thiès,456 Oak Ave,Thiès,house,4,3,300000,XOF,jane.smith@example.com,Spacious family villa
Studio Plateau,789 Pine Rd Unit 5,Dakar,studio,1,1,80000,XOF,bob.johnson@example.com,Cozy studio in Plateau
```

**renters_test.csv**:
```csv
first_name,last_name,email,phone,property_address,move_in_date,emergency_contact_name,emergency_contact_phone,id_number
Alice,Brown,alice.brown@example.com,+221771234570,123 Main St Apt 1,2024-01-15,Bob Brown,+221771234571,1234567890126
Charlie,Wilson,charlie.wilson@example.com,+221771234572,456 Oak Ave,2024-02-01,Diana Wilson,+221771234573,1234567890127
Eva,Davis,eva.davis@example.com,+221771234574,789 Pine Rd Unit 5,2024-03-01,Frank Davis,+221771234575,1234567890128
```

## Authentication

### Getting a JWT Token

```bash
# Login to get token (adjust endpoint based on your auth system)
curl -X POST "$API_BASE/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@maagi.sn",
    "password": "your-password"
  }'

# Response will contain JWT token
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2024-01-15T10:30:00Z"
}

# Set token for subsequent requests
export JWT_TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## Testing with cURL

### 1. Download CSV Templates

```bash
# Download owners template
curl -H "Authorization: Bearer $JWT_TOKEN" \
     "$API_BASE/imports/templates/owners" \
     -o owners_template.csv

# Download properties template  
curl -H "Authorization: Bearer $JWT_TOKEN" \
     "$API_BASE/imports/templates/properties" \
     -o properties_template.csv

# Download renters template
curl -H "Authorization: Bearer $JWT_TOKEN" \
     "$API_BASE/imports/templates/renters" \
     -o renters_template.csv

echo "✅ Templates downloaded successfully"
```

### 2. Create Import Jobs

**Upload Owners CSV:**
```bash
# Create owners import job
OWNERS_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@owners_test.csv" \
  -F "job_type=owners" \
  -F "skip_duplicates=true" \
  -F "batch_size=50")

echo "Owners Job Response: $OWNERS_RESPONSE"

# Extract job ID
OWNERS_JOB_ID=$(echo $OWNERS_RESPONSE | jq -r '.id')
echo "Owners Job ID: $OWNERS_JOB_ID"
```

**Upload Properties CSV:**
```bash
# Create properties import job
PROPERTIES_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@properties_test.csv" \
  -F "job_type=properties" \
  -F "skip_duplicates=true" \
  -F "update_existing=true")

echo "Properties Job Response: $PROPERTIES_RESPONSE"

PROPERTIES_JOB_ID=$(echo $PROPERTIES_RESPONSE | jq -r '.id')
echo "Properties Job ID: $PROPERTIES_JOB_ID"
```

**Upload Renters CSV:**
```bash
# Create renters import job
RENTERS_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@renters_test.csv" \
  -F "job_type=renters" \
  -F "continue_on_error=true")

echo "Renters Job Response: $RENTERS_RESPONSE"

RENTERS_JOB_ID=$(echo $RENTERS_RESPONSE | jq -r '.id')
echo "Renters Job ID: $RENTERS_JOB_ID"
```

### 3. Validate Jobs (Optional)

```bash
# Validate owners import without processing
curl -s -X POST "$API_BASE/imports/jobs/$OWNERS_JOB_ID/validate" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.'

# Check validation results
curl -s "$API_BASE/imports/jobs/$OWNERS_JOB_ID" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.error_summary'
```

### 4. Process Import Jobs

```bash
# Process owners import
curl -s -X POST "$API_BASE/imports/jobs/$OWNERS_JOB_ID/process" \
  -H "Authorization: Bearer $JWT_TOKEN"

echo "✅ Started processing owners import"

# Process properties import (after owners complete)
curl -s -X POST "$API_BASE/imports/jobs/$PROPERTIES_JOB_ID/process" \
  -H "Authorization: Bearer $JWT_TOKEN"

echo "✅ Started processing properties import"

# Process renters import (after properties complete)
curl -s -X POST "$API_BASE/imports/jobs/$RENTERS_JOB_ID/process" \
  -H "Authorization: Bearer $JWT_TOKEN"

echo "✅ Started processing renters import"
```

### 5. Monitor Job Status

```bash
# Function to check job status
check_job_status() {
    local job_id=$1
    local job_type=$2
    
    echo "Checking status for $job_type job: $job_id"
    
    local status=$(curl -s "$API_BASE/imports/jobs/$job_id" \
        -H "Authorization: Bearer $JWT_TOKEN" | jq -r '.status')
    
    echo "Status: $status"
    
    # Get detailed job info
    curl -s "$API_BASE/imports/jobs/$job_id" \
        -H "Authorization: Bearer $JWT_TOKEN" | jq '{
            id: .id,
            status: .status,
            progress: .progress,
            total_records: .total_records,
            processed_count: .processed_count,
            success_count: .success_count,
            error_count: .error_count,
            created_at: .created_at,
            completed_at: .completed_at
        }'
}

# Check all job statuses
check_job_status "$OWNERS_JOB_ID" "owners"
check_job_status "$PROPERTIES_JOB_ID" "properties"
check_job_status "$RENTERS_JOB_ID" "renters"
```

### 6. List All Import Jobs

```bash
# List recent import jobs
curl -s "$API_BASE/imports/jobs?limit=10&status=completed" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '{
    total: .total,
    jobs: [.jobs[] | {
      id: .id,
      job_type: .job_type,
      status: .status,
      file_name: .file_name,
      success_count: .success_count,
      error_count: .error_count,
      created_at: .created_at
    }]
  }'

# Filter by job type
curl -s "$API_BASE/imports/jobs?job_type=owners&limit=5" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.'
```

### 7. Complete Testing Script

```bash
#!/bin/bash
# complete-test.sh - Complete testing script

set -e

# Configuration
API_BASE="http://localhost:8080/v1"
JWT_TOKEN="your-jwt-token-here"

echo "🚀 Starting MAAGI Bulk Import API Tests"

# 1. Test template downloads
echo "📥 Testing template downloads..."
curl -H "Authorization: Bearer $JWT_TOKEN" \
     "$API_BASE/imports/templates/owners" \
     -o owners_template.csv

if [ -s owners_template.csv ]; then
    echo "✅ Owners template downloaded"
else
    echo "❌ Failed to download owners template"
    exit 1
fi

# 2. Create and process owners import
echo "📤 Testing owners import..."
OWNERS_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@owners_test.csv" \
  -F "job_type=owners" \
  -F "skip_duplicates=true")

OWNERS_JOB_ID=$(echo $OWNERS_RESPONSE | jq -r '.id')

if [ "$OWNERS_JOB_ID" != "null" ]; then
    echo "✅ Owners job created: $OWNERS_JOB_ID"
    
    # Process job
    curl -s -X POST "$API_BASE/imports/jobs/$OWNERS_JOB_ID/process" \
      -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
    
    echo "⏳ Processing owners..."
    
    # Wait for completion
    for i in {1..30}; do
        STATUS=$(curl -s "$API_BASE/imports/jobs/$OWNERS_JOB_ID" \
            -H "Authorization: Bearer $JWT_TOKEN" | jq -r '.status')
        
        if [ "$STATUS" = "completed" ]; then
            echo "✅ Owners import completed"
            break
        elif [ "$STATUS" = "failed" ]; then
            echo "❌ Owners import failed"
            curl -s "$API_BASE/imports/jobs/$OWNERS_JOB_ID" \
                -H "Authorization: Bearer $JWT_TOKEN" | jq '.error_summary'
            exit 1
        fi
        
        sleep 2
    done
else
    echo "❌ Failed to create owners job"
    echo $OWNERS_RESPONSE
    exit 1
fi

# 3. Test properties import
echo "📤 Testing properties import..."
PROPERTIES_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@properties_test.csv" \
  -F "job_type=properties" \
  -F "skip_duplicates=true")

PROPERTIES_JOB_ID=$(echo $PROPERTIES_RESPONSE | jq -r '.id')

if [ "$PROPERTIES_JOB_ID" != "null" ]; then
    echo "✅ Properties job created: $PROPERTIES_JOB_ID"
    
    curl -s -X POST "$API_BASE/imports/jobs/$PROPERTIES_JOB_ID/process" \
      -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
    
    echo "⏳ Processing properties..."
    sleep 5  # Give it some time to process
else
    echo "❌ Failed to create properties job"
fi

# 4. List all jobs
echo "📊 Listing import jobs..."
curl -s "$API_BASE/imports/jobs?limit=5" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '{
    total: .total,
    jobs: [.jobs[] | {
      job_type: .job_type,
      status: .status,
      success_count: .success_count,
      error_count: .error_count
    }]
  }'

echo "🎉 Testing completed successfully!"

# Cleanup
rm -f owners_template.csv properties_template.csv renters_template.csv
```

## Testing with Postman

### 1. Import Postman Collection

Create a Postman collection with the following requests:

**Collection Setup:**
1. Create new collection: "MAAGI Bulk Import API"
2. Add collection variables:
   - `baseUrl`: `http://localhost:8080/v1`
   - `token`: `your-jwt-token`

### 2. Collection Variables Setup

In Postman, go to Collection → Variables and add:

```
baseUrl: http://localhost:8080/v1
token: your-jwt-token-here
ownersJobId: (will be set automatically)
propertiesJobId: (will be set automatically)
rentersJobId: (will be set automatically)
```

### 3. Postman Requests

**Request 1: Download Owners Template**
```
GET {{baseUrl}}/imports/templates/owners
Headers:
  Authorization: Bearer {{token}}

Tests:
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Response is CSV", function () {
    pm.expect(pm.response.headers.get("Content-Type")).to.include("text/csv");
});
```

**Request 2: Create Owners Import Job**
```
POST {{baseUrl}}/imports/jobs
Headers:
  Authorization: Bearer {{token}}

Body (form-data):
  file: [upload owners_test.csv]
  job_type: owners
  skip_duplicates: true
  batch_size: 50

Tests:
pm.test("Status code is 201", function () {
    pm.response.to.have.status(201);
});

pm.test("Job ID is returned", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.id).to.be.a('string');
    pm.collectionVariables.set("ownersJobId", jsonData.id);
});

pm.test("Job type is correct", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.job_type).to.eql("owners");
});
```

**Request 3: Validate Owners Job**
```
POST {{baseUrl}}/imports/jobs/{{ownersJobId}}/validate
Headers:
  Authorization: Bearer {{token}}

Tests:
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Validation completed", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.message).to.include("validation");
});
```

**Request 4: Process Owners Job**
```
POST {{baseUrl}}/imports/jobs/{{ownersJobId}}/process
Headers:
  Authorization: Bearer {{token}}

Tests:
pm.test("Status code is 202", function () {
    pm.response.to.have.status(202);
});

pm.test("Processing started", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.message).to.include("processing started");
});
```

**Request 5: Get Job Status**
```
GET {{baseUrl}}/imports/jobs/{{ownersJobId}}
Headers:
  Authorization: Bearer {{token}}

Tests:
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Job details returned", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.id).to.eql(pm.collectionVariables.get("ownersJobId"));
    pm.expect(jsonData.status).to.be.oneOf(["pending", "validating", "processing", "completed", "failed"]);
});

pm.test("Progress is valid", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.progress).to.be.at.least(0).and.at.most(100);
});
```

**Request 6: List Import Jobs**
```
GET {{baseUrl}}/imports/jobs?limit=10&status=completed
Headers:
  Authorization: Bearer {{token}}

Tests:
pm.test("Status code is 200", function () {
    pm.response.to.have.status(200);
});

pm.test("Jobs list returned", function () {
    var jsonData = pm.response.json();
    pm.expect(jsonData.jobs).to.be.an('array');
    pm.expect(jsonData.total).to.be.a('number');
});
```

### 4. Postman Test Automation

**Collection-level Pre-request Script:**
```javascript
// Set dynamic timestamp for file names
pm.collectionVariables.set("timestamp", Date.now());

// Auto-refresh token if needed
const tokenExpiry = pm.collectionVariables.get("tokenExpiry");
if (tokenExpiry && Date.now() > tokenExpiry) {
    // Token refresh logic here
    console.log("Token needs refresh");
}
```

**Collection-level Test Script:**
```javascript
// Log response details for debugging
console.log("Response Status:", pm.response.code);
console.log("Response Time:", pm.response.responseTime + "ms");

// Store common test data
if (pm.response.json && pm.response.json().id) {
    pm.globals.set("lastJobId", pm.response.json().id);
}
```

### 5. Postman Environment Setup

Create environments for different testing stages:

**Development Environment:**
```json
{
  "name": "Development",
  "values": [
    {
      "key": "baseUrl",
      "value": "http://localhost:8080/v1",
      "enabled": true
    },
    {
      "key": "token",
      "value": "dev-jwt-token",
      "enabled": true
    }
  ]
}
```

**Staging Environment:**
```json
{
  "name": "Staging",
  "values": [
    {
      "key": "baseUrl",
      "value": "https://staging-api.maagi.sn/v1",
      "enabled": true
    },
    {
      "key": "token",
      "value": "staging-jwt-token",
      "enabled": true
    }
  ]
}
```

## WebSocket Testing

### 1. Using wscat (Command Line)

```bash
# Install wscat
npm install -g wscat

# Connect to progress stream
wscat -c "ws://localhost:8080/v1/imports/progress/$OWNERS_JOB_ID" \
       -H "Authorization: Bearer $JWT_TOKEN"

# You'll receive progress updates like:
# {"type":"progress","job_id":"uuid","progress":25.5,"message":"Processing batch 1 of 4"}
# {"type":"progress","job_id":"uuid","progress":50.0,"message":"Processing batch 2 of 4"}
# {"type":"completed","job_id":"uuid","progress":100,"message":"Import completed successfully"}
```

### 2. Using Postman WebSocket

1. Create new WebSocket request in Postman
2. URL: `ws://localhost:8080/v1/imports/progress/{{ownersJobId}}`
3. Headers: `Authorization: Bearer {{token}}`
4. Connect and monitor real-time progress updates

### 3. Using Browser WebSocket

```html
<!DOCTYPE html>
<html>
<head>
    <title>MAAGI Import Progress Monitor</title>
</head>
<body>
    <div id="progress">
        <h3>Import Progress</h3>
        <div id="status">Connecting...</div>
        <progress id="progressBar" value="0" max="100"></progress>
        <div id="logs"></div>
    </div>

    <script>
        const jobId = 'your-job-id-here';
        const token = 'your-jwt-token';
        
        const ws = new WebSocket(`ws://localhost:8080/v1/imports/progress/${jobId}`);
        
        ws.onopen = function() {
            document.getElementById('status').textContent = 'Connected';
        };
        
        ws.onmessage = function(event) {
            const update = JSON.parse(event.data);
            const progressBar = document.getElementById('progressBar');
            const logs = document.getElementById('logs');
            
            progressBar.value = update.progress;
            
            const logEntry = document.createElement('div');
            logEntry.textContent = `${new Date().toLocaleTimeString()}: ${update.message} (${update.progress}%)`;
            logs.appendChild(logEntry);
            
            if (update.type === 'completed') {
                document.getElementById('status').textContent = 'Completed';
                ws.close();
            } else if (update.type === 'error') {
                document.getElementById('status').textContent = 'Failed';
                ws.close();
            }
        };
        
        ws.onerror = function(error) {
            document.getElementById('status').textContent = 'Connection Error';
            console.error('WebSocket error:', error);
        };
    </script>
</body>
</html>
```

## Test Scenarios

### 1. Happy Path Testing

```bash
# Test complete workflow
echo "Testing complete import workflow..."

# 1. Download template
curl -H "Authorization: Bearer $JWT_TOKEN" \
     "$API_BASE/imports/templates/owners" -o template.csv

# 2. Create valid CSV with template
head -1 template.csv > test_data.csv
echo "John,Doe,john@example.com,+221771234567,123 Main St,Dakar,1234567890123,UBA,1234567890,current" >> test_data.csv

# 3. Upload and process
JOB_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@test_data.csv" \
  -F "job_type=owners")

JOB_ID=$(echo $JOB_RESPONSE | jq -r '.id')

# 4. Process job
curl -s -X POST "$API_BASE/imports/jobs/$JOB_ID/process" \
  -H "Authorization: Bearer $JWT_TOKEN"

# 5. Monitor until completion
while true; do
    STATUS=$(curl -s "$API_BASE/imports/jobs/$JOB_ID" \
        -H "Authorization: Bearer $JWT_TOKEN" | jq -r '.status')
    
    echo "Status: $STATUS"
    
    if [ "$STATUS" = "completed" ]; then
        echo "✅ Import completed successfully"
        break
    elif [ "$STATUS" = "failed" ]; then
        echo "❌ Import failed"
        break
    fi
    
    sleep 2
done

# Cleanup
rm -f template.csv test_data.csv
```

### 2. Error Handling Testing

```bash
# Test validation errors
echo "Testing validation error handling..."

# Create CSV with validation errors
cat > invalid_data.csv << EOF
first_name,last_name,email,phone
John,Doe,invalid-email,invalid-phone
,Smith,jane@example.com,+221771234568
Bob,,bob@example.com,+221771234569
EOF

# Upload invalid data
ERROR_JOB_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@invalid_data.csv" \
  -F "job_type=owners" \
  -F "validate_only=true")

ERROR_JOB_ID=$(echo $ERROR_JOB_RESPONSE | jq -r '.id')

# Validate and check errors
curl -s -X POST "$API_BASE/imports/jobs/$ERROR_JOB_ID/validate" \
  -H "Authorization: Bearer $JWT_TOKEN"

# Check validation results
curl -s "$API_BASE/imports/jobs/$ERROR_JOB_ID" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.error_summary'

rm -f invalid_data.csv
```

### 3. Large File Testing

```bash
# Test large file upload
echo "Testing large file handling..."

# Create large CSV file (1000 records)
echo "first_name,last_name,email,phone,address,city,id_number" > large_file.csv

for i in {1..1000}; do
    echo "User$i,Test$i,user$i@example.com,+22177123$i,Address $i,Dakar,123456789012$i" >> large_file.csv
done

# Upload large file
LARGE_JOB_RESPONSE=$(curl -s -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@large_file.csv" \
  -F "job_type=owners" \
  -F "batch_size=100")

LARGE_JOB_ID=$(echo $LARGE_JOB_RESPONSE | jq -r '.id')

echo "Large file job created: $LARGE_JOB_ID"

# Monitor processing with batch updates
curl -s -X POST "$API_BASE/imports/jobs/$LARGE_JOB_ID/process" \
  -H "Authorization: Bearer $JWT_TOKEN"

rm -f large_file.csv
```

## Troubleshooting

### Common Issues and Solutions

1. **Authentication Errors (401)**
```bash
# Check token validity
curl -s "$API_BASE/auth/verify" \
  -H "Authorization: Bearer $JWT_TOKEN"

# Get new token if expired
curl -X POST "$API_BASE/auth/refresh" \
  -H "Authorization: Bearer $JWT_TOKEN"
```

2. **File Upload Errors (413)**
```bash
# Check file size
ls -la your_file.csv

# Test with smaller file
head -10 your_file.csv > small_test.csv
# Upload small_test.csv instead
```

3. **WebSocket Connection Issues**
```bash
# Test basic connectivity
curl -I "$API_BASE/health"

# Check WebSocket endpoint
wscat -c "ws://localhost:8080/v1/imports/progress/test" \
       -H "Authorization: Bearer $JWT_TOKEN"
```

4. **Validation Errors**
```bash
# Get detailed error information
curl -s "$API_BASE/imports/jobs/$JOB_ID" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.error_summary[] | {
    row: .row,
    field: .field,
    message: .message,
    code: .code
  }'
```

### Debug Mode

Enable verbose debugging in your requests:

```bash
# Add verbose flag to cURL
curl -v -X POST "$API_BASE/imports/jobs" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -F "file=@test.csv" \
  -F "job_type=owners"

# Check server logs
docker logs maagi-api -f | grep -i import
```

This comprehensive testing guide should help you thoroughly test the bulk import functionality using both cURL and Postman. Start with the simple examples and gradually move to more complex scenarios.
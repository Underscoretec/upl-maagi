# MAAGI Bulk Import Integration Guide

This guide provides practical examples for integrating with the MAAGI bulk import API to migrate customer assets from legacy systems.

## Table of Contents

1. [Quick Start](#quick-start)
2. [Authentication](#authentication)
3. [CSV File Preparation](#csv-file-preparation)
4. [API Integration Examples](#api-integration-examples)
5. [WebSocket Progress Monitoring](#websocket-progress-monitoring)
6. [Error Handling](#error-handling)
7. [Best Practices](#best-practices)
8. [SDK Examples](#sdk-examples)

## Quick Start

### Step 1: Obtain API Access
```bash
# Get your API token from MAAGI dashboard
export MAAGI_API_TOKEN="your-jwt-token-here"
export MAAGI_API_BASE="https://api.maagi.sn/v1"
```

### Step 2: Download CSV Templates
```bash
# Download templates for each import type
curl -H "Authorization: Bearer $MAAGI_API_TOKEN" \
     "$MAAGI_API_BASE/imports/templates/owners" \
     -o owners_template.csv

curl -H "Authorization: Bearer $MAAGI_API_TOKEN" \
     "$MAAGI_API_BASE/imports/templates/properties" \
     -o properties_template.csv

curl -H "Authorization: Bearer $MAAGI_API_TOKEN" \
     "$MAAGI_API_BASE/imports/templates/renters" \
     -o renters_template.csv
```

### Step 3: Create Your First Import Job
```bash
# Upload and create import job
curl -X POST "$MAAGI_API_BASE/imports/jobs" \
     -H "Authorization: Bearer $MAAGI_API_TOKEN" \
     -F "file=@your_owners_data.csv" \
     -F "job_type=owners" \
     -F "skip_duplicates=true"
```

## Authentication

All API requests require JWT authentication via the Authorization header:

```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### JavaScript Example
```javascript
const apiClient = axios.create({
  baseURL: 'https://api.maagi.sn/v1',
  headers: {
    'Authorization': `Bearer ${process.env.MAAGI_API_TOKEN}`,
    'Content-Type': 'application/json'
  }
});
```

### Python Example
```python
import requests

class MaagiClient:
    def __init__(self, api_token, base_url="https://api.maagi.sn/v1"):
        self.base_url = base_url
        self.headers = {
            'Authorization': f'Bearer {api_token}',
            'Content-Type': 'application/json'
        }
    
    def request(self, method, endpoint, **kwargs):
        url = f"{self.base_url}{endpoint}"
        return requests.request(method, url, headers=self.headers, **kwargs)
```

## CSV File Preparation

### Data Validation Checklist

Before uploading CSV files, ensure:

1. **File Format**: UTF-8 encoded CSV with comma separators
2. **Headers**: First row contains exact column names from template
3. **Required Fields**: All mandatory fields are populated
4. **Data Types**: Values match expected formats (emails, phones, dates)
5. **File Size**: Under 50MB per file

### Data Cleaning Script (Python)
```python
import pandas as pd
import re

def clean_csv_for_import(input_file, output_file, import_type):
    """Clean and validate CSV data for MAAGI import"""
    df = pd.read_csv(input_file)
    
    # Remove empty rows
    df = df.dropna(how='all')
    
    # Clean email addresses
    if 'email' in df.columns:
        df['email'] = df['email'].str.lower().str.strip()
        # Validate email format
        email_pattern = r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$'
        df = df[df['email'].str.match(email_pattern, na=False)]
    
    # Clean phone numbers (Senegal format)
    if 'phone' in df.columns:
        df['phone'] = df['phone'].astype(str).str.replace(r'[^\d+]', '', regex=True)
        # Ensure Senegal format (+221 followed by 9 digits)
        df['phone'] = df['phone'].apply(lambda x: f"+221{x[-9:]}" if len(x) >= 9 else x)
    
    # Validate required fields by import type
    required_fields = {
        'owners': ['first_name', 'last_name', 'email'],
        'properties': ['name', 'address', 'owner_email'],
        'renters': ['first_name', 'last_name', 'email', 'property_address']
    }
    
    for field in required_fields.get(import_type, []):
        df = df.dropna(subset=[field])
    
    # Save cleaned data
    df.to_csv(output_file, index=False, encoding='utf-8')
    print(f"Cleaned {len(df)} records for {import_type} import")
    
    return output_file

# Usage example
clean_csv_for_import('raw_owners.csv', 'owners_clean.csv', 'owners')
```

## API Integration Examples

### JavaScript/Node.js Complete Example

```javascript
const axios = require('axios');
const FormData = require('form-data');
const fs = require('fs');
const WebSocket = require('ws');

class MaagiBulkImporter {
    constructor(apiToken, baseUrl = 'https://api.maagi.sn/v1') {
        this.apiToken = apiToken;
        this.baseUrl = baseUrl;
        this.client = axios.create({
            baseURL: baseUrl,
            headers: {
                'Authorization': `Bearer ${apiToken}`
            }
        });
    }

    async uploadFile(filePath, jobType, options = {}) {
        const form = new FormData();
        form.append('file', fs.createReadStream(filePath));
        form.append('job_type', jobType);
        
        // Add optional parameters
        Object.entries(options).forEach(([key, value]) => {
            form.append(key, value.toString());
        });

        try {
            const response = await this.client.post('/imports/jobs', form, {
                headers: {
                    ...form.getHeaders(),
                    'Content-Type': 'multipart/form-data'
                }
            });
            
            console.log(`Created import job: ${response.data.id}`);
            return response.data;
        } catch (error) {
            console.error('Upload failed:', error.response?.data || error.message);
            throw error;
        }
    }

    async getJobStatus(jobId) {
        try {
            const response = await this.client.get(`/imports/jobs/${jobId}`);
            return response.data;
        } catch (error) {
            console.error('Failed to get job status:', error.response?.data || error.message);
            throw error;
        }
    }

    async processJob(jobId) {
        try {
            const response = await this.client.post(`/imports/jobs/${jobId}/process`);
            console.log(`Started processing job: ${jobId}`);
            return response.data;
        } catch (error) {
            console.error('Failed to process job:', error.response?.data || error.message);
            throw error;
        }
    }

    async validateJob(jobId) {
        try {
            const response = await this.client.post(`/imports/jobs/${jobId}/validate`);
            console.log(`Validation completed for job: ${jobId}`);
            return response.data;
        } catch (error) {
            console.error('Validation failed:', error.response?.data || error.message);
            throw error;
        }
    }

    monitorProgress(jobId, onProgress, onComplete, onError) {
        const wsUrl = `ws://localhost:8080/v1/imports/progress/${jobId}`;
        const ws = new WebSocket(wsUrl, {
            headers: {
                'Authorization': `Bearer ${this.apiToken}`
            }
        });

        ws.on('open', () => {
            console.log(`Connected to progress stream for job: ${jobId}`);
        });

        ws.on('message', (data) => {
            try {
                const update = JSON.parse(data.toString());
                
                switch (update.type) {
                    case 'progress':
                        if (onProgress) onProgress(update);
                        break;
                    case 'completed':
                        if (onComplete) onComplete(update);
                        ws.close();
                        break;
                    case 'error':
                        if (onError) onError(update);
                        ws.close();
                        break;
                }
            } catch (error) {
                console.error('Failed to parse progress update:', error);
            }
        });

        ws.on('error', (error) => {
            console.error('WebSocket error:', error);
            if (onError) onError(error);
        });

        return ws;
    }

    async importWithProgress(filePath, jobType, options = {}) {
        return new Promise(async (resolve, reject) => {
            try {
                // 1. Upload file
                const job = await this.uploadFile(filePath, jobType, options);
                
                // 2. Setup progress monitoring
                const ws = this.monitorProgress(
                    job.id,
                    (update) => {
                        console.log(`Progress: ${update.progress}% - ${update.message}`);
                    },
                    (update) => {
                        console.log('Import completed successfully!');
                        resolve(update);
                    },
                    (error) => {
                        console.error('Import failed:', error);
                        reject(error);
                    }
                );

                // 3. Start processing
                setTimeout(async () => {
                    try {
                        await this.processJob(job.id);
                    } catch (error) {
                        ws.close();
                        reject(error);
                    }
                }, 1000);

            } catch (error) {
                reject(error);
            }
        });
    }

    async listJobs(options = {}) {
        try {
            const params = new URLSearchParams(options);
            const response = await this.client.get(`/imports/jobs?${params}`);
            return response.data;
        } catch (error) {
            console.error('Failed to list jobs:', error.response?.data || error.message);
            throw error;
        }
    }

    async downloadTemplate(type) {
        try {
            const response = await this.client.get(`/imports/templates/${type}`, {
                responseType: 'blob'
            });
            
            const filename = `${type}_import_template.csv`;
            fs.writeFileSync(filename, response.data);
            console.log(`Template downloaded: ${filename}`);
            return filename;
        } catch (error) {
            console.error('Failed to download template:', error.response?.data || error.message);
            throw error;
        }
    }
}

// Usage Example
async function main() {
    const importer = new MaagiBulkImporter(process.env.MAAGI_API_TOKEN);
    
    try {
        // Download templates
        await importer.downloadTemplate('owners');
        
        // Import owners with progress monitoring
        const result = await importer.importWithProgress(
            './owners_data.csv',
            'owners',
            {
                skip_duplicates: true,
                batch_size: 50,
                continue_on_error: true
            }
        );
        
        console.log('Import Summary:', result.data.summary);
        
        // List all jobs
        const jobs = await importer.listJobs({ limit: 10, status: 'completed' });
        console.log(`Found ${jobs.total} completed jobs`);
        
    } catch (error) {
        console.error('Import process failed:', error);
    }
}

if (require.main === module) {
    main();
}

module.exports = MaagiBulkImporter;
```

### Python Complete Example

```python
import requests
import json
import time
import websocket
import threading
from pathlib import Path

class MaagiBulkImporter:
    def __init__(self, api_token, base_url="https://api.maagi.sn/v1"):
        self.api_token = api_token
        self.base_url = base_url
        self.session = requests.Session()
        self.session.headers.update({
            'Authorization': f'Bearer {api_token}'
        })
    
    def upload_file(self, file_path, job_type, **options):
        """Upload CSV file and create import job"""
        url = f"{self.base_url}/imports/jobs"
        
        files = {'file': open(file_path, 'rb')}
        data = {'job_type': job_type}
        data.update(options)
        
        try:
            response = self.session.post(url, files=files, data=data)
            response.raise_for_status()
            job = response.json()
            print(f"Created import job: {job['id']}")
            return job
        except requests.exceptions.RequestException as e:
            print(f"Upload failed: {e}")
            raise
        finally:
            files['file'].close()
    
    def get_job_status(self, job_id):
        """Get detailed job status"""
        url = f"{self.base_url}/imports/jobs/{job_id}"
        response = self.session.get(url)
        response.raise_for_status()
        return response.json()
    
    def process_job(self, job_id):
        """Start processing the import job"""
        url = f"{self.base_url}/imports/jobs/{job_id}/process"
        response = self.session.post(url)
        response.raise_for_status()
        print(f"Started processing job: {job_id}")
        return response.json()
    
    def validate_job(self, job_id):
        """Validate job without importing"""
        url = f"{self.base_url}/imports/jobs/{job_id}/validate"
        response = self.session.post(url)
        response.raise_for_status()
        print(f"Validation completed for job: {job_id}")
        return response.json()
    
    def monitor_progress(self, job_id, on_progress=None, on_complete=None, on_error=None):
        """Monitor job progress via WebSocket"""
        ws_url = f"ws://localhost:8080/v1/imports/progress/{job_id}"
        
        def on_message(ws, message):
            try:
                update = json.loads(message)
                
                if update['type'] == 'progress' and on_progress:
                    on_progress(update)
                elif update['type'] == 'completed' and on_complete:
                    on_complete(update)
                    ws.close()
                elif update['type'] == 'error' and on_error:
                    on_error(update)
                    ws.close()
                    
            except json.JSONDecodeError as e:
                print(f"Failed to parse progress update: {e}")
        
        def on_error_ws(ws, error):
            print(f"WebSocket error: {error}")
            if on_error:
                on_error(error)
        
        def on_open(ws):
            print(f"Connected to progress stream for job: {job_id}")
        
        ws = websocket.WebSocketApp(
            ws_url,
            header=[f"Authorization: Bearer {self.api_token}"],
            on_message=on_message,
            on_error=on_error_ws,
            on_open=on_open
        )
        
        return ws
    
    def import_with_progress(self, file_path, job_type, **options):
        """Import file with real-time progress monitoring"""
        import_complete = threading.Event()
        import_result = {'success': False, 'data': None, 'error': None}
        
        def on_progress(update):
            print(f"Progress: {update['progress']}% - {update['message']}")
        
        def on_complete(update):
            print("Import completed successfully!")
            import_result['success'] = True
            import_result['data'] = update
            import_complete.set()
        
        def on_error(error):
            print(f"Import failed: {error}")
            import_result['error'] = error
            import_complete.set()
        
        try:
            # Upload file
            job = self.upload_file(file_path, job_type, **options)
            
            # Setup progress monitoring
            ws = self.monitor_progress(job['id'], on_progress, on_complete, on_error)
            
            # Start WebSocket in separate thread
            def run_ws():
                ws.run_forever()
            
            ws_thread = threading.Thread(target=run_ws)
            ws_thread.daemon = True
            ws_thread.start()
            
            # Give WebSocket time to connect
            time.sleep(1)
            
            # Start processing
            self.process_job(job['id'])
            
            # Wait for completion
            import_complete.wait(timeout=300)  # 5 minute timeout
            
            if import_result['success']:
                return import_result['data']
            else:
                raise Exception(import_result['error'])
                
        except Exception as e:
            print(f"Import process failed: {e}")
            raise
    
    def list_jobs(self, **params):
        """List import jobs with optional filters"""
        url = f"{self.base_url}/imports/jobs"
        response = self.session.get(url, params=params)
        response.raise_for_status()
        return response.json()
    
    def download_template(self, import_type):
        """Download CSV template for import type"""
        url = f"{self.base_url}/imports/templates/{import_type}"
        response = self.session.get(url)
        response.raise_for_status()
        
        filename = f"{import_type}_import_template.csv"
        with open(filename, 'wb') as f:
            f.write(response.content)
        
        print(f"Template downloaded: {filename}")
        return filename

# Usage Example
def main():
    import os
    
    # Initialize client
    api_token = os.getenv('MAAGI_API_TOKEN')
    if not api_token:
        print("Please set MAAGI_API_TOKEN environment variable")
        return
    
    importer = MaagiBulkImporter(api_token)
    
    try:
        # Download templates
        importer.download_template('owners')
        
        # Import owners with progress monitoring
        result = importer.import_with_progress(
            './owners_data.csv',
            'owners',
            skip_duplicates=True,
            batch_size=50,
            continue_on_error=True
        )
        
        print("Import Summary:", result['data']['summary'])
        
        # List recent jobs
        jobs = importer.list_jobs(limit=10, status='completed')
        print(f"Found {jobs['total']} completed jobs")
        
    except Exception as e:
        print(f"Import process failed: {e}")

if __name__ == "__main__":
    main()
```

## WebSocket Progress Monitoring

### Real-time Progress Updates

The WebSocket endpoint provides real-time updates during import processing:

```javascript
// Connect to progress stream
const ws = new WebSocket(`ws://api.maagi.sn/v1/imports/progress/${jobId}`, {
    headers: {
        'Authorization': `Bearer ${apiToken}`
    }
});

ws.onmessage = (event) => {
    const update = JSON.parse(event.data);
    
    switch (update.type) {
        case 'progress':
            console.log(`${update.progress}%: ${update.message}`);
            // Update progress bar in UI
            updateProgressBar(update.progress);
            break;
            
        case 'completed':
            console.log('Import completed!');
            displaySummary(update.data.summary);
            break;
            
        case 'error':
            console.error('Import failed:', update.message);
            displayError(update.message);
            break;
    }
};
```

### Progress Update Types

```json
{
  "type": "progress",
  "job_id": "uuid",
  "status": "processing",
  "progress": 45.5,
  "message": "Processing batch 5 of 10",
  "timestamp": "2024-01-15T10:30:00Z",
  "data": {
    "processed_count": 455,
    "success_count": 430,
    "error_count": 25,
    "current_batch": 5,
    "total_batches": 10
  }
}
```

## Error Handling

### Common Error Scenarios

1. **File Format Errors**
```json
{
  "error": "Invalid CSV format",
  "code": "INVALID_FILE_FORMAT",
  "details": {
    "line": 15,
    "message": "Missing required column 'email'"
  }
}
```

2. **Validation Errors**
```json
{
  "error": "Validation failed",
  "code": "VALIDATION_ERROR",
  "details": {
    "errors": [
      {
        "row": 12,
        "field": "email",
        "message": "Invalid email format",
        "code": "INVALID_EMAIL"
      }
    ]
  }
}
```

3. **Processing Errors**
```json
{
  "error": "Processing failed",
  "code": "PROCESSING_ERROR",
  "details": {
    "processed": 150,
    "failed": 5,
    "message": "Database constraint violation"
  }
}
```

### Error Handling Best Practices

```javascript
async function handleImportErrors(job) {
    try {
        const result = await processImport(job);
        return result;
    } catch (error) {
        switch (error.response?.data?.code) {
            case 'INVALID_FILE_FORMAT':
                console.log('Please check CSV format and required columns');
                break;
            case 'VALIDATION_ERROR':
                console.log('Data validation failed. Check error details:');
                error.response.data.details.errors.forEach(err => {
                    console.log(`Row ${err.row}, Field ${err.field}: ${err.message}`);
                });
                break;
            case 'DUPLICATE_ERROR':
                console.log('Duplicate records found. Use skip_duplicates=true or update_existing=true');
                break;
            case 'PROCESSING_ERROR':
                console.log('Server error during processing. Please try again later.');
                break;
            default:
                console.log('Unknown error:', error.message);
        }
        throw error;
    }
}
```

## Best Practices

### 1. File Size Management
```javascript
// Check file size before upload
const MAX_FILE_SIZE = 50 * 1024 * 1024; // 50MB

function validateFileSize(filePath) {
    const stats = fs.statSync(filePath);
    if (stats.size > MAX_FILE_SIZE) {
        throw new Error(`File too large: ${(stats.size / 1024 / 1024).toFixed(2)}MB. Maximum size is 50MB.`);
    }
}
```

### 2. Batch Processing
```javascript
// Process large datasets in smaller chunks
async function importLargeDataset(filePath, jobType) {
    const CHUNK_SIZE = 1000;
    
    // Split large CSV into smaller files
    const chunks = await splitCSV(filePath, CHUNK_SIZE);
    
    for (const chunk of chunks) {
        const job = await importer.uploadFile(chunk, jobType, {
            batch_size: 100,
            continue_on_error: true
        });
        
        await importer.processJob(job.id);
        
        // Wait for completion before processing next chunk
        await waitForCompletion(job.id);
    }
}
```

### 3. Retry Logic
```javascript
async function retryableImport(filePath, jobType, maxRetries = 3) {
    for (let attempt = 1; attempt <= maxRetries; attempt++) {
        try {
            return await importer.importWithProgress(filePath, jobType);
        } catch (error) {
            console.log(`Import attempt ${attempt} failed:`, error.message);
            
            if (attempt === maxRetries) {
                throw error;
            }
            
            // Exponential backoff
            const delay = Math.pow(2, attempt) * 1000;
            await new Promise(resolve => setTimeout(resolve, delay));
        }
    }
}
```

### 4. Progress Persistence
```javascript
// Store progress in database for recovery
class PersistentImportManager {
    async startImport(filePath, jobType, options) {
        const importRecord = await this.createImportRecord({
            filename: path.basename(filePath),
            job_type: jobType,
            status: 'starting',
            options: options
        });
        
        try {
            const job = await importer.uploadFile(filePath, jobType, options);
            
            await this.updateImportRecord(importRecord.id, {
                job_id: job.id,
                status: 'uploaded'
            });
            
            return this.monitorAndPersistProgress(job.id, importRecord.id);
        } catch (error) {
            await this.updateImportRecord(importRecord.id, {
                status: 'failed',
                error: error.message
            });
            throw error;
        }
    }
    
    async monitorAndPersistProgress(jobId, recordId) {
        return new Promise((resolve, reject) => {
            const ws = importer.monitorProgress(
                jobId,
                async (update) => {
                    await this.updateImportRecord(recordId, {
                        progress: update.progress,
                        processed_count: update.data?.processed_count
                    });
                },
                async (update) => {
                    await this.updateImportRecord(recordId, {
                        status: 'completed',
                        progress: 100,
                        summary: update.data?.summary
                    });
                    resolve(update);
                },
                async (error) => {
                    await this.updateImportRecord(recordId, {
                        status: 'failed',
                        error: error.message
                    });
                    reject(error);
                }
            );
        });
    }
}
```

## SDK Examples

### React Component Example

```jsx
import React, { useState, useCallback } from 'react';
import { MaagiBulkImporter } from './maagi-client';

const BulkImportComponent = ({ apiToken }) => {
    const [jobs, setJobs] = useState([]);
    const [uploading, setUploading] = useState(false);
    const [progress, setProgress] = useState({});
    
    const importer = new MaagiBulkImporter(apiToken);
    
    const handleFileUpload = useCallback(async (event, jobType) => {
        const file = event.target.files[0];
        if (!file) return;
        
        setUploading(true);
        
        try {
            const job = await importer.uploadFile(file, jobType, {
                skip_duplicates: true,
                batch_size: 50
            });
            
            setJobs(prev => [...prev, job]);
            
            // Monitor progress
            importer.monitorProgress(
                job.id,
                (update) => {
                    setProgress(prev => ({
                        ...prev,
                        [job.id]: update.progress
                    }));
                },
                (update) => {
                    console.log('Import completed:', update);
                    setProgress(prev => {
                        const newProgress = { ...prev };
                        delete newProgress[job.id];
                        return newProgress;
                    });
                },
                (error) => {
                    console.error('Import failed:', error);
                }
            );
            
            // Start processing
            await importer.processJob(job.id);
            
        } catch (error) {
            console.error('Upload failed:', error);
        } finally {
            setUploading(false);
        }
    }, [importer]);
    
    return (
        <div className="bulk-import">
            <h2>Bulk Import</h2>
            
            <div className="upload-section">
                <div className="upload-type">
                    <label>Import Owners:</label>
                    <input
                        type="file"
                        accept=".csv"
                        onChange={(e) => handleFileUpload(e, 'owners')}
                        disabled={uploading}
                    />
                </div>
                
                <div className="upload-type">
                    <label>Import Properties:</label>
                    <input
                        type="file"
                        accept=".csv"
                        onChange={(e) => handleFileUpload(e, 'properties')}
                        disabled={uploading}
                    />
                </div>
                
                <div className="upload-type">
                    <label>Import Renters:</label>
                    <input
                        type="file"
                        accept=".csv"
                        onChange={(e) => handleFileUpload(e, 'renters')}
                        disabled={uploading}
                    />
                </div>
            </div>
            
            <div className="jobs-list">
                <h3>Import Jobs</h3>
                {jobs.map(job => (
                    <div key={job.id} className="job-item">
                        <div className="job-info">
                            <strong>{job.job_type}</strong> - {job.file_name}
                            <span className={`status ${job.status}`}>{job.status}</span>
                        </div>
                        
                        {progress[job.id] && (
                            <div className="progress-bar">
                                <div 
                                    className="progress-fill" 
                                    style={{ width: `${progress[job.id]}%` }}
                                />
                                <span className="progress-text">
                                    {progress[job.id].toFixed(1)}%
                                </span>
                            </div>
                        )}
                    </div>
                ))}
            </div>
        </div>
    );
};

export default BulkImportComponent;
```

This integration guide provides comprehensive examples for implementing bulk import functionality in your applications. For additional support, contact the MAAGI development team or refer to the API documentation.
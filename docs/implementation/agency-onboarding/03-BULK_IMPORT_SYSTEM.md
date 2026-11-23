# Bulk Import System Implementation Plan

## Overview
Implement comprehensive CSV-based bulk import system allowing agencies to migrate data from other property management systems. Supports owners, properties, leases, and tenants with validation, preview, and progress tracking.

## Related Proposal
Reference: `docs/proposals/agency-onboarding/13-AGENCY_ONBOARDING_FINAL_V2.md`
- Feature 2: Bulk Import Flow (Migration Support)
- CSV Template Structures

---

## Feature Requirements

### 1. Supported Entity Types

**Owners** (Property Owners/Clients):
- Required: First Name, Last Name, Email
- Optional: Phone, Address, City, State, ZIP, Notes

**Properties**:
- Required: Address, Owner Email, Bedrooms, Bathrooms, Type, Rent
- Optional: Available Date, Notes, Square Footage, Year Built

**Leases**:
- Required: Property Address, Tenant Email, Start Date, End Date, Rent
- Optional: Deposit, Status, Notes

**Tenants**:
- Required: First Name, Last Name, Email
- Optional: Phone, Emergency Contact, Notes

### 2. Import Flow States

```
1. Template Download → User downloads CSV templates
2. File Upload → Drag-and-drop or file picker
3. Validation → Server validates CSV structure and data
4. Preview → Show parsed data with validation results
5. Execute → Batch import with progress tracking
6. Complete → Display summary and errors
```

### 3. Validation Rules

**Data Quality Checks**:
- Email format validation
- Phone number format validation
- Date format validation (YYYY-MM-DD)
- Numeric field validation (rent, deposit, etc.)
- Required field presence
- Data type correctness

**Relationship Validation**:
- Owner email references (property → owner)
- Property address references (lease → property)
- Tenant email references (lease → tenant)
- No circular dependencies

**Business Rules**:
- No duplicate emails within same entity type
- Lease dates: end_date must be after start_date
- Rent amounts must be positive
- Valid property types: apartment, house, condo, townhouse, commercial
- Valid lease statuses: active, pending, expired

### 4. Error Handling Levels

**Error** (Blocking): Cannot import, must be fixed
- Missing required fields
- Invalid email format
- Invalid date format
- Duplicate primary identifiers

**Warning** (Non-blocking): Can import with warnings
- Missing optional fields
- Future dates (available_date)
- Unusual values (rent = 0)

**Info**: Informational messages
- Record count
- Estimated import time
- Successful validations

---

## Implementation Details

### Frontend Components

#### 1. Bulk Import Modal
**File**: `frontend/maagi-ui/src/components/import/BulkImportModal.vue`

```vue
<template>
  <Modal :open="isOpen" @close="handleClose" size="xl">
    <template #header>
      <h2 class="text-xl font-semibold">Import Your Data</h2>
      <p class="text-sm text-gray-600">Migrating from another system? Import all your data at once</p>
    </template>

    <template #body>
      <!-- Step 1: Template Download -->
      <div v-if="currentStep === 'templates'" class="space-y-6">
        <div class="bg-blue-50 p-4 rounded-md">
          <h3 class="font-medium text-blue-900">Step 1: Download Templates</h3>
          <p class="text-sm text-blue-700 mt-1">
            Start by downloading our CSV templates. Fill them with your data using Excel, Google Sheets, or any spreadsheet software.
          </p>
        </div>

        <div class="grid grid-cols-2 gap-4">
          <button
            v-for="template in templates"
            :key="template.type"
            @click="downloadTemplate(template.type)"
            class="flex items-center justify-between p-4 border-2 border-gray-200 rounded-lg hover:border-primary-500 hover:bg-gray-50 transition-colors"
          >
            <div class="text-left">
              <div class="flex items-center">
                <span class="text-2xl mr-3">{{ template.icon }}</span>
                <div>
                  <p class="font-medium text-gray-900">{{ template.name }}</p>
                  <p class="text-sm text-gray-500">{{ template.description }}</p>
                </div>
              </div>
            </div>
            <span class="text-primary-600">↓</span>
          </button>
        </div>

        <div class="border-t pt-4">
          <button @click="currentStep = 'upload'" class="btn-primary w-full">
            Next: Upload Files →
          </button>
        </div>
      </div>

      <!-- Step 2: File Upload -->
      <div v-else-if="currentStep === 'upload'" class="space-y-6">
        <div class="bg-blue-50 p-4 rounded-md">
          <h3 class="font-medium text-blue-900">Step 2: Upload Your Files</h3>
          <p class="text-sm text-blue-700 mt-1">
            Upload the completed CSV files. You can upload multiple files at once.
          </p>
        </div>

        <!-- File Drop Zone -->
        <div
          @dragover.prevent="isDragging = true"
          @dragleave.prevent="isDragging = false"
          @drop.prevent="handleFileDrop"
          :class="[
            'border-2 border-dashed rounded-lg p-12 text-center transition-colors',
            isDragging ? 'border-primary-500 bg-primary-50' : 'border-gray-300'
          ]"
        >
          <div class="text-6xl mb-4">📊</div>
          <p class="text-lg font-medium text-gray-900">Drop your CSV files here</p>
          <p class="text-sm text-gray-500 mt-1">or click to browse</p>
          <input
            ref="fileInput"
            type="file"
            accept=".csv"
            multiple
            @change="handleFileSelect"
            class="hidden"
          />
          <button
            @click="$refs.fileInput.click()"
            class="mt-4 btn-secondary"
          >
            Browse Files
          </button>
        </div>

        <!-- Uploaded Files List -->
        <div v-if="uploadedFiles.length > 0" class="space-y-2">
          <h4 class="font-medium text-gray-900">Uploaded Files:</h4>
          <div
            v-for="(file, index) in uploadedFiles"
            :key="index"
            class="flex items-center justify-between p-3 bg-gray-50 rounded-md"
          >
            <div class="flex items-center">
              <span class="text-2xl mr-3">{{ getFileIcon(file.type) }}</span>
              <div>
                <p class="font-medium text-gray-900">{{ file.name }}</p>
                <p class="text-sm text-gray-500">{{ file.rowCount }} rows</p>
              </div>
            </div>
            <button
              @click="removeFile(index)"
              class="text-red-600 hover:text-red-800"
            >
              ✕
            </button>
          </div>
        </div>

        <div class="flex space-x-3">
          <button @click="currentStep = 'templates'" class="btn-secondary flex-1">
            ← Back
          </button>
          <button
            @click="validateFiles"
            :disabled="uploadedFiles.length === 0 || isValidating"
            class="btn-primary flex-1"
          >
            {{ isValidating ? 'Validating...' : 'Validate & Preview →' }}
          </button>
        </div>
      </div>

      <!-- Step 3: Preview & Validation -->
      <div v-else-if="currentStep === 'preview'" class="space-y-6">
        <div class="bg-green-50 p-4 rounded-md">
          <h3 class="font-medium text-green-900">Step 3: Review & Confirm</h3>
          <p class="text-sm text-green-700 mt-1">
            We found {{ validationResult.totalRecords }} records. Review validation results below.
          </p>
        </div>

        <!-- Validation Summary -->
        <div class="grid grid-cols-2 gap-4">
          <div
            v-for="entity in validationResult.entities"
            :key="entity.type"
            class="border rounded-lg p-4"
          >
            <div class="flex items-center justify-between mb-3">
              <h4 class="font-medium text-gray-900">{{ entity.name }}</h4>
              <span class="text-2xl">{{ getEntityIcon(entity.type) }}</span>
            </div>

            <div class="space-y-2 text-sm">
              <div class="flex justify-between">
                <span class="text-gray-600">Total records:</span>
                <span class="font-medium">{{ entity.total }}</span>
              </div>
              <div class="flex justify-between items-center">
                <span class="text-gray-600">Valid:</span>
                <span class="text-green-600 font-medium">
                  ✓ {{ entity.valid }}
                </span>
              </div>
              <div v-if="entity.warnings > 0" class="flex justify-between items-center">
                <span class="text-gray-600">Warnings:</span>
                <span class="text-yellow-600 font-medium">
                  ⚠️ {{ entity.warnings }}
                </span>
              </div>
              <div v-if="entity.errors > 0" class="flex justify-between items-center">
                <span class="text-gray-600">Errors:</span>
                <span class="text-red-600 font-medium">
                  ❌ {{ entity.errors }}
                </span>
              </div>
            </div>

            <button
              v-if="entity.issues.length > 0"
              @click="showIssues(entity.type)"
              class="mt-3 text-sm text-primary-600 hover:text-primary-800"
            >
              View Details →
            </button>
          </div>
        </div>

        <!-- Issues Details (Expandable) -->
        <div v-if="selectedEntityIssues" class="border rounded-lg p-4 bg-gray-50">
          <div class="flex justify-between items-center mb-3">
            <h4 class="font-medium">{{ selectedEntityIssues.name }} Issues</h4>
            <button @click="selectedEntityIssues = null" class="text-gray-500">✕</button>
          </div>

          <div class="max-h-64 overflow-y-auto space-y-2">
            <div
              v-for="(issue, index) in selectedEntityIssues.issues"
              :key="index"
              class="p-2 bg-white rounded border-l-4"
              :class="{
                'border-red-500': issue.level === 'error',
                'border-yellow-500': issue.level === 'warning'
              }"
            >
              <div class="flex items-start">
                <span class="mr-2">
                  {{ issue.level === 'error' ? '❌' : '⚠️' }}
                </span>
                <div class="flex-1">
                  <p class="text-sm font-medium text-gray-900">
                    Row {{ issue.row }}: {{ issue.field }}
                  </p>
                  <p class="text-sm text-gray-600">{{ issue.message }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="flex space-x-3">
          <button @click="currentStep = 'upload'" class="btn-secondary flex-1">
            ← Back to Upload
          </button>
          <button
            @click="executeImport"
            :disabled="!validationResult.canImport || isImporting"
            class="btn-primary flex-1"
          >
            {{ isImporting ? 'Importing...' : 'Import All Data →' }}
          </button>
        </div>
      </div>

      <!-- Step 4: Import Progress -->
      <div v-else-if="currentStep === 'importing'" class="text-center py-8">
        <div class="text-6xl mb-4">⏳</div>
        <h3 class="text-xl font-semibold text-gray-900 mb-2">Importing Your Data...</h3>
        <p class="text-gray-600 mb-6">Please don't close this window</p>

        <!-- Progress Bar -->
        <div class="max-w-md mx-auto mb-6">
          <div class="w-full bg-gray-200 rounded-full h-4">
            <div
              class="bg-primary-600 h-4 rounded-full transition-all duration-500"
              :style="{ width: `${importProgress.percentage}%` }"
            ></div>
          </div>
          <p class="text-sm text-gray-600 mt-2">{{ importProgress.percentage }}%</p>
        </div>

        <!-- Progress Steps -->
        <div class="max-w-md mx-auto space-y-2 text-left">
          <div
            v-for="step in importProgress.steps"
            :key="step.entity"
            class="flex items-center justify-between p-2 rounded"
            :class="{
              'bg-green-50': step.status === 'completed',
              'bg-blue-50': step.status === 'in_progress'
            }"
          >
            <span class="text-sm">
              {{ step.status === 'completed' ? '✅' : '⏳' }}
              {{ step.label }}
            </span>
            <span class="text-sm font-medium">
              {{ step.current }}/{{ step.total }}
            </span>
          </div>
        </div>
      </div>

      <!-- Step 5: Complete -->
      <div v-else-if="currentStep === 'complete'" class="text-center py-8">
        <div class="text-6xl mb-4">✅</div>
        <h3 class="text-xl font-semibold text-gray-900 mb-2">Import Complete!</h3>
        <p class="text-gray-600 mb-6">Your data is now in MAAGI</p>

        <div class="max-w-md mx-auto mb-6 bg-gray-50 rounded-lg p-4">
          <h4 class="font-medium text-gray-900 mb-3">Successfully imported:</h4>
          <div class="space-y-2 text-sm">
            <div class="flex justify-between">
              <span class="text-gray-600">👤 Owners:</span>
              <span class="font-medium">{{ importResult.owners }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-600">🏠 Properties:</span>
              <span class="font-medium">{{ importResult.properties }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-600">📝 Leases:</span>
              <span class="font-medium">{{ importResult.leases }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-gray-600">👥 Tenants:</span>
              <span class="font-medium">{{ importResult.tenants }}</span>
            </div>
          </div>
        </div>

        <div class="space-y-3">
          <button @click="handleViewProperties" class="btn-primary w-full max-w-md mx-auto">
            View My Properties →
          </button>
          <button @click="handleGoToDashboard" class="btn-secondary w-full max-w-md mx-auto">
            Go to Dashboard
          </button>
        </div>

        <button
          v-if="importResult.errorCount > 0"
          @click="downloadErrorReport"
          class="mt-4 text-sm text-primary-600 hover:text-primary-800"
        >
          Download Error Report ({{ importResult.errorCount }} issues)
        </button>
      </div>
    </template>
  </Modal>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { importService } from '@/services/import.service'

const props = defineProps<{
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  success: []
}>()

const router = useRouter()
const currentStep = ref<'templates' | 'upload' | 'preview' | 'importing' | 'complete'>('templates')

const templates = [
  { type: 'owners', name: 'Owners Template', description: 'Property owners and clients', icon: '👤' },
  { type: 'properties', name: 'Properties Template', description: 'Buildings and units', icon: '🏠' },
  { type: 'leases', name: 'Leases Template', description: 'Rental agreements', icon: '📝' },
  { type: 'tenants', name: 'Tenants Template', description: 'Current tenants', icon: '👥' }
]

const uploadedFiles = ref<any[]>([])
const isDragging = ref(false)
const isValidating = ref(false)
const isImporting = ref(false)
const validationResult = ref<any>(null)
const selectedEntityIssues = ref<any>(null)
const importProgress = ref<any>({ percentage: 0, steps: [] })
const importResult = ref<any>({ owners: 0, properties: 0, leases: 0, tenants: 0, errorCount: 0 })

async function downloadTemplate(type: string) {
  try {
    const blob = await importService.downloadTemplate(type)
    const url = window.URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${type}_template.csv`
    document.body.appendChild(a)
    a.click()
    window.URL.revokeObjectURL(url)
    document.body.removeChild(a)
  } catch (error) {
    console.error('Failed to download template:', error)
  }
}

function handleFileDrop(event: DragEvent) {
  isDragging.value = false
  const files = Array.from(event.dataTransfer?.files || [])
  processFiles(files)
}

function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const files = Array.from(target.files || [])
  processFiles(files)
}

function processFiles(files: File[]) {
  files.forEach(file => {
    if (file.name.endsWith('.csv')) {
      const reader = new FileReader()
      reader.onload = (e) => {
        const content = e.target?.result as string
        const lines = content.split('\n').filter(l => l.trim())
        const type = detectFileType(file.name)

        uploadedFiles.value.push({
          name: file.name,
          type,
          rowCount: lines.length - 1, // Exclude header
          content: file
        })
      }
      reader.readAsText(file)
    }
  })
}

function detectFileType(filename: string): string {
  const lower = filename.toLowerCase()
  if (lower.includes('owner')) return 'owners'
  if (lower.includes('propert')) return 'properties'
  if (lower.includes('lease')) return 'leases'
  if (lower.includes('tenant')) return 'tenants'
  return 'unknown'
}

function removeFile(index: number) {
  uploadedFiles.value.splice(index, 1)
}

async function validateFiles() {
  isValidating.value = true

  try {
    const formData = new FormData()
    uploadedFiles.value.forEach(file => {
      formData.append('files', file.content)
    })

    validationResult.value = await importService.validateImport(formData)
    currentStep.value = 'preview'
  } catch (error) {
    console.error('Validation failed:', error)
  } finally {
    isValidating.value = false
  }
}

async function executeImport() {
  isImporting.value = true
  currentStep.value = 'importing'

  try {
    const importId = await importService.executeImport(validationResult.value.validationId)

    // Poll for progress
    const interval = setInterval(async () => {
      const status = await importService.getImportStatus(importId)

      importProgress.value = status.progress
      importResult.value = status.imported

      if (status.status === 'completed') {
        clearInterval(interval)
        currentStep.value = 'complete'
        isImporting.value = false

        // Update onboarding milestone
        await onboardingService.updateMilestone('dataImported', true)
        emit('success')
      } else if (status.status === 'failed') {
        clearInterval(interval)
        // Handle error
      }
    }, 1000)
  } catch (error) {
    console.error('Import failed:', error)
  }
}

function showIssues(entityType: string) {
  const entity = validationResult.value.entities.find((e: any) => e.type === entityType)
  selectedEntityIssues.value = entity
}

function handleViewProperties() {
  emit('close')
  router.push('/properties')
}

function handleGoToDashboard() {
  emit('close')
  router.push('/dashboard')
}

function downloadErrorReport() {
  // Implementation for downloading error report
}

function getFileIcon(type: string): string {
  const icons: Record<string, string> = {
    owners: '👤',
    properties: '🏠',
    leases: '📝',
    tenants: '👥'
  }
  return icons[type] || '📄'
}

function getEntityIcon(type: string): string {
  return getFileIcon(type)
}

function handleClose() {
  if (currentStep.value !== 'importing') {
    emit('close')
  }
}
</script>
```

### Backend Implementation

#### 1. Import Domain Models
**File**: `internal/modules/import/domain/import_job.go`

```go
package domain

import (
    "time"
    "github.com/google/uuid"
)

type ImportStatus string

const (
    ImportStatusPending    ImportStatus = "pending"
    ImportStatusValidating ImportStatus = "validating"
    ImportStatusProcessing ImportStatus = "processing"
    ImportStatusCompleted  ImportStatus = "completed"
    ImportStatusFailed     ImportStatus = "failed"
)

type ImportJob struct {
    ID             uuid.UUID     `json:"id"`
    TenantID       uuid.UUID     `json:"tenant_id"`
    UserID         uuid.UUID     `json:"user_id"`
    Status         ImportStatus  `json:"status"`
    ValidationID   *uuid.UUID    `json:"validation_id,omitempty"`

    // Progress tracking
    Progress       int           `json:"progress"` // 0-100
    CurrentEntity  string        `json:"current_entity"`
    ProcessedCount int           `json:"processed_count"`
    TotalCount     int           `json:"total_count"`

    // Results
    ImportedCounts map[string]int `json:"imported_counts"` // entity_type → count
    ErrorCount     int             `json:"error_count"`
    Errors         []ImportError   `json:"errors,omitempty"`

    // Metadata
    EstimatedTime  int             `json:"estimated_time_seconds"`
    StartedAt      *time.Time      `json:"started_at,omitempty"`
    CompletedAt    *time.Time      `json:"completed_at,omitempty"`
    CreatedAt      time.Time       `json:"created_at"`
    UpdatedAt      time.Time       `json:"updated_at"`
}

type ImportError struct {
    Entity  string `json:"entity"`
    Row     int    `json:"row"`
    Field   string `json:"field"`
    Message string `json:"message"`
}

type ValidationResult struct {
    ID            uuid.UUID          `json:"id"`
    TenantID      uuid.UUID          `json:"tenant_id"`
    TotalRecords  int                `json:"total_records"`
    CanImport     bool               `json:"can_import"`
    Entities      []EntityValidation `json:"entities"`
    CreatedAt     time.Time          `json:"created_at"`
}

type EntityValidation struct {
    Type     string        `json:"type"`
    Name     string        `json:"name"`
    Total    int           `json:"total"`
    Valid    int           `json:"valid"`
    Warnings int           `json:"warnings"`
    Errors   int           `json:"errors"`
    Issues   []ImportError `json:"issues"`
}
```

#### 2. CSV Parser Service
**File**: `internal/modules/import/application/services/csv_parser.go`

```go
package services

import (
    "encoding/csv"
    "io"
    "strings"
)

type CSVParser struct {}

func NewCSVParser() *CSVParser {
    return &CSVParser{}
}

type ParsedCSV struct {
    Headers []string
    Rows    []map[string]string
}

func (p *CSVParser) Parse(reader io.Reader) (*ParsedCSV, error) {
    csvReader := csv.NewReader(reader)
    csvReader.TrimLeadingSpace = true

    // Read headers
    headers, err := csvReader.Read()
    if err != nil {
        return nil, err
    }

    // Normalize headers (lowercase, trim)
    normalizedHeaders := make([]string, len(headers))
    for i, h := range headers {
        normalizedHeaders[i] = strings.TrimSpace(strings.ToLower(h))
    }

    // Read data rows
    var rows []map[string]string
    rowNum := 1

    for {
        record, err := csvReader.Read()
        if err == io.EOF {
            break
        }
        if err != nil {
            return nil, err
        }

        rowNum++
        row := make(map[string]string)

        for i, value := range record {
            if i < len(normalizedHeaders) {
                row[normalizedHeaders[i]] = strings.TrimSpace(value)
            }
        }

        rows = append(rows, row)
    }

    return &ParsedCSV{
        Headers: normalizedHeaders,
        Rows:    rows,
    }, nil
}
```

#### 3. Import Validation Service
**File**: `internal/modules/import/application/services/import_validation_service.go`

```go
package services

import (
    "context"
    "fmt"
    "regexp"
    "time"
)

type ImportValidationService struct {
    csvParser *CSVParser
}

func NewImportValidationService(csvParser *CSVParser) *ImportValidationService {
    return &ImportValidationService{csvParser: csvParser}
}

func (s *ImportValidationService) ValidateImport(
    ctx context.Context,
    files map[string]io.Reader,
) (*domain.ValidationResult, error) {
    result := &domain.ValidationResult{
        ID:        uuid.New(),
        Entities:  make([]domain.EntityValidation, 0),
        CreatedAt: time.Now(),
    }

    var totalRecords int
    canImport := true

    // Validate each file
    for fileType, reader := range files {
        parsed, err := s.csvParser.Parse(reader)
        if err != nil {
            return nil, fmt.Errorf("failed to parse %s: %w", fileType, err)
        }

        validation := s.validateEntity(fileType, parsed)
        result.Entities = append(result.Entities, validation)
        totalRecords += validation.Total

        if validation.Errors > 0 {
            canImport = false
        }
    }

    result.TotalRecords = totalRecords
    result.CanImport = canImport

    return result, nil
}

func (s *ImportValidationService) validateEntity(
    entityType string,
    data *ParsedCSV,
) domain.EntityValidation {
    validation := domain.EntityValidation{
        Type:   entityType,
        Name:   getEntityDisplayName(entityType),
        Total:  len(data.Rows),
        Issues: make([]domain.ImportError, 0),
    }

    for rowNum, row := range data.Rows {
        switch entityType {
        case "owners":
            s.validateOwnerRow(row, rowNum+2, &validation)
        case "properties":
            s.validatePropertyRow(row, rowNum+2, &validation)
        case "leases":
            s.validateLeaseRow(row, rowNum+2, &validation)
        case "tenants":
            s.validateTenantRow(row, rowNum+2, &validation)
        }
    }

    validation.Valid = validation.Total - validation.Errors
    return validation
}

func (s *ImportValidationService) validateOwnerRow(
    row map[string]string,
    rowNum int,
    validation *domain.EntityValidation,
) {
    // Required fields
    if row["first_name"] == "" {
        validation.Errors++
        validation.Issues = append(validation.Issues, domain.ImportError{
            Entity:  "owners",
            Row:     rowNum,
            Field:   "first_name",
            Message: "First name is required",
        })
    }

    if row["last_name"] == "" {
        validation.Errors++
        validation.Issues = append(validation.Issues, domain.ImportError{
            Entity:  "owners",
            Row:     rowNum,
            Field:   "last_name",
            Message: "Last name is required",
        })
    }

    // Email validation
    if !isValidEmail(row["email"]) {
        validation.Errors++
        validation.Issues = append(validation.Issues, domain.ImportError{
            Entity:  "owners",
            Row:     rowNum,
            Field:   "email",
            Message: "Invalid email format",
        })
    }

    // Warnings for optional fields
    if row["phone"] == "" {
        validation.Warnings++
        validation.Issues = append(validation.Issues, domain.ImportError{
            Entity:  "owners",
            Row:     rowNum,
            Field:   "phone",
            Message: "Phone number missing (optional)",
        })
    }
}

func isValidEmail(email string) bool {
    regex := regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
    return regex.MatchString(email)
}

func getEntityDisplayName(entityType string) string {
    names := map[string]string{
        "owners":     "Owners",
        "properties": "Properties",
        "leases":     "Leases",
        "tenants":    "Tenants",
    }
    return names[entityType]
}
```

#### 4. Import Execution Service
**File**: `internal/modules/import/application/services/import_execution_service.go`

```go
package services

import (
    "context"
    "fmt"
)

type ImportExecutionService struct {
    jobRepo      domain.ImportJobRepository
    ownerRepo    domain.OwnerRepository
    propertyRepo domain.PropertyRepository
    leaseRepo    domain.LeaseRepository
}

func (s *ImportExecutionService) ExecuteImport(
    ctx context.Context,
    validationID uuid.UUID,
    userID, tenantID uuid.UUID,
) (*domain.ImportJob, error) {
    // Create import job
    job := &domain.ImportJob{
        ID:            uuid.New(),
        TenantID:      tenantID,
        UserID:        userID,
        Status:        domain.ImportStatusProcessing,
        ValidationID:  &validationID,
        Progress:      0,
        ImportedCounts: make(map[string]int),
        CreatedAt:     time.Now(),
        UpdatedAt:     time.Now(),
    }

    if err := s.jobRepo.Create(ctx, job); err != nil {
        return nil, err
    }

    // Execute import asynchronously
    go s.executeImportAsync(context.Background(), job)

    return job, nil
}

func (s *ImportExecutionService) executeImportAsync(ctx context.Context, job *domain.ImportJob) {
    startTime := time.Now()
    job.StartedAt = &startTime
    job.Status = domain.ImportStatusProcessing

    // Import owners first (dependencies)
    if err := s.importOwners(ctx, job); err != nil {
        s.handleImportError(ctx, job, err)
        return
    }

    // Import properties
    if err := s.importProperties(ctx, job); err != nil {
        s.handleImportError(ctx, job, err)
        return
    }

    // Import tenants
    if err := s.importTenants(ctx, job); err != nil {
        s.handleImportError(ctx, job, err)
        return
    }

    // Import leases
    if err := s.importLeases(ctx, job); err != nil {
        s.handleImportError(ctx, job, err)
        return
    }

    // Mark as completed
    completedTime := time.Now()
    job.CompletedAt = &completedTime
    job.Status = domain.ImportStatusCompleted
    job.Progress = 100

    s.jobRepo.Update(ctx, job)
}

func (s *ImportExecutionService) importOwners(ctx context.Context, job *domain.ImportJob) error {
    job.CurrentEntity = "owners"
    s.jobRepo.Update(ctx, job)

    // Implementation: Create owners in batch
    // Update progress incrementally

    return nil
}
```

#### 5. Database Migration
**File**: `internal/infrastructure/database/migrations/20251011000003_add_import_tables.sql`

```sql
-- Migration: Add import and validation tables
-- Purpose: Support bulk CSV import with validation and progress tracking
-- Date: 2025-10-11

CREATE SCHEMA IF NOT EXISTS import_management;

-- Import jobs table
CREATE TABLE import_management.import_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES user_management.users(id),

    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    validation_id UUID,

    -- Progress
    progress INT DEFAULT 0 CHECK (progress >= 0 AND progress <= 100),
    current_entity VARCHAR(50),
    processed_count INT DEFAULT 0,
    total_count INT DEFAULT 0,

    -- Results
    imported_counts JSONB DEFAULT '{}'::jsonb,
    error_count INT DEFAULT 0,
    errors JSONB DEFAULT '[]'::jsonb,

    -- Metadata
    estimated_time_seconds INT,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT valid_status CHECK (status IN ('pending', 'validating', 'processing', 'completed', 'failed'))
);

-- Validation results table
CREATE TABLE import_management.validation_results (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,

    total_records INT DEFAULT 0,
    can_import BOOLEAN DEFAULT FALSE,
    entities JSONB DEFAULT '[]'::jsonb,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP WITH TIME ZONE DEFAULT (CURRENT_TIMESTAMP + INTERVAL '1 hour')
);

-- Indexes
CREATE INDEX idx_import_jobs_tenant_id ON import_management.import_jobs(tenant_id);
CREATE INDEX idx_import_jobs_user_id ON import_management.import_jobs(user_id);
CREATE INDEX idx_import_jobs_status ON import_management.import_jobs(status);
CREATE INDEX idx_validation_results_tenant_id ON import_management.validation_results(tenant_id);

-- Comments
COMMENT ON TABLE import_management.import_jobs IS 'Tracks bulk import jobs with progress and results';
COMMENT ON TABLE import_management.validation_results IS 'Stores CSV validation results for import preview';
```

---

## Success Metrics
- **Validation accuracy**: >99% (no false positives/negatives)
- **Import success rate**: >95%
- **Average import time**: <2 minutes for <1000 records
- **Error detection rate**: 100% of critical errors caught
- **User completion rate**: >80% complete import after starting

---

## Rollout Plan
### Week 2: Backend (Days 1-3)
- CSV parser and validation
- Import execution service
- Database schema
- API endpoints

### Week 2: Frontend (Days 4-5)
- Bulk import modal
- File upload and validation UI
- Progress tracking
- Result display

### Week 3: Testing & Deploy (Days 1-2)
- Integration tests
- E2E tests
- Performance testing
- Feature rollout

---

## Related Documents
- Previous: `02-TEAM_INVITATION_FLOW.md`
- Next: `04-IMPLEMENTATION_ROADMAP.md`

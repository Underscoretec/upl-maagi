/**
 * Import API Service
 * Handles all CSV import operations with the backend
 * Refactored to use non-blocking async pattern (2025-12-18)
 *
 * API Endpoints:
 * - POST /api/v1/imports/jobs - Create import job (returns 202 Accepted)
 * - GET /api/v1/imports/jobs/:id - Get job status
 * - GET /api/v1/imports/jobs - List all jobs
 * - DELETE /api/v1/imports/jobs/:id - Cancel job
 * - GET /api/v1/imports/templates/:entity_type - Get template metadata
 * - GET /api/v1/imports/templates/:entity_type/download - Download CSV template
 * - GET /api/v1/imports/templates - List all templates
 */

import { apiClient } from './apiClient'
import type {
  ImportTemplate,
  ImportJob,
  ImportReport,
  ImportError,
  ImportSkippedRow
} from '@/types/import'

export type EntityType = 'owners' | 'properties' | 'properties_with_units' | 'prospects' | 'leases' | 'renters' | 'lease_onboarding' | 'tax_records' | 'legacy_combo' | 'documents' | 'renter_payments' | 'owner_disbursements' | 'expenses'

export interface CreateImportJobRequest {
  file: File
  entityType: EntityType
  options?: {
    skipDuplicates?: boolean
    continueOnError?: boolean
    // Validate-only mode: processors short-circuit before any write. Used by the
    // Data Management flow's "Validate & map" step to check a file safely.
    validateOnly?: boolean
    // Dry-run preview mode (any processor that honors it; today: legacy_combo).
    dryRun?: boolean
    // Legacy-combo payment-schedule controls. Safely ignored by other entity types.
    skipPaymentSchedule?: boolean
    generateScheduleFromDate?: string  // ISO date YYYY-MM-DD
    // Legacy-invoice controls for invoice-creating imports (invoices,
    // renter_payments inline block, legacy_combo). Ignored by other types.
    legacyInvoiceIdMode?: 'preserve' | 'regenerate'
    onNumberCollision?: 'error' | 'skip' | 'suffix'
  }
}

export interface JobFilters {
  status?: ImportJob['status']
  entityType?: EntityType
  limit?: number
  offset?: number
}

export interface CreateImportJobResponse {
  jobId: string
  entityType: string
  status: string
  totalRows: number
  fileName: string
  message: string
}

// GET /imports/jobs/:id — job fields are returned FLAT under `data`
// (no `data.job` nesting) and use `id`/`type` (not `job_id`/`entity_type`).
export interface JobStatusResponse {
  id: string
  type: string
  file_name: string
  status: ImportJob['status']
  total_records: number
  processed_records: number
  successful_records: number
  failed_records: number
  skipped_records?: number
  progress_percent: number
  has_errors?: boolean
  error_count?: number
  validation_errors?: Array<{
    row: number
    column: string
    message: string
    value?: string
  }>
  error_details?: string[]
  created_at?: string
  started_at?: string
  completed_at?: string
}

interface ListJobItem {
  id: string
  type: string
  file_name: string
  status: ImportJob['status']
  total_records: number
  processed_records: number
  successful_records: number
  failed_records: number
  skipped_records?: number
  progress_percent: number
  created_at: string
  started_at?: string
  completed_at?: string
}

// GET /imports/jobs — shared paginated envelope: data.items[] + total/page/…
export interface ListJobsResponse {
  items: ListJobItem[]
  total: number
  page: number
  page_size: number
  total_pages: number
  has_next: boolean
  has_previous: boolean
}

/**
 * Import API Service - Non-blocking async pattern
 *
 * Usage:
 * 1. Call createImportJob() with file and options
 * 2. Get job_id from response (HTTP 202 Accepted)
 * 3. Show toast notification to user
 * 4. Close modal - don't block user
 * 5. Optionally poll getJobStatus() or use WebSocket for updates
 */
export const importApi = {
  /**
   * Get all available import templates
   */
  async getTemplates(): Promise<ImportTemplate[]> {
    const response = await apiClient.get('/imports/templates')
    return response.data.data.templates || response.data.data || []
  },

  /**
   * Get template metadata for a specific entity type
   */
  async getTemplate(entityType: EntityType): Promise<ImportTemplate> {
    const response = await apiClient.get(`/imports/templates/${entityType}`)
    return response.data.data
  },

  /**
   * Download a specific template as CSV file
   */
  async downloadTemplate(entityType: EntityType): Promise<Blob> {
    const response = await apiClient.get(`/imports/templates/${entityType}/download`, {
      responseType: 'blob',
      headers: {
        'Accept': 'text/csv'
      }
    })
    return response.data
  },

  /**
   * Create an import job (non-blocking, async processing)
   *
   * Returns HTTP 202 Accepted with job details.
   * The actual import processing happens asynchronously via NATS.
   *
   * @returns Job ID and initial status for tracking
   */
  async createImportJob(request: CreateImportJobRequest): Promise<CreateImportJobResponse> {
    const formData = new FormData()
    formData.append('file', request.file)
    formData.append('entity_type', request.entityType)

    // Add options with defaults
    formData.append('skip_duplicates', String(request.options?.skipDuplicates ?? true))
    formData.append('continue_on_error', String(request.options?.continueOnError ?? true))

    // Dry-run + legacy-combo payment-schedule controls. Only append when set
    // — backend defaults (false / nil) preserve existing behavior for callers
    // that don't pass them. Omitting keeps the payload compact.
    if (request.options?.validateOnly) {
      formData.append('validate_only', 'true')
    }
    if (request.options?.dryRun) {
      formData.append('dry_run', 'true')
    }
    if (request.options?.skipPaymentSchedule) {
      formData.append('skip_payment_schedule', 'true')
    }
    if (request.options?.generateScheduleFromDate) {
      formData.append('generate_schedule_from_date', request.options.generateScheduleFromDate)
    }
    if (request.options?.legacyInvoiceIdMode) {
      formData.append('legacy_invoice_id_mode', request.options.legacyInvoiceIdMode)
    }
    if (request.options?.onNumberCollision) {
      formData.append('on_number_collision', request.options.onNumberCollision)
    }

    const response = await apiClient.post<{
      success: boolean
      message: string
      data: {
        job: {
          id: string
          entity_type: string
          status: string
          total_rows: number
          file_name: string
          created_at: string
        }
        polling_url: string
      }
    }>('/imports/jobs', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      // Processing is async (backend returns 202 + a polling URL), but this POST
      // must still upload the file AND save it to object storage before the 202
      // comes back. On the default 30s client timeout a large combo upload to
      // prod S3 aborts with "timeout of 30000ms exceeded" even though the job is
      // fine. Give the upload leg a generous window; the real work is polled.
      timeout: 180000 // 3 minutes for the upload + server-side save
    })

    const job = response.data.data.job

    return {
      jobId: job.id,
      entityType: job.entity_type,
      status: job.status,
      totalRows: job.total_rows,
      fileName: job.file_name,
      message: response.data.message
    }
  },

  /**
   * Get the status of a specific import job
   * Use this for polling or displaying job progress
   */
  async getJobStatus(jobId: string): Promise<ImportJob> {
    const response = await apiClient.get<{
      success: boolean
      data: JobStatusResponse
    }>(`/imports/jobs/${jobId}`)

    const data = response.data.data

    return {
      id: data.id,
      tenantId: '',
      type: data.type,
      fileName: data.file_name,
      totalRecords: data.total_records,
      processedRecords: data.processed_records,
      successfulRecords: data.successful_records,
      failedRecords: data.failed_records,
      skippedRecords: data.skipped_records ?? 0,
      status: data.status,
      validationErrors: [],
      // The status payload carries validation_errors ({row, column, …}); map
      // them into the FE ImportError shape ({row, field, …}) so callers get a
      // consistent structure. Full post-import errors come from getJobReport.
      processingErrors: (data.validation_errors || []).map(err => ({
        row: err.row,
        field: err.column,
        message: err.message,
        code: 'processing_error',
        value: err.value
      })),
      startedAt: data.started_at,
      completedAt: data.completed_at,
      createdAt: data.created_at || data.started_at || new Date().toISOString()
    }
  },

  /**
   * List all import jobs with optional filters
   */
  async listJobs(filters?: JobFilters): Promise<{ jobs: ImportJob[]; total: number }> {
    const params: Record<string, any> = {}

    if (filters?.status) params.status = filters.status
    if (filters?.entityType) params.type = filters.entityType // Backend uses 'type', not 'entity_type'
    if (filters?.limit) params.limit = filters.limit
    if (filters?.offset) params.offset = filters.offset

    const response = await apiClient.get<{
      success: boolean
      data: ListJobsResponse
    }>('/imports/jobs', { params })

    const data = response.data.data

    const jobs = (data.items || []).map(job => ({
      id: job.id,
      tenantId: '',
      type: job.type,
      fileName: job.file_name,
      totalRecords: job.total_records,
      processedRecords: job.processed_records,
      successfulRecords: job.successful_records,
      failedRecords: job.failed_records,
      skippedRecords: job.skipped_records ?? 0,
      status: job.status,
      validationErrors: [],
      processingErrors: [],
      startedAt: job.started_at,
      completedAt: job.completed_at,
      createdAt: job.created_at || new Date().toISOString()
    }))

    return {
      jobs,
      total: data.total ?? jobs.length
    }
  },

  /**
   * Cancel a pending or processing import job
   */
  async cancelJob(jobId: string): Promise<void> {
    await apiClient.delete(`/imports/jobs/${jobId}`)
  },

  /**
   * Get detailed report for a completed job
   */
  async getJobReport(jobId: string): Promise<ImportReport> {
    const response = await apiClient.get<{
      success: boolean
      data: any
    }>(`/imports/jobs/${jobId}/report`)

    const data = response.data.data

    const summary = data.summary || {}

    return {
      jobId: data.job_id || jobId,
      summary: {
        totalRecords: summary.total_records || data.total_records || 0,
        successfulRecords: summary.successful_records || data.successful_records || 0,
        failedRecords: summary.failed_records || data.failed_records || 0,
        skippedRecords: summary.skipped_records || data.skipped_records || 0,
        duration: data.duration || 'N/A'
      },
      // Normalize the backend error entries ({row, column, message, value})
      // into the FE ImportError shape ({row, field, value, message, code}) so
      // the inline error table and the CSV download read a single consistent
      // structure. The backend has no per-error `code`, so tag them uniformly.
      errors: (data.errors || []).map(
        (err: { row: number; column?: string; field?: string; value?: unknown; message: string; code?: string }) => ({
          row: err.row,
          field: err.field ?? err.column ?? '',
          value: err.value,
          message: err.message,
          code: err.code ?? 'import_error'
        })
      ),
      // Rows the backend intentionally skipped (duplicate / already-exists /
      // policy-resolved). Mirrors the errors mapping so the skipped-details
      // table and its CSV download read one consistent shape. Keys are
      // backend snake_case ({row, identifier, reason}).
      skipped: (data.skipped || []).map(
        (s: { row: number; identifier?: string; reason: string }) => ({
          row: s.row,
          identifier: s.identifier ?? '',
          reason: s.reason
        })
      ),
      warnings: data.warnings || [],
      successfulRecords: data.successful_records_data,
      downloadUrl: data.download_url,
      // Preview report from a dry-run. Backend includes this only when the
      // job ran with dry_run=true. Pass through verbatim — the shape already
      // matches ImportPreviewReport (snake_case keys preserved by design).
      preview: data.preview || undefined
    }
  },

  /**
   * Download errors as CSV file (client-side generation)
   */
  async downloadErrors(errors: ImportError[]): Promise<void> {
    const headers = ['Row', 'Field', 'Value', 'Error Message', 'Code']
    // Tolerate raw backend entries ({column}) as well as normalized ones
    // ({field}) so the download works regardless of which the caller passes.
    const rows = errors.map(err => [
      err.row?.toString() ?? '',
      err.field || (err as ImportError & { column?: string }).column || '',
      err.value?.toString() || '',
      err.message,
      err.code || 'import_error'
    ])

    const csvContent = [
      headers.join(','),
      ...rows.map(row => row.map(cell => `"${(cell || '').replace(/"/g, '""')}"`).join(','))
    ].join('\n')

    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const link = document.createElement('a')
    const url = URL.createObjectURL(blob)

    link.setAttribute('href', url)
    link.setAttribute('download', `import-errors-${new Date().toISOString().slice(0, 10)}.csv`)
    link.style.visibility = 'hidden'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  },

  /**
   * Download skipped rows as CSV file (client-side generation).
   * Mirrors downloadErrors so skipped rows get view + download parity.
   */
  async downloadSkipped(rows: ImportSkippedRow[]): Promise<void> {
    const headers = ['Row', 'Identifier', 'Reason']
    const csvRows = rows.map(r => [
      r.row?.toString() ?? '',
      r.identifier || '',
      r.reason || ''
    ])

    const csvContent = [
      headers.join(','),
      ...csvRows.map(row => row.map(cell => `"${(cell || '').replace(/"/g, '""')}"`).join(','))
    ].join('\n')

    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
    const link = document.createElement('a')
    const url = URL.createObjectURL(blob)

    link.setAttribute('href', url)
    link.setAttribute('download', `import-skipped-${new Date().toISOString().slice(0, 10)}.csv`)
    link.style.visibility = 'hidden'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    URL.revokeObjectURL(url)
  }
}

// Export types for consumers
export type { ImportTemplate, ImportJob, ImportReport, ImportError }

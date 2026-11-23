/**
 * Bulk Import Job API
 *
 * PoC-compatible thin wrapper around `/api/v1/imports/jobs`. Mirrors the
 * `importApi` object from the maagi-ui PoC so the BulkImportWizard component
 * can be ported verbatim. The pre-existing `services/importApi.ts` keeps a
 * different surface (class with positional args) that other parts of the
 * app already depend on — leaving that untouched.
 *
 * API Endpoints:
 * - POST /api/v1/imports/jobs (multipart) → 202 Accepted
 * - GET  /api/v1/imports/jobs/:id
 * - GET  /api/v1/imports/jobs
 * - DELETE /api/v1/imports/jobs/:id
 * - GET  /api/v1/imports/templates
 * - GET  /api/v1/imports/templates/:entity_type
 * - GET  /api/v1/imports/templates/:entity_type/download
 */
import { apiClient } from './apiClient'
import type { ImportTemplate, ImportJob, ImportReport, ImportError } from '@/types/import'

export type EntityType =
  | 'owners'
  | 'properties'
  | 'properties_with_units'
  | 'prospects'
  | 'leases'
  | 'renters'
  | 'lease_onboarding'
  | 'tax_records'
  | 'legacy_combo'
  | 'documents'
  | 'renter_payments'
  | 'owner_disbursements'
  | 'expenses'

export interface CreateImportJobRequest {
  file: File
  entityType: EntityType
  options?: {
    skipDuplicates?: boolean
    continueOnError?: boolean
  }
}

export interface CreateImportJobResponse {
  jobId: string
  entityType: string
  status: string
  totalRows: number
  fileName: string
  message: string
}

interface JobStatusResponse {
  job_id: string
  entity_type: string
  file_name: string
  status: ImportJob['status']
  total_records: number
  processed_records: number
  successful_records: number
  failed_records: number
  progress: number
  started_at?: string
  completed_at?: string
  errors?: Array<{
    row: number
    column: string
    message: string
    value?: string
  }>
}

export const bulkImportJobApi = {
  async getTemplates(): Promise<ImportTemplate[]> {
    const response = await apiClient.get('/imports/templates')
    return response.data.data.templates || response.data.data || []
  },

  async getTemplate(entityType: EntityType): Promise<ImportTemplate> {
    const response = await apiClient.get(`/imports/templates/${entityType}`)
    return response.data.data
  },

  async downloadTemplate(entityType: EntityType): Promise<Blob> {
    const response = await apiClient.get(`/imports/templates/${entityType}/download`, {
      responseType: 'blob',
      headers: { Accept: 'text/csv' },
    })
    return response.data
  },

  async createImportJob(request: CreateImportJobRequest): Promise<CreateImportJobResponse> {
    const formData = new FormData()
    formData.append('file', request.file)
    formData.append('entity_type', request.entityType)
    formData.append('skip_duplicates', String(request.options?.skipDuplicates ?? true))
    formData.append('continue_on_error', String(request.options?.continueOnError ?? true))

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
      headers: { 'Content-Type': 'multipart/form-data' },
      validateStatus: (s) => s === 200 || s === 201 || s === 202,
    })

    const job = response.data.data.job
    return {
      jobId: job.id,
      entityType: job.entity_type,
      status: job.status,
      totalRows: job.total_rows,
      fileName: job.file_name,
      message: response.data.message,
    }
  },

  async getJobStatus(jobId: string): Promise<ImportJob> {
    const response = await apiClient.get<{ success: boolean; data: JobStatusResponse }>(
      `/imports/jobs/${jobId}`,
    )
    const data = response.data.data
    return {
      id: data.job_id,
      tenantId: '',
      type: data.entity_type,
      fileName: data.file_name,
      totalRecords: data.total_records,
      processedRecords: data.processed_records,
      successfulRecords: data.successful_records,
      failedRecords: data.failed_records,
      status: data.status,
      validationErrors: [],
      processingErrors:
        data.errors?.map((err) => ({
          row: err.row,
          field: err.column,
          message: err.message,
          code: 'processing_error',
          value: err.value,
        })) || [],
      startedAt: data.started_at,
      completedAt: data.completed_at,
      createdAt: data.started_at || new Date().toISOString(),
    }
  },

  async cancelJob(jobId: string): Promise<void> {
    await apiClient.delete(`/imports/jobs/${jobId}`)
  },

  async getJobReport(jobId: string): Promise<ImportReport> {
    const response = await apiClient.get<{ success: boolean; data: any }>(
      `/imports/jobs/${jobId}/report`,
    )
    const data = response.data.data
    const summary = data.summary || {}
    return {
      jobId: data.job_id || jobId,
      summary: {
        totalRecords: summary.total_records || data.total_records || 0,
        successfulRecords: summary.successful_records || data.successful_records || 0,
        failedRecords: summary.failed_records || data.failed_records || 0,
        skippedRecords: summary.skipped_records || data.skipped_records || 0,
        duration: data.duration || 'N/A',
      },
      errors: data.errors || [],
      warnings: data.warnings || [],
      successfulRecords: data.successful_records_data,
      downloadUrl: data.download_url,
    }
  },

  async downloadErrors(errors: ImportError[]): Promise<void> {
    const headers = ['Row', 'Field', 'Value', 'Error Message', 'Code']
    const rows = errors.map((err) => [
      err.row.toString(),
      err.field || '',
      err.value?.toString() || '',
      err.message,
      err.code,
    ])

    const csvContent = [
      headers.join(','),
      ...rows.map((row) =>
        row.map((cell) => `"${(cell || '').replace(/"/g, '""')}"`).join(','),
      ),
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
}

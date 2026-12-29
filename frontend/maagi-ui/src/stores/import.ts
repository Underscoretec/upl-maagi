/**
 * Import Store
 * Manages CSV import state and operations
 *
 * Refactored (2025-12-18):
 * - Removed blocking validation step
 * - Uses non-blocking async pattern (HTTP 202 Accepted + job tracking)
 * - Validation happens server-side during import job processing
 */

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type {
  ImportTemplate,
  ImportJob,
  ImportReport,
  ImportType
} from '@/types/import'
import { importApi, type JobFilters, type CreateImportJobResponse } from '@/services/importApi'

export const useImportStore = defineStore('import', () => {
  // State
  const currentJob = ref<ImportJob | null>(null)
  const jobs = ref<ImportJob[]>([])
  const templates = ref<ImportTemplate[]>([])
  const isImporting = ref(false)
  const isLoadingJobs = ref(false)
  const isLoadingTemplates = ref(false)
  const error = ref<string | null>(null)

  // Getters
  const hasJobs = computed(() => jobs.value.length > 0)
  const isJobCompleted = computed(() =>
    currentJob.value?.status === 'completed' || currentJob.value?.status === 'failed'
  )
  const currentProgress = computed(() => {
    if (!currentJob.value || currentJob.value.totalRecords === 0) return 0
    return Math.round((currentJob.value.processedRecords / currentJob.value.totalRecords) * 100)
  })

  // Actions

  /**
   * Fetch all import templates
   */
  async function fetchTemplates(): Promise<ImportTemplate[]> {
    isLoadingTemplates.value = true
    error.value = null

    try {
      const fetchedTemplates = await importApi.getTemplates()
      templates.value = fetchedTemplates
      return fetchedTemplates
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch import templates'
      console.error('Failed to fetch templates:', err)
      return []
    } finally {
      isLoadingTemplates.value = false
    }
  }

  /**
   * Download a CSV template
   */
  async function downloadTemplate(type: ImportType, fileName?: string): Promise<void> {
    error.value = null

    try {
      const blob = await importApi.downloadTemplate(type)

      // Create download link
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = fileName || `maagi-${type}-template.csv`
      link.style.visibility = 'hidden'
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      URL.revokeObjectURL(url)
    } catch (err: any) {
      error.value = err.message || 'Failed to download template'
      console.error('Failed to download template:', err)
      throw err
    }
  }

  /**
   * Start an import job (non-blocking, async processing)
   *
   * This creates an import job that processes asynchronously via NATS.
   * Returns immediately with job details for tracking.
   * Real-time updates are handled via WebSocket (useBulkImportRealtime).
   *
   * @param file - CSV file to import
   * @param type - Entity type (owners, properties, leases, etc.)
   * @param options - Import options (skipDuplicates, continueOnError, dryRun, skipPaymentSchedule, generateScheduleFromDate)
   * @returns Job creation response with job ID and initial status
   */
  async function startImportJob(
    file: File,
    type: ImportType,
    options?: {
      skipDuplicates?: boolean
      continueOnError?: boolean
      dryRun?: boolean
      skipPaymentSchedule?: boolean
      generateScheduleFromDate?: string
    }
  ): Promise<CreateImportJobResponse> {
    isImporting.value = true
    error.value = null

    try {
      const response = await importApi.createImportJob({
        file,
        entityType: type,
        options
      })

      // Set initial job state for tracking
      currentJob.value = {
        id: response.jobId,
        tenantId: '',
        type: response.entityType,
        fileName: response.fileName,
        totalRecords: response.totalRows,
        processedRecords: 0,
        successfulRecords: 0,
        failedRecords: 0,
        skippedRecords: 0,
        status: response.status as ImportJob['status'],
        validationErrors: [],
        processingErrors: [],
        createdAt: new Date().toISOString()
      }

      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to start import'
      console.error('Failed to start import job:', err)
      throw err
    } finally {
      isImporting.value = false
    }
  }

  /**
   * Get job status
   */
  async function getJobStatus(jobId: string): Promise<ImportJob> {
    error.value = null

    try {
      const job = await importApi.getJobStatus(jobId)

      // Update current job if it's the same one
      if (currentJob.value?.id === jobId) {
        currentJob.value = job
      }

      // Update in jobs list
      const index = jobs.value.findIndex(j => j.id === jobId)
      if (index !== -1) {
        jobs.value[index] = job
      }

      return job
    } catch (err: any) {
      error.value = err.message || 'Failed to get job status'
      console.error('Failed to get job status:', err)
      throw err
    }
  }

  /**
   * Get job report
   */
  async function getJobReport(jobId: string): Promise<ImportReport> {
    error.value = null

    try {
      return await importApi.getJobReport(jobId)
    } catch (err: any) {
      error.value = err.message || 'Failed to get job report'
      console.error('Failed to get job report:', err)
      throw err
    }
  }

  /**
   * Fetch all import jobs
   */
  async function fetchJobs(filters?: JobFilters): Promise<ImportJob[]> {
    isLoadingJobs.value = true
    error.value = null

    try {
      const { jobs: fetchedJobs } = await importApi.listJobs(filters)
      jobs.value = fetchedJobs
      return fetchedJobs
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch import jobs'
      console.error('Failed to fetch jobs:', err)
      return []
    } finally {
      isLoadingJobs.value = false
    }
  }

  /**
   * Download processing errors as CSV
   */
  async function downloadProcessingErrors(): Promise<void> {
    if (!currentJob.value || currentJob.value.processingErrors.length === 0) {
      return
    }

    try {
      await importApi.downloadErrors(currentJob.value.processingErrors)
    } catch (err: any) {
      error.value = err.message || 'Failed to download processing errors'
      console.error('Failed to download processing errors:', err)
      throw err
    }
  }

  /**
   * Reset import state
   */
  function reset(): void {
    currentJob.value = null
    isImporting.value = false
    error.value = null
  }

  /**
   * Clear error
   */
  function clearError(): void {
    error.value = null
  }

  /**
   * Set current job
   */
  function setCurrentJob(job: ImportJob | null): void {
    currentJob.value = job
  }

  return {
    // State
    currentJob,
    jobs,
    templates,
    isImporting,
    isLoadingJobs,
    isLoadingTemplates,
    error,

    // Getters
    hasJobs,
    isJobCompleted,
    currentProgress,

    // Actions
    fetchTemplates,
    downloadTemplate,
    startImportJob,
    getJobStatus,
    getJobReport,
    fetchJobs,
    downloadProcessingErrors,
    reset,
    clearError,
    setCurrentJob
  }
})

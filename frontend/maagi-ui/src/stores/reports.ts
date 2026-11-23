/**
 * Pinia store for Agency Financial Roll-Up Reports.
 *
 * Holds the job list, the active detail job, the catalogue, and exposes
 * actions that components call directly.  SSE events are fed into the store
 * via `applyReportEvent()` — the composable `useReportNotifications` calls
 * that action whenever the SSE stream delivers a completion/failure message.
 */

import { defineStore } from 'pinia'
import { ref } from 'vue'
import { reportsApi } from '@/services/reportsApi'
import type {
  ReportJob,
  RollupResult,
  ReportCatalogue,
  SubmitReportRequest,
  ReportSSEEvent,
  ReportStatus,
} from '@/types/reports'

export const useReportsStore = defineStore('reports', () => {
  // ---------------------------------------------------------------------------
  // State
  // ---------------------------------------------------------------------------

  const jobs = ref<ReportJob[]>([])
  const activeJob = ref<ReportJob | null>(null)
  const activeResult = ref<RollupResult | null>(null)
  const catalogue = ref<ReportCatalogue | null>(null)
  const isLoading = ref(false)
  const isFetchingResult = ref(false)
  const error = ref<string | null>(null)
  /** Total from the last paginated list call */
  const totalJobs = ref(0)
  const currentPage = ref(1)
  const pageSize = ref(20)

  // ---------------------------------------------------------------------------
  // Helpers
  // ---------------------------------------------------------------------------

  function _updateJobInList(jobId: string, patch: Partial<ReportJob>) {
    const idx = jobs.value.findIndex((j) => j.job_id === jobId)
    if (idx !== -1) {
      jobs.value[idx] = { ...jobs.value[idx], ...patch }
    }
    if (activeJob.value?.job_id === jobId) {
      activeJob.value = { ...activeJob.value, ...patch }
    }
  }

  // ---------------------------------------------------------------------------
  // Actions
  // ---------------------------------------------------------------------------

  /**
   * Fetch a page of jobs for the current tenant.
   */
  async function fetchJobs(page = 1, size = pageSize.value): Promise<void> {
    isLoading.value = true
    error.value = null
    currentPage.value = page
    pageSize.value = size
    try {
      const result = await reportsApi.listJobs({ page, page_size: size })
      jobs.value = result.items ?? []
      totalJobs.value = result.total ?? 0
    } catch (err: unknown) {
      error.value = (err as Error).message ?? 'Failed to load reports'
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Submit a new report job and prepend the returned job to the list.
   *
   * Returns `{ job, inlined }` so the caller can decide whether to navigate
   * to the detail view immediately (inlined) or show "queued" feedback.
   */
  async function submitJob(req: SubmitReportRequest): Promise<{ job: ReportJob; inlined: boolean }> {
    isLoading.value = true
    error.value = null
    try {
      const result = await reportsApi.submitJob(req)
      jobs.value.unshift(result.job)
      return result
    } catch (err: unknown) {
      error.value = (err as Error).message ?? 'Failed to submit report'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Load a single job by ID into `activeJob`.
   * Called on the detail view mount and on SSE reconnect.
   */
  async function fetchJob(jobId: string): Promise<void> {
    isLoading.value = true
    error.value = null
    try {
      const job = await reportsApi.getJob(jobId)
      activeJob.value = job
      _updateJobInList(jobId, job)
    } catch (err: unknown) {
      error.value = (err as Error).message ?? 'Failed to load report'
    } finally {
      isLoading.value = false
    }
  }

  /**
   * Fetch the result of the active job.
   * Throws if the result was already downloaded (410 status).
   */
  async function fetchResult(jobId: string): Promise<RollupResult> {
    isFetchingResult.value = true
    error.value = null
    try {
      const result = await reportsApi.getResult(jobId)
      activeResult.value = result
      // Mark first_downloaded_at on the in-memory job so the UI can show
      // "already downloaded" without needing a full page reload
      _updateJobInList(jobId, { first_downloaded_at: new Date().toISOString() })
      if (activeJob.value?.job_id === jobId) {
        activeJob.value = { ...activeJob.value, first_downloaded_at: new Date().toISOString() }
      }
      return result
    } finally {
      isFetchingResult.value = false
    }
  }

  /**
   * Load (and cache) the static report-type catalogue.
   * Subsequent calls are no-ops if the catalogue is already cached.
   */
  async function fetchCatalogue(): Promise<void> {
    if (catalogue.value) return
    try {
      catalogue.value = await reportsApi.getCatalogue()
    } catch (err: unknown) {
      error.value = (err as Error).message ?? 'Failed to load catalogue'
    }
  }

  /**
   * Apply an SSE event payload to the in-memory job list and `activeJob`.
   * Called by `useReportNotifications` whenever an event arrives.
   */
  function applyReportEvent(event: ReportSSEEvent): void {
    const status: ReportStatus =
      event.type === 'report_completed' ? 'completed' : 'failed'

    const patch: Partial<ReportJob> = {
      status,
      completed_at: event.completed_at,
      duration_ms: event.duration_ms,
      row_count: event.row_count,
      result_url: event.result_url,
      result_expires_at: event.result_expires_at,
      error_message: event.error_message ?? undefined,
    }

    _updateJobInList(event.job_id, patch)

    // If the job isn't in the list yet (e.g., submitted in a different tab),
    // add a minimal stub so the list shows it once the user refreshes.
    const exists = jobs.value.some((j) => j.job_id === event.job_id)
    if (!exists) {
      const stub: ReportJob = {
        job_id: event.job_id,
        report_type: event.report_type,
        format: event.format ?? 'json',
        status,
        submitted_at: event.completed_at ?? new Date().toISOString(),
        completed_at: event.completed_at,
        duration_ms: event.duration_ms,
        result_url: event.result_url,
        result_expires_at: event.result_expires_at,
        error_message: event.error_message ?? undefined,
      }
      jobs.value.unshift(stub)
    }
  }

  /**
   * Delete a job by ID. Removes it from the in-memory list on success.
   */
  async function deleteJob(jobId: string): Promise<void> {
    await reportsApi.deleteJob(jobId)
    jobs.value = jobs.value.filter((j) => j.job_id !== jobId)
    if (totalJobs.value > 0) totalJobs.value -= 1
    if (activeJob.value?.job_id === jobId) {
      activeJob.value = null
      activeResult.value = null
    }
  }

  /** Clear the active job / result when navigating away from the detail view. */
  function clearActiveJob(): void {
    activeJob.value = null
    activeResult.value = null
  }

  return {
    // state
    jobs,
    activeJob,
    activeResult,
    catalogue,
    isLoading,
    isFetchingResult,
    error,
    totalJobs,
    currentPage,
    pageSize,
    // actions
    fetchJobs,
    submitJob,
    fetchJob,
    fetchResult,
    fetchCatalogue,
    applyReportEvent,
    deleteJob,
    clearActiveJob,
  }
})

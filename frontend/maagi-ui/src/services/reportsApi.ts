/**
 * Agency Financial Roll-Up Reports API Service
 *
 * Wraps the five backend endpoints:
 *   POST   /reporting/jobs          – submit a job
 *   GET    /reporting/jobs           – list jobs (paginated)
 *   GET    /reporting/jobs/:id       – status snapshot
 *   GET    /reporting/jobs/:id/result – fetch result (once-only)
 *   GET    /reporting/jobs/catalogue  – static catalogue
 */

import { createApiClient, type MAAGIApiError } from './apiClient'
import type { AxiosInstance } from 'axios'
import type {
  SubmitReportRequest,
  ReportJob,
  RollupResult,
  ReportJobsPage,
  ReportCatalogue,
} from '@/types/reports'

interface ListJobsFilters {
  page?: number
  page_size?: number
  submitted_by_user_id?: string
}

class ReportsApiService {
  private client: AxiosInstance

  constructor() {
    this.client = createApiClient()
  }

  /**
   * Submit a new report job.
   *
   * The endpoint is always 202. The fast path is signalled in the BODY, not the
   * status code: `job.inlined === true` (with `status: 'completed'` and
   * `result_data` embedded) means the result was computed synchronously.
   */
  async submitJob(req: SubmitReportRequest): Promise<{ job: ReportJob; inlined: boolean }> {
    const response = await this.client.post<{ success: boolean; data: ReportJob }>(
      '/reporting/jobs',
      req
    )
    const job = response.data?.data ?? (response.data as unknown as ReportJob)
    const inlined = job?.inlined === true
    return { job, inlined }
  }

  /**
   * Fetch a single job status snapshot (used on page load / SSE reconnect).
   */
  async getJob(jobId: string): Promise<ReportJob> {
    const response = await this.client.get<{ success: boolean; data: ReportJob }>(
      `/reporting/jobs/${jobId}`
    )
    return response.data?.data ?? (response.data as unknown as ReportJob)
  }

  /**
   * Fetch the result of a completed job.
   *
   * Backend behaviour:
   *  - First call  → 200 with inline JSON data (or 302 redirect to CSV blob URL)
   *  - Second call → 410 Gone (throws MAAGIApiError with status 410)
   *
   * For CSV jobs the axios client follows the 302 redirect automatically and
   * returns the file bytes; callers should treat `result.download_url` presence
   * as a signal to trigger a browser download instead.
   */
  async getResult(jobId: string): Promise<RollupResult> {
    const response = await this.client.get<{ success: boolean; data: RollupResult }>(
      `/reporting/jobs/${jobId}/result`,
      {
        // Allow 410 to propagate without triggering the global error handler
        validateStatus: (status) => (status >= 200 && status < 300) || status === 410,
      }
    )

    if (response.status === 410) {
      // Re-throw as an identifiable error so the UI can display the "already downloaded" message
      const err: any = new Error('ALREADY_DOWNLOADED')
      err.status = 410
      throw err
    }

    // Backend returns the rollup payload directly under `data` (per
    // CLAUDE-API-GUIDELINES — focused entity per endpoint, no re-wrapping
    // a job DTO around it). Job metadata is fetched separately via getJob().
    return response.data?.data as RollupResult
  }

  /**
   * List jobs for the current user's tenant.
   */
  async listJobs(filters: ListJobsFilters = {}): Promise<ReportJobsPage> {
    const params: Record<string, string | number> = {}
    if (filters.page !== undefined) params.page = filters.page
    if (filters.page_size !== undefined) params.page_size = filters.page_size
    if (filters.submitted_by_user_id) params.submitted_by_user_id = filters.submitted_by_user_id

    const response = await this.client.get<{ success: boolean; data: ReportJobsPage }>(
      '/reporting/jobs',
      { params }
    )
    return response.data?.data ?? (response.data as unknown as ReportJobsPage)
  }

  /**
   * Delete a report job for the current tenant.
   */
  async deleteJob(jobId: string): Promise<void> {
    await this.client.delete(`/reporting/jobs/${jobId}`)
  }

  /**
   * Fetch the static report-type catalogue.
   * The result is small and immutable — callers should cache it in the store.
   */
  async getCatalogue(): Promise<ReportCatalogue> {
    const response = await this.client.get<{ success: boolean; data: ReportCatalogue }>(
      '/reporting/jobs/catalogue'
    )
    return response.data?.data ?? (response.data as unknown as ReportCatalogue)
  }
}

export const reportsApi = new ReportsApiService()

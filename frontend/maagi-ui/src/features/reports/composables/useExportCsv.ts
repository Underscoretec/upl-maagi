/**
 * Shared "Export CSV" helper for every result view (RenterBalances /
 * OwnerDisbursements / ExpensesByBearer).
 *
 * The result views never build the CSV themselves anymore: clicking the
 * Export CSV button submits a new format=csv job using the same parameters
 * the user already submitted for the JSON view, then navigates to the new
 * job's detail page. The backend's inline-completion fast path means the
 * Download button is ready in <100 ms for typical roll-up sizes.
 *
 * This guarantees the on-screen JSON view and the downloaded CSV come from
 * the same spec — see docs/proposals/agency/reporting/csv-export-consistency.md.
 */

import type { Router } from 'vue-router'
import type { Composer } from 'vue-i18n'
import { reportsApi } from '@/services/reportsApi'
import type { useReportsStore } from '@/stores/reports'
import type { useToast } from '@/composables/useToast'
import type { SubmitReportRequest, ReportType, ReportGranularity } from '@/types/reports'

type ReportsStore = ReturnType<typeof useReportsStore>
type ToastApi = ReturnType<typeof useToast>

export async function submitCsvFromActiveJob(
  store: ReportsStore,
  router: Router,
  toast: ToastApi,
  t: Composer['t'],
): Promise<void> {
  const job = store.activeJob
  if (!job) {
    toast.error(t('reports.action.export_csv_no_active_job'))
    return
  }

  const req: SubmitReportRequest = {
    report_type: job.report_type as ReportType,
    granularity: (job.granularity ?? 'rollup') as ReportGranularity,
    format: 'csv',
    // The backend persists the original params on the job row, so we replay
    // them verbatim. Type assertion is safe because the catalogue guarantees
    // the shape matches the report_type.
    params: (job.params ?? {}) as SubmitReportRequest['params'],
  }

  try {
    const { job: csvJob, inlined } = await store.submitJob(req)

    // Fast path: typical roll-ups complete inline in <100 ms. Fetch the
    // presigned download URL and start the file download from THIS page so
    // the user doesn't have to navigate to the new job's detail view.
    //
    // IMPORTANT: call reportsApi.getResult() directly, NOT store.fetchResult().
    // The store version overwrites `activeResult` with the CSV job's
    // `{ download_url }` payload, which has no `renters`/`owners`/`bearers`
    // field — the JSON view we're still rendering then crashes its computed
    // insights with "renters is not iterable".
    if (inlined) {
      try {
        const result = (await reportsApi.getResult(csvJob.job_id)) as unknown as {
          download_url?: string
        }
        if (result?.download_url) {
          // Use a hidden <a download> rather than window.location.href so the
          // browser stays on the current page (no SPA teardown / no Vue
          // unmount cascade). Garage's Content-Disposition triggers the save.
          const a = document.createElement('a')
          a.href = result.download_url
          a.rel = 'noopener'
          // download attribute is honoured cross-origin only when the server
          // sends Content-Disposition: attachment, which Garage already does.
          a.download = ''
          document.body.appendChild(a)
          a.click()
          document.body.removeChild(a)
          toast.success(t('reports.action.export_csv_downloading'))
          return
        }
      } catch {
        // Fall through to the detail-view navigation as a safety net.
      }
    }

    // Slow path or no download URL: queue the job and send the user to its
    // detail page so they can hit Download when the worker finishes.
    toast.success(t('reports.action.export_csv_submit_toast'))
    await router.push({ name: 'analytics-reports-detail', params: { id: csvJob.job_id } })
  } catch (err: unknown) {
    const anyErr = err as { status?: number; response?: { headers?: Record<string, string> } }
    if (anyErr?.status === 429) {
      const retryAfter = anyErr?.response?.headers?.['retry-after'] ?? '30'
      toast.error(t('reports.submit.too_many_jobs', { seconds: retryAfter }))
      return
    }
    toast.error((err as Error)?.message ?? t('reports.action.export_csv_failed'))
  }
}

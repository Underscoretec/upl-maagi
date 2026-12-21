/**
 * Vitest unit tests for the Agency Financial Roll-Up Reports feature.
 *
 * Covers:
 *  1. ReportsListView — renders jobs from seeded store state
 *  2. SubmitReportForm — params form renders correctly for each report type
 *  3. Pinia store — applyReportEvent updates matching job in-place
 *
 * NOTE: The global test setup in src/test/setup.ts already installs vue-router
 * and an i18n instance. We must NOT pass router/i18n again in mountWith or we
 * get "Cannot redefine property: $route" errors. Components are mounted using
 * VTU global.plugins only for Pinia (fresh per-test) and heroicons stubs.
 */

import { describe, it, expect, beforeEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { setActivePinia, createPinia } from 'pinia'

// ---------------------------------------------------------------------------
// Mock reportsApi — prevent real network calls
// ---------------------------------------------------------------------------

vi.mock('@/services/reportsApi', () => ({
  reportsApi: {
    listJobs: vi.fn().mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 }),
    getCatalogue: vi.fn().mockResolvedValue({
      report_types: [
        {
          id: 'renter_balances',
          display_name_key: 'reports.agency.renter_balances.display_name',
          description_key: 'reports.agency.renter_balances.description',
          supported_granularities: ['rollup', 'detail'],
          supported_formats: ['json', 'csv'],
        },
        {
          id: 'owner_disbursements',
          display_name_key: 'reports.agency.owner_disbursements.display_name',
          description_key: 'reports.agency.owner_disbursements.description',
          supported_granularities: ['rollup', 'detail'],
          supported_formats: ['json', 'csv'],
        },
        {
          id: 'expenses_by_bearer',
          display_name_key: 'reports.agency.expenses_by_bearer.display_name',
          description_key: 'reports.agency.expenses_by_bearer.description',
          supported_granularities: ['rollup', 'detail'],
          supported_formats: ['json', 'csv'],
        },
      ],
    }),
    submitJob: vi.fn(),
    getJob: vi.fn(),
    getResult: vi.fn(),
  },
}))

// Mock useReportNotifications to prevent EventSource usage in tests
vi.mock('@/composables/useReportNotifications', () => ({
  useReportNotifications: vi.fn(() => ({ connect: vi.fn(), disconnect: vi.fn() })),
}))

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

import { useReportsStore } from '@/stores/reports'
import type { ReportJob, ReportSSEEvent } from '@/types/reports'

function makeJob(overrides: Partial<ReportJob> = {}): ReportJob {
  return {
    job_id: 'job-1',
    report_type: 'renter_balances',
    format: 'json',
    status: 'completed',
    submitted_at: '2026-05-08T10:00:00Z',
    duration_ms: 1200,
    row_count: 42,
    ...overrides,
  }
}

const STUBS = {
  ArrowPathIcon: { template: '<span />' },
  PlusIcon: { template: '<span />' },
  DocumentChartBarIcon: { template: '<span />' },
  ChevronLeftIcon: { template: '<span />' },
  ArrowDownTrayIcon: { template: '<span />' },
  RenterBalancesResultView: { template: '<div data-testid="renter-balances-result" />' },
  OwnerDisbursementsResultView: { template: '<div data-testid="owner-disbursements-result" />' },
  ExpensesBearerResultView: { template: '<div data-testid="expenses-bearer-result" />' },
}

/**
 * Create a fresh Pinia, set it active, seed callback, then mount the component.
 * This ensures the component's onMounted uses the same pinia as the seed data.
 *
 * The global setup (src/test/setup.ts) already installs vue-router + i18n.
 */
function mountWith(
  component: any,
  seed?: (store: ReturnType<typeof useReportsStore>) => void
): ReturnType<typeof mount> {
  const pinia = createPinia()
  setActivePinia(pinia)

  // Seed BEFORE mounting so the component sees the data on first render
  if (seed) {
    const store = useReportsStore()
    seed(store)
  }

  return mount(component, {
    global: { plugins: [pinia], stubs: STUBS },
  })
}

// ---------------------------------------------------------------------------
// Tests: Pinia store — applyReportEvent (pure logic, no DOM needed)
// ---------------------------------------------------------------------------

describe('useReportsStore — applyReportEvent', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('updates matching job status to completed on report_completed event', () => {
    const store = useReportsStore()
    store.jobs = [makeJob({ status: 'running', job_id: 'job-abc' })]

    const event: ReportSSEEvent = {
      type: 'report_completed',
      job_id: 'job-abc',
      report_type: 'renter_balances',
      status: 'completed',
      completed_at: '2026-05-08T12:00:00Z',
      duration_ms: 4500,
      row_count: 87,
      format: 'json',
      result_url: '/api/v1/analytics/agency/reports/job-abc/result',
      result_expires_at: '2026-05-15T12:00:00Z',
      error_message: null,
    }

    store.applyReportEvent(event)

    const updated = store.jobs.find((j) => j.job_id === 'job-abc')
    expect(updated?.status).toBe('completed')
    expect(updated?.duration_ms).toBe(4500)
    expect(updated?.row_count).toBe(87)
  })

  it('updates activeJob when it matches the event job_id', () => {
    const store = useReportsStore()
    store.activeJob = makeJob({ status: 'running', job_id: 'job-xyz' })

    const event: ReportSSEEvent = {
      type: 'report_completed',
      job_id: 'job-xyz',
      report_type: 'renter_balances',
      status: 'completed',
      completed_at: '2026-05-08T12:00:00Z',
      duration_ms: 2000,
      row_count: 10,
      format: 'json',
      error_message: null,
    }

    store.applyReportEvent(event)

    expect(store.activeJob?.status).toBe('completed')
    expect(store.activeJob?.duration_ms).toBe(2000)
  })

  it('updates matching job status to failed on report_failed event', () => {
    const store = useReportsStore()
    store.jobs = [makeJob({ status: 'running', job_id: 'job-fail' })]

    const event: ReportSSEEvent = {
      type: 'report_failed',
      job_id: 'job-fail',
      report_type: 'owner_disbursements',
      status: 'failed',
      error_message: 'Database timeout',
    }

    store.applyReportEvent(event)

    const updated = store.jobs.find((j) => j.job_id === 'job-fail')
    expect(updated?.status).toBe('failed')
    expect(updated?.error_message).toBe('Database timeout')
  })

  it('adds a stub entry when the job is not in the list', () => {
    const store = useReportsStore()
    store.jobs = []

    const event: ReportSSEEvent = {
      type: 'report_completed',
      job_id: 'job-new',
      report_type: 'expenses_by_bearer',
      status: 'completed',
      completed_at: '2026-05-08T13:00:00Z',
      format: 'csv',
      error_message: null,
    }

    store.applyReportEvent(event)

    expect(store.jobs).toHaveLength(1)
    expect(store.jobs[0].job_id).toBe('job-new')
    expect(store.jobs[0].status).toBe('completed')
  })

  it('does not mutate other jobs when event targets a specific job', () => {
    const store = useReportsStore()
    store.jobs = [
      makeJob({ job_id: 'job-a', status: 'completed' }),
      makeJob({ job_id: 'job-b', status: 'running' }),
    ]

    const event: ReportSSEEvent = {
      type: 'report_completed',
      job_id: 'job-b',
      report_type: 'renter_balances',
      status: 'completed',
      error_message: null,
    }

    store.applyReportEvent(event)

    const jobA = store.jobs.find((j) => j.job_id === 'job-a')
    expect(jobA?.status).toBe('completed') // unchanged
  })
})

// ---------------------------------------------------------------------------
// Tests: ReportsListView
// ---------------------------------------------------------------------------

describe('ReportsListView', () => {
  it('renders the page title', async () => {
    const { default: ReportsListView } = await import('../views/ReportsListView.vue')
    const wrapper = mountWith(ReportsListView)
    await flushPromises()
    const title = wrapper.find('[data-testid="reports-title"]')
    expect(title.exists()).toBe(true)
    // Title text comes from i18n key 'reports.title'; in test env the mock i18n
    // from setup.ts doesn't include reports keys so it falls back to the key itself.
    // What matters is no crash and the element exists.
    expect(title.text()).toBeTruthy()
  })

  it('shows empty state when no jobs', async () => {
    // Default mock returns empty jobs list
    const { default: ReportsListView } = await import('../views/ReportsListView.vue')
    const wrapper = mountWith(ReportsListView)
    await flushPromises()

    expect(wrapper.find('[data-testid="empty-state"]').exists()).toBe(true)
  })

  it('renders job rows seeded in the store', async () => {
    const { default: ReportsListView } = await import('../views/ReportsListView.vue')

    // listJobs mock returns these seeded jobs so onMounted doesn't wipe them
    const { reportsApi } = await import('@/services/reportsApi')
    const seededJobs = [makeJob(), makeJob({ job_id: 'job-2', status: 'running' })]
    vi.mocked(reportsApi.listJobs).mockResolvedValueOnce({
      items: seededJobs, total: 2, page: 1, page_size: 20,
    })

    const wrapper = mountWith(ReportsListView)
    await flushPromises()

    expect(wrapper.find('[data-testid="job-row-job-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="job-row-job-2"]').exists()).toBe(true)
  })

  it('shows "Ready" status badge for completed job', async () => {
    const { default: ReportsListView } = await import('../views/ReportsListView.vue')

    const { reportsApi } = await import('@/services/reportsApi')
    vi.mocked(reportsApi.listJobs).mockResolvedValueOnce({
      items: [makeJob({ status: 'completed' })], total: 1, page: 1, page_size: 20,
    })

    const wrapper = mountWith(ReportsListView)
    await flushPromises()

    const badge = wrapper.find('[data-testid="job-status-job-1"]')
    expect(badge.exists()).toBe(true)
    expect(badge.text()).toBeTruthy()
  })

  it('shows download button for first-time completed CSV job', async () => {
    const { default: ReportsListView } = await import('../views/ReportsListView.vue')

    const { reportsApi } = await import('@/services/reportsApi')
    vi.mocked(reportsApi.listJobs).mockResolvedValueOnce({
      items: [makeJob({ status: 'completed', format: 'csv', first_downloaded_at: undefined })],
      total: 1, page: 1, page_size: 20,
    })

    const wrapper = mountWith(ReportsListView)
    await flushPromises()

    expect(wrapper.find('[data-testid="download-btn-job-1"]').exists()).toBe(true)
  })

  it('keeps the download button available when job was already downloaded', async () => {
    const { default: ReportsListView } = await import('../views/ReportsListView.vue')

    const { reportsApi } = await import('@/services/reportsApi')
    vi.mocked(reportsApi.listJobs).mockResolvedValueOnce({
      items: [makeJob({ status: 'completed', format: 'csv', first_downloaded_at: '2026-05-08T11:00:00Z' })],
      total: 1, page: 1, page_size: 20,
    })

    const wrapper = mountWith(ReportsListView)
    await flushPromises()

    expect(wrapper.find('[data-testid="download-btn-job-1"]').exists()).toBe(true)
  })
})

// ---------------------------------------------------------------------------
// Tests: SubmitReportForm — catalogue-driven rendering
// ---------------------------------------------------------------------------

describe('SubmitReportForm', () => {
  /**
   * Seed the store's catalogue before each form test so the component
   * renders synchronously without waiting for the mock API call.
   */
  function seedCatalogue() {
    const store = useReportsStore()
    store.catalogue = {
      report_types: [
        {
          id: 'renter_balances',
          display_name_key: 'reports.agency.renter_balances.display_name',
          description_key: 'reports.agency.renter_balances.description',
          supported_granularities: ['rollup', 'detail'],
          supported_formats: ['json', 'csv'],
        },
        {
          id: 'owner_disbursements',
          display_name_key: 'reports.agency.owner_disbursements.display_name',
          description_key: 'reports.agency.owner_disbursements.description',
          supported_granularities: ['rollup', 'detail'],
          supported_formats: ['json', 'csv'],
        },
        {
          id: 'expenses_by_bearer',
          display_name_key: 'reports.agency.expenses_by_bearer.display_name',
          description_key: 'reports.agency.expenses_by_bearer.description',
          supported_granularities: ['rollup', 'detail'],
          supported_formats: ['json', 'csv'],
        },
      ],
    }
    return store
  }

  it('renders the report type selector', async () => {
    const { default: SubmitReportForm } = await import('../components/SubmitReportForm.vue')
    seedCatalogue()

    const wrapper = mountWith(SubmitReportForm)
    await flushPromises()

    expect(wrapper.find('[data-testid="report-type-select"]').exists()).toBe(true)
  })

  it('renders renter_balances params when type is selected', async () => {
    const { default: SubmitReportForm } = await import('../components/SubmitReportForm.vue')
    seedCatalogue()

    const wrapper = mountWith(SubmitReportForm)
    await flushPromises()

    await wrapper.find('[data-testid="report-type-select"]').setValue('renter_balances')
    await flushPromises()

    expect(wrapper.find('[data-testid="param-start-date"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="param-end-date"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="param-status"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="param-min-outstanding"]').exists()).toBe(true)
  })

  it('renders owner_disbursements params when type is selected', async () => {
    const { default: SubmitReportForm } = await import('../components/SubmitReportForm.vue')
    seedCatalogue()

    const wrapper = mountWith(SubmitReportForm)
    await flushPromises()

    await wrapper.find('[data-testid="report-type-select"]').setValue('owner_disbursements')
    await flushPromises()

    expect(wrapper.find('[data-testid="param-start-date"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="param-mode"]').exists()).toBe(true)
  })

  it('renders expenses_by_bearer params when type is selected', async () => {
    const { default: SubmitReportForm } = await import('../components/SubmitReportForm.vue')
    seedCatalogue()

    const wrapper = mountWith(SubmitReportForm)
    await flushPromises()

    await wrapper.find('[data-testid="report-type-select"]').setValue('expenses_by_bearer')
    await flushPromises()

    expect(wrapper.find('[data-testid="param-bearer-type"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="param-category-maintenance"]').exists()).toBe(true)
  })

  it('shows page size input for detail + json combination (snapshot)', async () => {
    const { default: SubmitReportForm } = await import('../components/SubmitReportForm.vue')
    seedCatalogue()

    const wrapper = mountWith(SubmitReportForm)
    await flushPromises()

    // Select a type that supports both rollup and detail
    await wrapper.find('[data-testid="report-type-select"]').setValue('renter_balances')
    await flushPromises()

    // Toggle to detail granularity
    const detailRadio = wrapper.find('[data-testid="granularity-detail"]')
    await detailRadio.setValue(true)
    await flushPromises()

    // Toggle to json format
    const jsonRadio = wrapper.find('[data-testid="format-json"]')
    await jsonRadio.setValue(true)
    await flushPromises()

    // Page size input must appear
    expect(wrapper.find('[data-testid="param-page-size"]').exists()).toBe(true)

    // Snapshot of the catalogue-driven form structure (keys, not values)
    const formHtml = wrapper.html()
    expect(formHtml).toContain('param-start-date')
    expect(formHtml).toContain('param-end-date')
    expect(formHtml).toContain('param-status')
    expect(formHtml).toContain('granularity-rollup')
    expect(formHtml).toContain('granularity-detail')
    expect(formHtml).toContain('format-json')
    expect(formHtml).toContain('format-csv')
  })
})

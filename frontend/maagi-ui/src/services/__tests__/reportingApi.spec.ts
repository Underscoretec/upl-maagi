import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { AgencyOverviewResponse, MyWorkResponse } from '../reportingApi'

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
  },
}))

// Home UI workstream — Slice 1 (Home > Overview). Locks in the wire shape
// for GET /reporting/agency-overview, mirroring
// services.AgencyOverviewResponse (agency_overview_service.go) field-for-field.
describe('reportingApi.getAgencyOverview', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>

  const mockResponse: AgencyOverviewResponse = {
    kpis: {
      active_owners: 91,
      managed_properties: 130,
      occupancy_rate: 83.2,
      active_leases: 298,
    },
    portfolio: { total: 140, rented: 107, vacant: 23, maintenance: 6, available_soon: 6 },
    leasing: {
      active_prospects: 12,
      viewings_this_week: 5,
      applications_under_review: 4,
      planned_move_ins: 2,
      leases_expiring_60d: 6,
    },
    mandates: {
      by_type: { rental: 104, sales: 21, tax: 33 },
      expiring_soon: 7,
    },
    to_watch: {
      urgent_maintenance: 2,
      owner_decisions_pending: 3,
      leases_expiring: 6,
      statements_not_distributed: 1,
    },
    recent_activity: [
      { type: 'move_in', summary: 'Tenant move-in — Apt A101', at: '2026-09-08T10:00:00Z' },
    ],
    last_updated: '2026-09-08T12:00:00Z',
  }

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
  })

  it('calls the agency-overview endpoint and unwraps response.data.data', async () => {
    apiClientMock.get.mockResolvedValue({
      data: { success: true, message: 'OK', data: mockResponse },
    })

    const { reportingApi } = await import('../reportingApi')
    const result = await reportingApi.getAgencyOverview()

    expect(apiClientMock.get).toHaveBeenCalledWith(
      '/reporting/agency-overview',
      expect.objectContaining({ params: undefined })
    )
    expect(result).toEqual(mockResponse)
  })

  it('omits financial_cycle when the caller lacks financial:view (backend omitempty)', async () => {
    // mockResponse deliberately has no financial_cycle key, mirroring the
    // backend's omitempty behavior for callers without financial:view.
    apiClientMock.get.mockResolvedValue({
      data: { success: true, message: 'OK', data: mockResponse },
    })

    const { reportingApi } = await import('../reportingApi')
    const result = await reportingApi.getAgencyOverview()

    expect(result.financial_cycle).toBeUndefined()
    expect(result.kpis.active_owners).toBe(91)
  })

  it('includes financial_cycle when present on the response', async () => {
    const withFinancialCycle: AgencyOverviewResponse = {
      ...mockResponse,
      financial_cycle: {
        rent_collection_rate: 75,
        overdue_accounts: 11,
        transactions_to_reconcile: 7,
      },
    }
    apiClientMock.get.mockResolvedValue({
      data: { success: true, message: 'OK', data: withFinancialCycle },
    })

    const { reportingApi } = await import('../reportingApi')
    const result = await reportingApi.getAgencyOverview()

    expect(result.financial_cycle).toEqual({
      rent_collection_rate: 75,
      overdue_accounts: 11,
      transactions_to_reconcile: 7,
    })
  })

  it('forwards optional params to the request config', async () => {
    apiClientMock.get.mockResolvedValue({
      data: { success: true, message: 'OK', data: mockResponse },
    })

    const { reportingApi } = await import('../reportingApi')
    await reportingApi.getAgencyOverview({ month: '2026-09' })

    expect(apiClientMock.get).toHaveBeenCalledWith(
      '/reporting/agency-overview',
      { params: { month: '2026-09' } }
    )
  })
})

// Home UI workstream — Slice 2 (Home > My Work). Locks in the wire shape for
// GET /reporting/my-work, mirroring services.MyWorkResponse (my_work_service.go).
describe('reportingApi.getMyWork', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>

  const mockMyWork: MyWorkResponse = {
    my_agenda: [
      { title: 'Viewing — B12', location: 'Cocody', all_day: false, event_type: 'viewing', start_time: '2026-09-29T14:00:00Z' },
    ],
    portfolio_activity: [
      { type: 'maintenance', summary: 'New work order', at: '2026-09-29T08:00:00Z' },
    ],
    my_files: {
      maintenance: { by_status: { submitted: 3 }, total: 3 },
      work_orders: 2,
      owner_decisions: 1,
      collection: 5,
      move_in_out: 0,
      disputes: 0,
      notes: ['work_orders are contractor-scoped only (no staff assignee)'],
    },
    kpi_counts: { overdue: 3, awaiting_third_party: 2, to_do_today: 7, this_week: 12 },
    last_updated: '2026-09-29T12:00:00Z',
  }

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
  })

  it('calls the my-work endpoint and unwraps response.data.data', async () => {
    apiClientMock.get.mockResolvedValue({
      data: { success: true, message: 'OK', data: mockMyWork },
    })

    const { reportingApi } = await import('../reportingApi')
    const result = await reportingApi.getMyWork()

    expect(apiClientMock.get).toHaveBeenCalledWith('/reporting/my-work')
    expect(result).toEqual(mockMyWork)
    expect(result.kpi_counts.to_do_today).toBe(7)
    expect(result.my_files.maintenance.total).toBe(3)
  })
})

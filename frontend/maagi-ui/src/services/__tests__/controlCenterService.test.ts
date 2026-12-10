import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { ControlCenterResponse } from '@/types/controlCenter'

const mockGet = vi.fn()
const mockPatch = vi.fn()

vi.mock('../apiClient', () => ({
  apiClient: { get: mockGet, patch: mockPatch },
  handleApiResponse: vi.fn((response) => response.data.data),
}))

const { controlCenterService } = await import('../controlCenterService')

function makeResponse(overrides: Partial<ControlCenterResponse> = {}): ControlCenterResponse {
  return {
    amount_to_pay: { amount: 0, count: 0, currency: 'XOF' },
    funds_in_transit: { amount: 0, count: 0, currency: 'XOF' },
    reconciled_receipts: { amount: 37083000, count: 98, currency: 'XOF', rate_percent: 60.15 },
    expected_income: { amount: 0, currency: 'XOF' },
    receivables: {
      to_match: { amount: 35803000, count: 97, currency: 'XOF' },
      to_reconcile: 0,
      to_process: 3,
      awaiting_reconciliation: 1,
    },
    payables: {
      ready: { amount: 0, count: 0, currency: 'XOF' },
      blocked: { amount: 0, count: 0, currency: 'XOF' },
      owners_ready: 2,
      suppliers_ready: 1,
      batches_awaiting_approval: 0,
    },
    cycle_stepper: [{ key: 'invoices_issued', label: 'Invoices issued', done: false, count: 1 }],
    exceptions: [],
    exceptions_count: 0,
    upcoming_deadlines: [{ key: 'rent_notices', label: 'October rent notices due', due_date: '2026-10-31', kind: 'invoice' }],
    statements: { owner_verified: 10, owner_to_correct: 1, owner_errors: 0, renter_total: 20, renter_delivered: 18, renter_errors: 2 },
    month_end_close: {
      period_month: '2026-10',
      percent_complete: 20,
      tasks: [{ key: 'invoices_issued', label_key: 'invoices_issued', done: false, auto: true }],
    },
    is_current_month: true,
    last_updated: '2026-10-17T12:00:00Z',
    ...overrides,
  }
}

describe('controlCenterService', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getControlCenter', () => {
    it('calls GET /reporting/control-center with no params when no month is given', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makeResponse() } })

      await controlCenterService.getControlCenter()

      expect(mockGet).toHaveBeenCalledWith('/reporting/control-center')
    })

    it('calls GET /reporting/control-center with ?month= when a month is given', async () => {
      mockGet.mockResolvedValueOnce({ data: { data: makeResponse() } })

      await controlCenterService.getControlCenter('2026-09')

      expect(mockGet).toHaveBeenCalledWith('/reporting/control-center', { params: { month: '2026-09' } })
    })

    it('returns the response as-is when every block is present', async () => {
      const payload = makeResponse()
      mockGet.mockResolvedValueOnce({ data: { data: payload } })

      const result = await controlCenterService.getControlCenter()

      expect(result.reconciled_receipts).toEqual(payload.reconciled_receipts)
      expect(result.receivables).toEqual(payload.receivables)
      expect(result.payables).toEqual(payload.payables)
      expect(result.cycle_stepper).toEqual(payload.cycle_stepper)
      expect(result.upcoming_deadlines).toEqual(payload.upcoming_deadlines)
      expect(result.statements).toEqual(payload.statements)
      expect(result.month_end_close).toEqual(payload.month_end_close)
      expect(result.is_current_month).toBe(true)
    })

    it('coalesces null array fields (Go nil slice -> JSON null)', async () => {
      mockGet.mockResolvedValueOnce({
        data: { data: { ...makeResponse(), cycle_stepper: null, exceptions: null, upcoming_deadlines: null } },
      })

      const result = await controlCenterService.getControlCenter()

      expect(result.cycle_stepper).toEqual([])
      expect(result.exceptions).toEqual([])
      expect(result.upcoming_deadlines).toEqual([])
    })

    it('backfills missing blocks defensively', async () => {
      mockGet.mockResolvedValueOnce({
        data: {
          data: {
            cycle_stepper: [],
            exceptions: [],
            exceptions_count: 0,
            upcoming_deadlines: [],
            last_updated: '2026-10-17T12:00:00Z',
          },
        },
      })

      const result = await controlCenterService.getControlCenter()

      expect(result.amount_to_pay).toEqual({ amount: 0, count: 0, currency: 'XOF' })
      expect(result.funds_in_transit).toEqual({ amount: 0, count: 0, currency: 'XOF' })
      expect(result.reconciled_receipts).toEqual({ amount: 0, count: 0, currency: 'XOF', rate_percent: 0 })
      expect(result.expected_income).toEqual({ amount: 0, currency: 'XOF' })
      expect(result.receivables).toEqual({
        to_match: { amount: 0, count: 0, currency: 'XOF' },
        to_reconcile: 0,
        to_process: 0,
        awaiting_reconciliation: 0,
      })
      expect(result.payables).toEqual({
        ready: { amount: 0, count: 0, currency: 'XOF' },
        blocked: { amount: 0, count: 0, currency: 'XOF' },
        owners_ready: 0,
        suppliers_ready: 0,
        batches_awaiting_approval: 0,
      })
      expect(result.statements).toEqual({
        owner_verified: 0,
        owner_to_correct: 0,
        owner_errors: 0,
        renter_total: 0,
        renter_delivered: 0,
        renter_errors: 0,
      })
      expect(result.month_end_close).toEqual({
        enabled: true,
        period_month: '',
        percent_complete: 0,
        tasks: [],
      })
      expect(result.is_current_month).toBe(true)
    })

    it('propagates errors from the API', async () => {
      mockGet.mockRejectedValueOnce(new Error('Network error'))
      await expect(controlCenterService.getControlCenter()).rejects.toThrow('Network error')
    })
  })

  describe('toggleCloseTask', () => {
    it('PATCHes /reporting/control-center/close with task_key + done', async () => {
      mockPatch.mockResolvedValueOnce({ data: { data: {} } })

      await controlCenterService.toggleCloseTask('owner_statements_sent', true)

      expect(mockPatch).toHaveBeenCalledWith('/reporting/control-center/close', {
        task_key: 'owner_statements_sent',
        done: true,
      })
    })

    it('propagates errors from the API', async () => {
      mockPatch.mockRejectedValueOnce(new Error('rejected: task is AUTO'))
      await expect(controlCenterService.toggleCloseTask('invoices_issued', true)).rejects.toThrow('rejected: task is AUTO')
    })
  })
})

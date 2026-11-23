import { describe, it, expect, vi, beforeEach } from 'vitest'
import { configApi } from '../configApi'

vi.mock('@/services/apiClient', () => ({
  apiClient: { get: vi.fn() },
  handleApiResponse: vi.fn(),
}))

describe('configApi.previewFirstInvoice — custom_lines', () => {
  let get: ReturnType<typeof vi.fn>
  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('@/services/apiClient')
    get = (mod.apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get
    get.mockResolvedValue({})
    ;(mod.handleApiResponse as ReturnType<typeof vi.fn>).mockReturnValue({
      billing_role: 'first_invoice',
      lines: [],
      total_minor: 0,
    })
  })

  it('sends custom_lines as a JSON array plus fee_qty / fee_amount', async () => {
    await configApi.previewFirstInvoice({
      rent: 130000,
      leaseType: 'commercial',
      feeQuantities: { stamp_duty: 22 },
      feeAmounts: { key_money: 500000 },
      customLines: [{ label: 'Peinture', amount: 15000, discount: false }],
    })
    const url: string = get.mock.calls[0][0]
    const qs = new URLSearchParams(url.split('?')[1])
    expect(url.startsWith('/settings/config/first-invoice?')).toBe(true)
    expect(JSON.parse(qs.get('custom_lines') as string)).toEqual([
      { label: 'Peinture', amount: 15000, discount: false },
    ])
    expect(qs.get('fee_qty')).toBe('stamp_duty:22')
    expect(qs.get('fee_amount')).toBe('key_money:500000')
    expect(qs.has('fee_codes')).toBe(false)
  })

  it('sends the monthly charges as a recurring_fees fee amount', async () => {
    await configApi.previewFirstInvoice({ rent: 130000, feeAmounts: { recurring_fees: 25000 } })
    const qs = new URLSearchParams(get.mock.calls[0][0].split('?')[1])
    expect(qs.get('fee_amount')).toBe('recurring_fees:25000')
  })

  it('omits custom_lines when there are none', async () => {
    await configApi.previewFirstInvoice({ rent: 130000, customLines: [] })
    expect(get.mock.calls[0][0]).not.toContain('custom_lines')
  })
})

import { describe, it, expect, vi, beforeEach } from 'vitest'
import { leaseDefaultsApi } from '../leaseDefaultsApi'

vi.mock('../apiClient', () => ({
  apiClient: {
    get: vi.fn(),
    patch: vi.fn(),
    put: vi.fn(),
  },
  handleApiResponse: vi.fn(),
}))

// Phase 5.1 — locks in the grace_days wire mapping (PaymentProfile <-> wire),
// since the rest of the editor only stays correct as long as the api adapter
// keeps converting in both directions.
describe('leaseDefaultsApi — grace_days wire mapping', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  it('parses grace_days from the wire response into PaymentProfile.graceDays', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      settings: {
        lease_defaults: {
          payment_profile: {
            basis: 'advance',
            frequency: 'monthly',
            due_day: 1,
            due_day_overflow: 'clamp',
            grace_days: 5,
          },
          fee_catalog: [],
        },
      },
    })

    const result = await leaseDefaultsApi.get()

    expect(result.paymentProfile?.graceDays).toBe(5)
  })

  it('leaves graceDays undefined when grace_days is absent from the response (backwards compat)', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      settings: {
        lease_defaults: {
          payment_profile: { basis: 'advance', frequency: 'monthly', due_day: 1 },
          fee_catalog: [],
        },
      },
    })

    const result = await leaseDefaultsApi.get()

    expect(result.paymentProfile?.graceDays).toBeUndefined()
  })

  it('PATCH payload includes grace_days when set on the profile', async () => {
    apiClientMock.patch.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      lease_defaults: {
        payment_profile: {
          basis: 'advance',
          frequency: 'monthly',
          due_day: 1,
          due_day_overflow: 'clamp',
          grace_days: 7,
        },
        fee_catalog: [],
      },
    })

    await leaseDefaultsApi.updatePaymentProfile({
      basis: 'advance',
      frequency: 'monthly',
      dueDay: 1,
      dueDayOverflow: 'clamp',
      graceDays: 7,
      firstPayment: { depositMonths: 0, feeCodes: [] },
    })

    expect(apiClientMock.patch).toHaveBeenCalledWith(
      '/settings/lease-defaults',
      expect.objectContaining({
        payment_profile: expect.objectContaining({ grace_days: 7 }),
      })
    )
  })

  it('PATCH payload omits grace_days when not set (sparse update)', async () => {
    apiClientMock.patch.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      lease_defaults: { payment_profile: {}, fee_catalog: [] },
    })

    await leaseDefaultsApi.updatePaymentProfile({
      dueDay: 15,
      // graceDays intentionally omitted
    })

    const sentBody = apiClientMock.patch.mock.calls[0][1]
    expect(sentBody.payment_profile).not.toHaveProperty('grace_days')
    expect(sentBody.payment_profile.due_day).toBe(15)
  })

  it('PATCH payload includes grace_days=0 (explicit zero is meaningful — "late on the same day")', async () => {
    apiClientMock.patch.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      lease_defaults: { payment_profile: {}, fee_catalog: [] },
    })

    await leaseDefaultsApi.updatePaymentProfile({ graceDays: 0 })

    const sentBody = apiClientMock.patch.mock.calls[0][1]
    expect(sentBody.payment_profile.grace_days).toBe(0)
  })

  it('per-lease PATCH carries grace_days through the settings.payment_profile path', async () => {
    apiClientMock.patch.mockResolvedValue({})

    await leaseDefaultsApi.updateLeasePaymentProfile('lease-123', {
      graceDays: 3,
    })

    expect(apiClientMock.patch).toHaveBeenCalledWith(
      '/leases/lease-123',
      expect.objectContaining({
        settings: expect.objectContaining({
          payment_profile: expect.objectContaining({ grace_days: 3 }),
        }),
      })
    )
  })
})

// Locks the effective-view mapping (effective + per-field origin) that drives
// the inherited-vs-override badges in the lease-defaults card.
describe('leaseDefaultsApi — getFinancialEffective provenance mapping', () => {
  let apiClientMock: Record<string, ReturnType<typeof vi.fn>>
  let handleApiResponseMock: ReturnType<typeof vi.fn>

  beforeEach(async () => {
    vi.clearAllMocks()
    const mod = await import('../apiClient')
    apiClientMock = mod.apiClient as unknown as Record<string, ReturnType<typeof vi.fn>>
    handleApiResponseMock = mod.handleApiResponse as ReturnType<typeof vi.fn>
  })

  it('maps effective values + field origins and normalises unknown origins to inherited', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({
      payment_profile: {
        effective: { basis: 'advance', due_day: 1, grace_days: 4 },
        field_origins: { basis: 'inherited', due_day: 'inherited', grace_days: 'custom' },
      },
      first_payment: {
        effective: { deposit_months: 2, fee_codes: ['agency_fee'] },
        field_origins: { deposit_months: 'inherited', fee_codes: 'custom' },
      },
      fee_catalog: [
        { code: 'agency_fee', translations: { en: 'Agency fee' }, default_amount: '50000', currency: 'XOF', default_kind: 'fixed', origin: 'inherited' },
        { code: 'official_stamp_fee', translations: { en: 'Stamp' }, default_amount: '1000', currency: 'XOF', default_kind: 'fixed', origin: 'weird' },
      ],
    })

    const eff = await leaseDefaultsApi.getFinancialEffective()

    expect(eff.paymentProfile.effective.grace_days).toBe(4)
    expect(eff.paymentProfile.fieldOrigins.basis).toBe('inherited')
    expect(eff.paymentProfile.fieldOrigins.grace_days).toBe('custom')
    expect(eff.firstPayment.fieldOrigins.fee_codes).toBe('custom')
    expect(eff.feeCatalog[0].origin).toBe('inherited')
    // An unrecognised origin falls back to 'inherited'.
    expect(eff.feeCatalog[1].origin).toBe('inherited')
  })

  it('returns empty sections when the tenant has no country pack in scope', async () => {
    apiClientMock.get.mockResolvedValue({})
    handleApiResponseMock.mockReturnValue({ payment_profile: {}, first_payment: {}, fee_catalog: [] })

    const eff = await leaseDefaultsApi.getFinancialEffective()

    expect(eff.paymentProfile.fieldOrigins).toEqual({})
    expect(eff.firstPayment.effective).toEqual({})
    expect(eff.feeCatalog).toEqual([])
  })
})

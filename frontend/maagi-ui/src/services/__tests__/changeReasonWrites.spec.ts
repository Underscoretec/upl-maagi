import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

vi.mock('../apiClient', () => {
  class MAAGIApiError extends Error {}
  return {
    MAAGIApiError,
    apiClient: {
      get: vi.fn(),
      patch: vi.fn(),
      put: vi.fn(),
      post: vi.fn(),
      delete: vi.fn(),
    },
    handleApiResponse: vi.fn(),
  }
})

import { configApi } from '../configApi'
import { leaseDefaultsApi } from '../leaseDefaultsApi'
import { customizationsApi } from '../customizationsApi'
import { renterPaymentPolicyApi } from '../renterPaymentPolicyApi'
import { paymentMethodCatalogApi } from '../paymentMethodCatalogApi'
import { generationScheduleApi } from '../generationScheduleApi'
import { accountingSettingsApi } from '../accountingSettingsApi'
import { moveEventService } from '../moveEventService'
import { workflowConfigApi } from '../workflowConfigApi'
import { changeReasonHeaders } from '@/utils/changeReasonHeader'

const REASON = 'Agency policy changed'

type Mock = ReturnType<typeof vi.fn>
let client: Record<'get' | 'patch' | 'put' | 'post' | 'delete', Mock>

beforeEach(async () => {
  vi.clearAllMocks()
  const mod = await import('../apiClient')
  client = mod.apiClient as unknown as typeof client
  for (const m of Object.values(client)) m.mockResolvedValue({})
  ;(mod.handleApiResponse as Mock).mockReturnValue({
    lease_defaults: {},
    allow_partial_payments: true,
    allow_overpayment: false,
    accounting: { attribution_mode: 'clearance' },
    payment_method_catalog: [],
    renter_generation_schedule: { mode: 'absolute', absolute_day: 1 },
    owner_generation_schedule: { mode: 'absolute', absolute_day: 1 },
    effective: {},
    override: {},
    default: {},
  })
})

/** The JSON body of the last call to `method` (the second argument). */
function body(method: keyof typeof client): Record<string, unknown> {
  const calls = client[method].mock.calls
  return calls[calls.length - 1][1] as Record<string, unknown>
}

describe('configApi writes carry the justification in the body', () => {
  it('setKnob / setKnobs / rollback', async () => {
    await configApi.setKnob('billing.first_payment.line_order', ['a'], REASON)
    expect(client.patch).toHaveBeenLastCalledWith('/settings/config', {
      key: 'billing.first_payment.line_order',
      value: ['a'],
      reason: REASON,
    })
    await configApi.setKnobs([{ key: 'k', value: 1 }], REASON)
    expect(body('patch')).toMatchObject({ items: [{ key: 'k', value: 1 }], reason: REASON })
    await configApi.rollback(3, REASON)
    expect(client.post).toHaveBeenLastCalledWith('/settings/config/rollback', {
      to_version: 3,
      reason: REASON,
    })
  })

  it('platform override / clear and country section / clear / rollback', async () => {
    await configApi.setPlatformOverride('k', 5, REASON)
    expect(body('patch')).toMatchObject({ key: 'k', value: 5, reason: REASON })
    await configApi.clearPlatformOverride('k', REASON)
    expect(body('patch')).toEqual({ key: 'k', reason: REASON })
    await configApi.setCountrySection('CI', 'defaults', { a: 1 }, REASON)
    expect(client.patch).toHaveBeenLastCalledWith('/admin/config/countries/CI', {
      section: 'defaults',
      value: { a: 1 },
      reason: REASON,
    })
    await configApi.clearCountrySection('CI', 'tax', REASON)
    expect(body('patch')).toEqual({ section: 'tax', reason: REASON })
    await configApi.rollbackCountry('CI', 2, REASON)
    expect(client.post).toHaveBeenLastCalledWith('/admin/config/countries/CI/rollback', {
      to_version: 2,
      reason: REASON,
    })
  })
})

describe('typed settings writes carry the justification in the body', () => {
  it('lease defaults: update, clear, fee catalog', async () => {
    await leaseDefaultsApi.updatePaymentProfile({ graceDays: 3 }, REASON)
    expect(body('patch').reason).toBe(REASON)
    await leaseDefaultsApi.clearPaymentProfileFields(['payment_profile.grace_days'], REASON)
    expect(body('patch')).toEqual({ clear: ['payment_profile.grace_days'], reason: REASON })
    await leaseDefaultsApi.replaceFeeCatalog([], REASON)
    expect(client.put).toHaveBeenLastCalledWith('/settings/fee-catalog', { fees: [], reason: REASON })
  })

  it('customizations: override, reset, fee catalog upsert/remove', async () => {
    await customizationsApi.overridePaymentProfileField('basis', 'arrears', REASON)
    expect(body('patch').reason).toBe(REASON)
    await customizationsApi.resetPaymentProfileField('basis', REASON)
    expect(body('patch')).toEqual({ clear: ['payment_profile.basis'], reason: REASON })
    await customizationsApi.removeFee([], 'x', REASON)
    expect(body('put')).toEqual({ fees: [], reason: REASON })
    await customizationsApi.upsertFee(
      [],
      { label: 'Fee', defaultAmount: '1000', currency: 'XOF', defaultKind: 'fixed' },
      REASON,
    )
    expect(body('put').reason).toBe(REASON)
  })

  it('renter payment policy, payment methods, schedules, accounting', async () => {
    await renterPaymentPolicyApi.update({ allowPartialPayments: true, allowOverpayment: false }, REASON)
    expect(body('patch').reason).toBe(REASON)
    await paymentMethodCatalogApi.replace([], REASON)
    expect(client.put).toHaveBeenLastCalledWith('/settings/payment-method-catalog', {
      payment_method_catalog: [],
      reason: REASON,
    })
    await generationScheduleApi.update({ renter: { mode: 'absolute', absoluteDay: 5 } }, REASON)
    expect(body('patch').reason).toBe(REASON)
    await accountingSettingsApi.updateAccountingSettings('deposit', REASON)
    expect(client.patch).toHaveBeenLastCalledWith('/settings/accounting-settings', {
      attribution_mode: 'deposit',
      reason: REASON,
    })
  })
})

describe('move-events inspection template override', () => {
  it('PUT sends the reason in the body and the X-Change-Reason header', async () => {
    await moveEventService.saveInspectionTemplateOverride(
      { furnished: false, meters: [], condition_scale: [], rooms: [] },
      REASON,
    )
    const call = client.put.mock.calls[0]
    expect(call[0]).toContain('/inspection-template/override')
    expect((call[1] as { reason: string }).reason).toBe(REASON)
    expect(call[2]).toEqual({ headers: { 'X-Change-Reason': REASON } })
  })

  it('DELETE sends the reason in the header and the body', async () => {
    await moveEventService.resetInspectionTemplateOverride(REASON)
    const call = client.delete.mock.calls[0]
    expect(call[0]).toContain('/inspection-template/override')
    expect(call[1].headers).toEqual({ 'X-Change-Reason': REASON })
    expect(call[1].data).toEqual({ reason: REASON })
  })

  it('the header is made single-byte safe', () => {
    expect(changeReasonHeaders('Révision déjà faite ✓')['X-Change-Reason']).toBe('Revision deja faite ?')
  })
})

describe('workflow overrides', () => {
  const realFetch = globalThis.fetch
  afterEach(() => {
    globalThis.fetch = realFetch
  })

  it('PUT body includes the reason', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ success: true, data: null }),
    })
    globalThis.fetch = fetchMock as unknown as typeof fetch
    await workflowConfigApi.saveOverrides('lease_lifecycle', { pending: false }, undefined, REASON)
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toContain('/settings/workflows/lease_lifecycle/overrides')
    expect(init.method).toBe('PUT')
    expect(JSON.parse(init.body)).toMatchObject({ enabled_stages: { pending: false }, reason: REASON })
  })

  it('surfaces the backend error code on a rejected write', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: false,
      status: 400,
      statusText: 'Bad Request',
      json: async () => ({ code: 'CONFIG_CHANGE_REASON_REQUIRED' }),
    }) as unknown as typeof fetch
    await expect(workflowConfigApi.saveOverrides('x', {}, undefined, REASON)).rejects.toMatchObject({
      code: 'CONFIG_CHANGE_REASON_REQUIRED',
      status: 400,
    })
  })
})
